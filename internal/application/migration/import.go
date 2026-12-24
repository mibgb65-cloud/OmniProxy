package migration

import (
	"bufio"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"unicode"
	"unicode/utf8"

	"filippo.io/age"
)

const maxPreviewAccounts = 10000

func (s *Service) openPackage(path, pass string) (*bufio.Reader, manifest, func() error, error) {
	if path == "" || !filepath.IsAbs(path) {
		return nil, manifest{}, nil, ErrInvalidInput
	}
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
		return nil, manifest{}, nil, ErrInvalidPackage
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, manifest{}, nil, ErrInvalidPackage
	}
	closeFile := func() error { return file.Close() }
	identity, err := age.NewScryptIdentity(pass)
	if err != nil {
		_ = file.Close()
		return nil, manifest{}, nil, ErrInvalidPassphrase
	}
	identity.SetMaxWorkFactor(20)
	decrypted, err := age.Decrypt(file, identity)
	if err != nil {
		_ = file.Close()
		return nil, manifest{}, nil, ErrInvalidPackage
	}
	reader := bufio.NewReaderSize(decrypted, 64<<10)
	kind, payload, err := readFrame(reader)
	if err != nil || kind != frameManifest || len(payload) > 1<<20 {
		_ = file.Close()
		return nil, manifest{}, nil, ErrInvalidPackage
	}
	var m manifest
	if json.Unmarshal(payload, &m) != nil || m.Format != Format {
		_ = file.Close()
		return nil, manifest{}, nil, ErrInvalidPackage
	}
	if m.Version > FormatVersion {
		_ = file.Close()
		return nil, manifest{}, nil, ErrUnsupportedVersion
	}
	if m.Version < 1 {
		_ = file.Close()
		return nil, manifest{}, nil, ErrInvalidPackage
	}
	return reader, m, closeFile, nil
}

// Preview decrypts only the manifest and account metadata for user confirmation.
func (s *Service) Preview(ctx context.Context, path, pass string) (Preview, error) {
	if err := ValidatePassphrase(pass); err != nil {
		return Preview{}, err
	}
	if s == nil || s.db == nil || s.store == nil {
		return Preview{}, ErrUnavailable
	}
	reader, m, closeFile, err := s.openPackage(path, pass)
	if err != nil {
		return Preview{}, err
	}
	defer func() { _ = closeFile() }()
	index, _, err := buildTargetIndex(ctx, s.db, s.store)
	if err != nil {
		return Preview{}, err
	}
	hasHistory, err := targetHasHistory(ctx, s.db)
	if err != nil {
		return Preview{}, err
	}
	preview := Preview{
		Path: path, CreatedAt: m.CreatedAt, AppVersion: m.AppVersion, FormatVersion: m.Version,
		IncludesHistory: m.IncludesHistory, IncludesRequestContents: m.IncludesRequestContents,
		Tables: m.Tables, TargetHasHistory: hasHistory, HistoryWillImport: m.IncludesHistory && !hasHistory,
	}
	seenAccounts, inAccounts := false, false
	for {
		kind, payload, readErr := readFrame(reader)
		if errors.Is(readErr, io.EOF) {
			break
		}
		if readErr != nil {
			return Preview{}, ErrInvalidPackage
		}
		switch kind {
		case frameSection:
			name := string(payload)
			clear(payload)
			if name == accountsSection {
				seenAccounts, inAccounts = true, true
				continue
			}
			if inAccounts {
				return preview, nil
			}
		case frameRow:
			if !inAccounts {
				clear(payload)
				continue
			}
			if len(preview.Accounts) >= maxPreviewAccounts {
				clear(payload)
				return Preview{}, ErrInvalidPackage
			}
			var rec accountRecord
			if json.Unmarshal(payload, &rec) != nil {
				clear(payload)
				return Preview{}, ErrInvalidPackage
			}
			clear(payload)
			entry, state := previewAccount(&rec, index)
			clear(rec.Credential.Data)
			entry.Index = len(preview.Accounts) + 1
			preview.Accounts = append(preview.Accounts, entry)
			switch state {
			case "ready":
				preview.Ready++
			case "duplicate":
				preview.Duplicate++
			case "conflict":
				preview.Conflict++
			default:
				preview.Unsupported++
			}
		default:
			clear(payload)
			return Preview{}, ErrInvalidPackage
		}
	}
	if !seenAccounts {
		return Preview{}, ErrInvalidPackage
	}
	return preview, nil
}

func previewAccount(rec *accountRecord, index *identityIndex) (AccountEntry, string) {
	entry := AccountEntry{
		Name: rec.Name, ProviderID: rec.ProviderID, ProviderName: rec.ProviderName, AuthMethod: rec.AuthMethod,
		Converted: rec.SourceAuthMethod != "" && rec.SourceAuthMethod != rec.AuthMethod,
	}
	if entry.ProviderName == "" {
		entry.ProviderName = rec.ProviderID
	}
	if !validAccountID(rec.ID) || rec.ProviderID == "" || rec.Name == "" || validateCredential(*rec) != nil {
		entry.State = "unsupported"
		return entry, "unsupported"
	}
	identity, err := accountIdentity(*rec)
	if err != nil {
		entry.State = "unsupported"
		return entry, "unsupported"
	}
	if _, duplicate, conflict := index.find(rec.ID, identity); duplicate {
		entry.State = "duplicate"
		return entry, "duplicate"
	} else if conflict {
		entry.State = "conflict"
		return entry, "conflict"
	}
	index.add(rec.ID, identity)
	entry.State = "ready"
	return entry, "ready"
}

func validAccountID(id string) bool {
	if len(id) == 0 || len(id) > 128 || !utf8.ValidString(id) {
		return false
	}
	for _, r := range id {
		if unicode.IsControl(r) {
			return false
		}
	}
	return true
}

// Import applies a package in a single transaction and re-protects credentials
// with the current machine's credential store.
func (s *Service) Import(ctx context.Context, path, pass string) (result Result, err error) {
	if err = ValidatePassphrase(pass); err != nil {
		return Result{}, err
	}
	if s == nil || s.db == nil || s.store == nil {
		return Result{}, ErrUnavailable
	}
	reader, m, closeFile, openErr := s.openPackage(path, pass)
	if openErr != nil {
		return Result{}, openErr
	}
	defer func() { _ = closeFile() }()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Result{}, ErrUnavailable
	}
	createdRefs := []string{}
	committed := false
	defer func() {
		if committed {
			return
		}
		if rbErr := tx.Rollback(); rbErr != nil && !errors.Is(rbErr, sql.ErrTxDone) {
			err = errors.Join(err, errors.New("migration: rollback_failed"))
		}
		for _, ref := range createdRefs {
			if delErr := s.store.Delete(ref); delErr != nil {
				err = errors.Join(err, errors.New("migration: cleanup_failed"))
			}
		}
	}()
	index, warnings, err := buildTargetIndex(ctx, tx, s.store)
	if err != nil {
		return Result{}, err
	}
	hasHistory, err := targetHasHistory(ctx, tx)
	if err != nil {
		return Result{}, err
	}
	state := newImportState(s, tx, m, index, &createdRefs)
	state.result.Warnings = append(state.result.Warnings, warnings...)
	if m.IncludesHistory && !hasHistory {
		state.importHistory = true
	} else if m.IncludesHistory {
		state.historyReason = "target_has_history"
	} else {
		state.historyReason = "not_in_package"
	}
	if m.IncludesRequestContents && state.importHistory {
		state.importContents = true
	} else if m.IncludesRequestContents {
		state.contentsReason = "history_skipped"
	} else {
		state.contentsReason = "not_selected"
	}
	current := ""
	for {
		kind, payload, readErr := readFrame(reader)
		if errors.Is(readErr, io.EOF) {
			break
		}
		if readErr != nil {
			err = ErrInvalidPackage
			return Result{}, err
		}
		switch kind {
		case frameSection:
			current = string(payload)
			if current == accountsSection {
				state.seenAccounts = true
			}
			clear(payload)
		case frameRow:
			rowErr := state.row(ctx, current, payload)
			clear(payload)
			if rowErr != nil {
				err = rowErr
				return Result{}, err
			}
		default:
			clear(payload)
			err = ErrInvalidPackage
			return Result{}, err
		}
	}
	if !state.seenAccounts {
		err = ErrInvalidPackage
		return Result{}, err
	}
	state.finish()
	state.result.Warnings = dedupeCodes(state.result.Warnings)
	if err = tx.Commit(); err != nil {
		err = ErrUnavailable
		return Result{}, err
	}
	committed = true
	for _, ref := range state.obsoleteRefs {
		if delErr := s.store.Delete(ref); delErr != nil {
			state.result.Warnings = append(state.result.Warnings, "credential_cleanup_failed")
		}
	}
	state.result.Warnings = dedupeCodes(state.result.Warnings)
	return state.result, nil
}
