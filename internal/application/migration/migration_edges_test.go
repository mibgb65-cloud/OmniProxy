package migration

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"filippo.io/age"

	"omniproxy/internal/application/account"
)

type craftedSection struct {
	name string
	rows [][]byte
}

func writeCraftedPackage(t *testing.T, path, pass string, m manifest, sections []craftedSection) {
	t.Helper()
	recipient, err := age.NewScryptRecipient(pass)
	if err != nil {
		t.Fatal(err)
	}
	recipient.SetWorkFactor(10)
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	encrypted, err := age.Encrypt(file, recipient)
	if err != nil {
		t.Fatal(err)
	}
	writer := bufio.NewWriter(encrypted)
	payload, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	if err := writeFrame(writer, frameManifest, payload); err != nil {
		t.Fatal(err)
	}
	for _, section := range sections {
		if err := writeFrame(writer, frameSection, []byte(section.name)); err != nil {
			t.Fatal(err)
		}
		for _, row := range section.rows {
			if err := writeFrame(writer, frameRow, row); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := writer.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := encrypted.Close(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}

func accountRowJSON(t *testing.T, rec accountRecord) []byte {
	t.Helper()
	data, err := json.Marshal(rec)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestPassphraseAndPackageValidation(t *testing.T) {
	ctx := context.Background()
	source, store := newTestService(t)
	seedAccountRow(t, source, store, seedAccount{ID: "acc-api", ProviderID: "builtin_deepseek", Name: "DS", AuthMethod: account.AuthAPIKey, Credential: []byte("sk-validation-only")})
	path := exportPackage(t, source, false)
	if _, err := source.Export(ctx, "relative.omnimigrate", ExportOptions{Passphrase: testPassphrase}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("relative export err=%v", err)
	}
	if _, err := source.Export(ctx, filepath.Join(t.TempDir(), "x.omnimigrate"), ExportOptions{Passphrase: "short"}); !errors.Is(err, ErrInvalidPassphrase) {
		t.Fatalf("short export err=%v", err)
	}
	target, _ := newTestService(t)
	if _, err := target.Preview(ctx, path, "wrong-passphrase-value"); !errors.Is(err, ErrInvalidPackage) {
		t.Fatalf("wrong passphrase err=%v", err)
	}
	if _, err := target.Preview(ctx, path, "short"); !errors.Is(err, ErrInvalidPassphrase) {
		t.Fatalf("short preview err=%v", err)
	}
	if _, err := target.Preview(ctx, filepath.Join(t.TempDir(), "missing.omnimigrate"), testPassphrase); !errors.Is(err, ErrInvalidPackage) {
		t.Fatalf("missing package err=%v", err)
	}
	garbage := filepath.Join(t.TempDir(), "garbage.omnimigrate")
	if err := os.WriteFile(garbage, []byte("not an age file"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := target.Preview(ctx, garbage, testPassphrase); !errors.Is(err, ErrInvalidPackage) {
		t.Fatalf("garbage package err=%v", err)
	}
	future := filepath.Join(t.TempDir(), "future.omnimigrate")
	writeCraftedPackage(t, future, testPassphrase, manifest{Format: Format, Version: FormatVersion + 1}, nil)
	if _, err := target.Preview(ctx, future, testPassphrase); !errors.Is(err, ErrUnsupportedVersion) {
		t.Fatalf("future package err=%v", err)
	}
	noAccounts := filepath.Join(t.TempDir(), "no-accounts.omnimigrate")
	writeCraftedPackage(t, noAccounts, testPassphrase, manifest{Format: Format, Version: FormatVersion, IncludesHistory: true}, []craftedSection{{name: "providers"}})
	if _, err := target.Preview(ctx, noAccounts, testPassphrase); !errors.Is(err, ErrInvalidPackage) {
		t.Fatalf("no accounts preview err=%v", err)
	}
	if _, err := target.Import(ctx, noAccounts, testPassphrase); !errors.Is(err, ErrInvalidPackage) {
		t.Fatalf("no accounts import err=%v", err)
	}
	badFormat := filepath.Join(t.TempDir(), "bad-format.omnimigrate")
	writeCraftedPackage(t, badFormat, testPassphrase, manifest{Format: "other", Version: FormatVersion}, nil)
	if _, err := target.Preview(ctx, badFormat, testPassphrase); !errors.Is(err, ErrInvalidPackage) {
		t.Fatalf("bad format err=%v", err)
	}
}

func TestPreviewAndImportAccountStates(t *testing.T) {
	ctx := context.Background()
	target, targetStore := newTestService(t)
	seedAccountRow(t, target, targetStore, seedAccount{ID: "conflict", ProviderID: "builtin_deepseek", Name: "Existing", AuthMethod: account.AuthAPIKey, Credential: []byte("sk-existing-conflict")})
	rows := [][]byte{
		accountRowJSON(t, accountRecord{ID: "dup-first", ProviderID: "builtin_deepseek", Name: "First", Enabled: true, AuthMethod: account.AuthAPIKey, Credential: credentialRecord{Kind: credAPIKey, Data: []byte("sk-dup-key")}}),
		accountRowJSON(t, accountRecord{ID: "dup-second", ProviderID: "builtin_deepseek", Name: "Second", Enabled: true, AuthMethod: account.AuthAPIKey, Credential: credentialRecord{Kind: credAPIKey, Data: []byte("sk-dup-key")}}),
		accountRowJSON(t, accountRecord{ID: "conflict", ProviderID: "builtin_deepseek", Name: "Conflict", Enabled: true, AuthMethod: account.AuthAPIKey, Credential: credentialRecord{Kind: credAPIKey, Data: []byte("sk-other-key")}}),
		accountRowJSON(t, accountRecord{ID: "unsupported", ProviderID: "builtin_deepseek", Name: "Bad", Enabled: true, AuthMethod: account.AuthAPIKey, Credential: credentialRecord{Kind: "bogus", Data: []byte("sk-bad")}}),
	}
	path := filepath.Join(t.TempDir(), "crafted.omnimigrate")
	writeCraftedPackage(t, path, testPassphrase, manifest{Format: Format, Version: FormatVersion, Accounts: len(rows)}, []craftedSection{{name: accountsSection, rows: rows}})
	preview, err := target.Preview(ctx, path, testPassphrase)
	if err != nil {
		t.Fatal(err)
	}
	if preview.Ready != 1 || preview.Duplicate != 1 || preview.Conflict != 1 || preview.Unsupported != 1 {
		t.Fatalf("preview=%+v", preview)
	}
	wantStates := []string{"ready", "duplicate", "conflict", "unsupported"}
	for i, want := range wantStates {
		if preview.Accounts[i].State != want {
			t.Fatalf("entry %d state=%s want %s", i, preview.Accounts[i].State, want)
		}
	}
	result, err := target.Import(ctx, path, testPassphrase)
	if err != nil {
		t.Fatal(err)
	}
	if result.Imported != 1 || result.Skipped != 2 || result.Failed != 1 {
		t.Fatalf("result=%+v", result)
	}
	if count := countRows(t, target, "accounts"); count != 2 {
		t.Fatalf("accounts count=%d", count)
	}
	var name string
	if err := target.db.QueryRow(`SELECT name FROM accounts WHERE id='conflict'`).Scan(&name); err != nil || name != "Existing" {
		t.Fatalf("existing account overwritten: %s err=%v", name, err)
	}
	var duplicateID string
	if err := target.db.QueryRow(`SELECT id FROM accounts WHERE id='dup-second'`).Scan(&duplicateID); err == nil {
		t.Fatal("duplicate account was inserted")
	}
	if len(targetStore.values) != 2 {
		t.Fatalf("unexpected credential files: %d", len(targetStore.values))
	}
}

func TestImportDuplicateRemapAndRollback(t *testing.T) {
	ctx := context.Background()
	source, sourceStore := newTestService(t)
	seedAccountRow(t, source, sourceStore, seedAccount{ID: "src-api", ProviderID: "builtin_deepseek", Name: "Source Dup", AuthMethod: account.AuthAPIKey, Credential: []byte("sk-shared-key")})
	seedAccountRow(t, source, sourceStore, seedAccount{ID: "src-other", ProviderID: "builtin_deepseek", Name: "Source New", AuthMethod: account.AuthAPIKey, Credential: []byte("sk-new-key")})
	execSQL(t, source, `INSERT INTO model_routes(id,alias,provider_id,model,account_id,enabled,created_at,updated_at) VALUES('r-dup','alias-dup','builtin_deepseek','m','src-api',1,'t','t')`)
	execSQL(t, source, `INSERT INTO model_routes(id,alias,provider_id,model,account_id,enabled,created_at,updated_at) VALUES('r-new','alias-new','builtin_deepseek','m','src-other',1,'t','t')`)
	path := exportPackage(t, source, false)

	target, targetStore := newTestService(t)
	seedAccountRow(t, target, targetStore, seedAccount{ID: "existing-api", ProviderID: "builtin_deepseek", Name: "Existing", AuthMethod: account.AuthAPIKey, Credential: []byte("sk-shared-key")})
	var existingRef string
	if err := target.db.QueryRow(`SELECT credential_ref FROM accounts WHERE id='existing-api'`).Scan(&existingRef); err != nil {
		t.Fatal(err)
	}
	putsBefore := targetStore.puts
	result, err := target.Import(ctx, path, testPassphrase)
	if err != nil {
		t.Fatal(err)
	}
	if result.Imported != 1 || result.Skipped != 1 || result.Failed != 0 {
		t.Fatalf("result=%+v", result)
	}
	if targetStore.puts-putsBefore != 1 {
		t.Fatalf("new credentials written=%d", targetStore.puts-putsBefore)
	}
	var ref, name string
	if err := target.db.QueryRow(`SELECT credential_ref,name FROM accounts WHERE id='existing-api'`).Scan(&ref, &name); err != nil || ref != existingRef || name != "Existing" {
		t.Fatalf("existing account changed: ref=%s name=%s err=%v", ref, name, err)
	}
	var mapped string
	if err := target.db.QueryRow(`SELECT account_id FROM model_routes WHERE alias='alias-dup'`).Scan(&mapped); err != nil || mapped != "existing-api" {
		t.Fatalf("route not remapped: %s err=%v", mapped, err)
	}
	if err := target.db.QueryRow(`SELECT account_id FROM model_routes WHERE alias='alias-new'`).Scan(&mapped); err != nil || mapped != "src-other" {
		t.Fatalf("new route account=%s err=%v", mapped, err)
	}

	rollbackTarget, rollbackStore := newTestService(t)
	rollbackStore.failAt = 2
	if _, err := rollbackTarget.Import(ctx, path, testPassphrase); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("rollback import err=%v", err)
	}
	if count := countRows(t, rollbackTarget, "accounts"); count != 0 {
		t.Fatalf("rollback left %d accounts", count)
	}
	if count := countRows(t, rollbackTarget, "model_routes"); count != 0 {
		t.Fatalf("rollback left %d routes", count)
	}
	if len(rollbackStore.values) != 0 {
		t.Fatalf("rollback left %d credential files", len(rollbackStore.values))
	}
}

func TestCodexIsolatedUnavailableIsSkipped(t *testing.T) {
	ctx := context.Background()
	source, store := newTestService(t)
	profile := strings.Repeat("b", 32)
	locator, _ := json.Marshal(map[string]any{"kind": "codex-keyring", "profile": profile})
	seedAccountRow(t, source, store, seedAccount{ID: "acc-iso", ProviderID: "builtin_openai", Name: "Isolated", AuthMethod: account.AuthSubscription, AuthState: "authenticated", AuthAccountID: "acct-iso", Credential: locator})
	source.useCodexClientAuth = func(string, string, func([]byte) error) error { return errors.New("unavailable") }
	path := filepath.Join(t.TempDir(), "iso.omnimigrate")
	result, err := source.Export(ctx, path, ExportOptions{Passphrase: testPassphrase})
	if err != nil {
		t.Fatal(err)
	}
	if result.Accounts != 0 || result.SkippedAccounts != 1 {
		t.Fatalf("result=%+v", result)
	}
	if len(result.Warnings) != 1 || result.Warnings[0] != "account_credential_unavailable" {
		t.Fatalf("warnings=%v", result.Warnings)
	}
}

func TestValidatePassphrase(t *testing.T) {
	cases := []struct {
		value string
		ok    bool
	}{
		{"", false},
		{"12345678901", false},
		{"123456789012", true},
		{"12345678901\n", false},
		{strings.Repeat("a", MaxPassphraseBytes+1), false},
	}
	for _, tc := range cases {
		err := ValidatePassphrase(tc.value)
		if tc.ok && err != nil {
			t.Errorf("passphrase length %d rejected: %v", len(tc.value), err)
		}
		if !tc.ok && err == nil {
			t.Errorf("passphrase length %d accepted", len(tc.value))
		}
	}
}
