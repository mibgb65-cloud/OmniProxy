package migration

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	"filippo.io/age"
)

// Export writes an encrypted migration package to path. The file is written
// through a temporary sibling file and renamed only after encryption closes.
func (s *Service) Export(ctx context.Context, path string, options ExportOptions) (ExportResult, error) {
	if err := ValidatePassphrase(options.Passphrase); err != nil {
		return ExportResult{}, err
	}
	if s == nil || s.db == nil || s.accounts == nil || s.store == nil {
		return ExportResult{}, ErrUnavailable
	}
	if path == "" || !filepath.IsAbs(path) {
		return ExportResult{}, ErrInvalidInput
	}
	recipient, err := age.NewScryptRecipient(options.Passphrase)
	if err != nil {
		return ExportResult{}, ErrInvalidPassphrase
	}
	if s.workFactor > 0 {
		recipient.SetWorkFactor(s.workFactor)
	}
	tables, counts, err := s.exportCounts(ctx, options.IncludeRequestContents)
	if err != nil {
		return ExportResult{}, err
	}
	manifest := manifest{
		Format:                  Format,
		Version:                 FormatVersion,
		CreatedAt:               time.Now().UTC().Format(time.RFC3339),
		AppVersion:              s.appVersion,
		SourceProfile:           options.SourceProfile,
		IncludesHistory:         true,
		IncludesRequestContents: options.IncludeRequestContents,
		Accounts:                counts["accounts"],
		Tables:                  tables,
	}
	result := ExportResult{
		Path:                    path,
		IncludesHistory:         true,
		IncludesRequestContents: options.IncludeRequestContents,
		RequestRecords:          counts["request_records"],
	}
	if err := s.writePackage(ctx, path, recipient, manifest, options, &result); err != nil {
		return ExportResult{}, err
	}
	result.Warnings = dedupeCodes(result.Warnings)
	return result, nil
}

func (s *Service) writePackage(ctx context.Context, path string, recipient age.Recipient, manifest manifest, options ExportOptions, result *ExportResult) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".omniproxy-migration-*.tmp")
	if err != nil {
		return ErrUnavailable
	}
	tmpPath := tmp.Name()
	closed := false
	cleanup := func() {
		if !closed {
			_ = tmp.Close()
		}
		_ = os.Remove(tmpPath)
	}
	_ = tmp.Chmod(0o600)
	encrypted, err := age.Encrypt(tmp, recipient)
	if err != nil {
		cleanup()
		return ErrUnavailable
	}
	writer := bufio.NewWriterSize(encrypted, 64<<10)
	fail := func(err error) error {
		cleanup()
		return err
	}
	payload, err := json.Marshal(manifest)
	if err != nil {
		return fail(ErrUnavailable)
	}
	if err := writeFrame(writer, frameManifest, payload); err != nil {
		return fail(ErrUnavailable)
	}
	if err := s.writeGenericTable(ctx, writer, "providers"); err != nil {
		return fail(err)
	}
	exported, skipped, warnings, err := s.writeAccounts(ctx, writer)
	if err != nil {
		return fail(err)
	}
	result.Accounts, result.SkippedAccounts = exported, skipped
	result.Warnings = append(result.Warnings, warnings...)
	_, warnings, err = s.writeAgentConnections(ctx, writer)
	if err != nil {
		return fail(err)
	}
	result.Warnings = append(result.Warnings, warnings...)
	for _, table := range configTables {
		var writeErr error
		if table == "proxy_settings" {
			var tableWarnings []string
			tableWarnings, writeErr = s.writeProxySettings(ctx, writer)
			result.Warnings = append(result.Warnings, tableWarnings...)
		} else {
			writeErr = s.writeGenericTable(ctx, writer, table)
		}
		if writeErr != nil {
			return fail(writeErr)
		}
	}
	for _, table := range historyTables {
		if err := s.writeGenericTable(ctx, writer, table); err != nil {
			return fail(err)
		}
	}
	if options.IncludeRequestContents {
		if err := s.writeGenericTable(ctx, writer, requestContentsTable); err != nil {
			return fail(err)
		}
	}
	if err := writer.Flush(); err != nil {
		return fail(ErrUnavailable)
	}
	if err := encrypted.Close(); err != nil {
		return fail(ErrUnavailable)
	}
	if err := tmp.Sync(); err != nil {
		return fail(ErrUnavailable)
	}
	if err := tmp.Close(); err != nil {
		closed = true
		_ = os.Remove(tmpPath)
		return ErrUnavailable
	}
	closed = true
	if err := os.Rename(tmpPath, path); err != nil {
		_ = os.Remove(tmpPath)
		return ErrUnavailable
	}
	info, err := os.Stat(path)
	if err != nil {
		return ErrUnavailable
	}
	result.Bytes = info.Size()
	return nil
}

func (s *Service) exportCounts(ctx context.Context, includeContents bool) ([]TableCount, map[string]int, error) {
	names := []string{"providers", "accounts", agentConnectionsSection}
	names = append(names, configTables...)
	names = append(names, historyTables...)
	if includeContents {
		names = append(names, requestContentsTable)
	}
	counts := make(map[string]int, len(names))
	tables := make([]TableCount, 0, len(names))
	for _, name := range names {
		count, err := s.countRows(ctx, name)
		if err != nil {
			return nil, nil, err
		}
		counts[name] = count
		if name != accountsSection && name != agentConnectionsSection {
			tables = append(tables, TableCount{Name: name, Rows: count})
		}
	}
	return tables, counts, nil
}

func (s *Service) countRows(ctx context.Context, name string) (int, error) {
	var count int
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+quoteIdent(name)).Scan(&count); err != nil {
		return 0, errors.Join(ErrUnavailable, errors.New("migration: count "+name))
	}
	return count, nil
}
