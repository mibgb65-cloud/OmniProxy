//go:build windows

package wails

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"omniproxy/internal/application/account"
	"omniproxy/internal/application/migration"
	"omniproxy/internal/infrastructure/database"
	"omniproxy/internal/platform/profile"
)

func migrationTestService(t *testing.T) *AppService {
	t.Helper()
	prof := &profile.Profile{Kind: profile.Test, DataDir: t.TempDir()}
	db, err := database.Open(database.Config{Path: prof.DatabasePath()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := database.Migrate(context.Background(), db, os.DirFS("../../../migrations")); err != nil {
		t.Fatal(err)
	}
	return NewAppService(prof, nil, db, nil, nil)
}

func TestMigrationBindingsReprotectCredentialsAcrossProfiles(t *testing.T) {
	ctx := context.Background()
	source := migrationTestService(t)
	created, err := source.CreateAccount(account.CreateInput{ProviderID: "builtin_deepseek", Name: "迁移测试", APIKey: "sk-fake-migration-binding-only"})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "migration.omnimigrate")
	source.selectMigrationExport = func(string) (string, error) { return path, nil }
	input := migration.ExportInput{Passphrase: "correct-horse-battery", Language: "zh"}
	exported, err := source.ExportMigration(input)
	if err != nil || exported.Cancelled || exported.Accounts != 1 || exported.Bytes == 0 {
		t.Fatalf("export=%+v err=%v", exported, err)
	}
	source.selectMigrationExport = func(string) (string, error) { return "", nil }
	cancelled, err := source.ExportMigration(input)
	if err != nil || !cancelled.Cancelled {
		t.Fatalf("cancel=%+v err=%v", cancelled, err)
	}

	target := migrationTestService(t)
	target.selectMigrationImport = func(string) (string, error) { return path, nil }
	selected, err := target.SelectMigrationFile("zh")
	if err != nil || selected != path {
		t.Fatalf("select=%q err=%v", selected, err)
	}
	if _, err := target.PreviewMigrationPackage(path, "wrong-passphrase-value"); err == nil {
		t.Fatal("wrong passphrase accepted")
	}
	preview, err := target.PreviewMigrationPackage(path, "correct-horse-battery")
	if err != nil || preview.Ready != 1 || len(preview.Accounts) != 1 {
		t.Fatalf("preview=%+v err=%v", preview, err)
	}
	result, err := target.ImportMigrationPackage(path, "correct-horse-battery")
	if err != nil || result.Imported != 1 || result.Failed != 0 {
		t.Fatalf("import=%+v err=%v", result, err)
	}
	var sourceRef, targetRef string
	if err := source.db.QueryRow(`SELECT credential_ref FROM accounts WHERE id=?`, created.ID).Scan(&sourceRef); err != nil {
		t.Fatal(err)
	}
	if err := target.db.QueryRow(`SELECT credential_ref FROM accounts WHERE id=?`, created.ID).Scan(&targetRef); err != nil {
		t.Fatal(err)
	}
	if sourceRef == targetRef || targetRef == "" {
		t.Fatalf("credential ref not re-protected: %s/%s", sourceRef, targetRef)
	}
	accounts, err := target.accountService()
	if err != nil {
		t.Fatal(err)
	}
	if err := accounts.UseAPIKey(ctx, created.ID, func(key []byte) error {
		if string(key) != "sk-fake-migration-binding-only" {
			t.Fatal("migrated key mismatch")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
