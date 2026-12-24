package wails

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"omniproxy/internal/application/account"
	"omniproxy/internal/application/migration"
	"omniproxy/internal/infrastructure/credential"
	"omniproxy/internal/version"
)

func (s *AppService) migrationService() (*migration.Service, error) {
	store, err := credential.New(s.prof)
	if err != nil {
		return nil, migration.ErrUnavailable
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return nil, migration.ErrUnavailable
	}
	root := filepath.Join(cache, "OmniProxy-CodexAuth", string(s.prof.Kind))
	return migration.New(s.db, account.NewService(s.db, store), store, root, version.Version), nil
}

func validMigrationLanguage(language string) bool {
	return language == "zh" || language == "en"
}

// ExportMigration opens a save dialog and writes the encrypted package there.
func (s *AppService) ExportMigration(input migration.ExportInput) (migration.ExportResult, error) {
	if !validMigrationLanguage(input.Language) {
		return migration.ExportResult{}, migration.ErrInvalidInput
	}
	if err := migration.ValidatePassphrase(input.Passphrase); err != nil {
		return migration.ExportResult{}, err
	}
	if s.selectMigrationExport == nil {
		return migration.ExportResult{}, errors.New("migration: unavailable")
	}
	s.migrationMu.Lock()
	defer s.migrationMu.Unlock()
	path, err := s.selectMigrationExport(input.Language)
	if err != nil {
		return migration.ExportResult{}, errors.New("migration: dialog_failed")
	}
	if path == "" {
		return migration.ExportResult{Cancelled: true}, nil
	}
	service, err := s.migrationService()
	if err != nil {
		return migration.ExportResult{}, err
	}
	result, err := service.Export(context.Background(), path, migration.ExportOptions{
		Passphrase: input.Passphrase, IncludeRequestContents: input.IncludeRequestContents, SourceProfile: string(s.prof.Kind),
	})
	if err != nil {
		return migration.ExportResult{}, err
	}
	if s.log != nil {
		s.log.Info("migration package exported", "module", "migration", "operation", "export",
			"accounts", result.Accounts, "skipped_accounts", result.SkippedAccounts, "bytes", result.Bytes)
	}
	return result, nil
}

// SelectMigrationFile opens the native file picker for an import package.
func (s *AppService) SelectMigrationFile(language string) (string, error) {
	if !validMigrationLanguage(language) {
		return "", migration.ErrInvalidInput
	}
	if s.selectMigrationImport == nil {
		return "", errors.New("migration: unavailable")
	}
	path, err := s.selectMigrationImport(language)
	if err != nil {
		return "", errors.New("migration: dialog_failed")
	}
	return path, nil
}

// PreviewMigrationPackage decrypts only package metadata for user confirmation.
func (s *AppService) PreviewMigrationPackage(path, passphrase string) (migration.Preview, error) {
	if err := migration.ValidatePassphrase(passphrase); err != nil {
		return migration.Preview{}, err
	}
	s.migrationMu.Lock()
	defer s.migrationMu.Unlock()
	service, err := s.migrationService()
	if err != nil {
		return migration.Preview{}, err
	}
	preview, err := service.Preview(context.Background(), path, passphrase)
	if err != nil {
		return migration.Preview{}, err
	}
	if s.log != nil {
		s.log.Info("migration package previewed", "module", "migration", "operation", "preview",
			"ready", preview.Ready, "duplicate", preview.Duplicate, "unsupported", preview.Unsupported)
	}
	return preview, nil
}

// ImportMigrationPackage applies the package and refreshes derived catalogs.
func (s *AppService) ImportMigrationPackage(path, passphrase string) (migration.Result, error) {
	if err := migration.ValidatePassphrase(passphrase); err != nil {
		return migration.Result{}, err
	}
	s.migrationMu.Lock()
	defer s.migrationMu.Unlock()
	service, err := s.migrationService()
	if err != nil {
		return migration.Result{}, err
	}
	result, err := service.Import(context.Background(), path, passphrase)
	if err != nil {
		return migration.Result{}, err
	}
	s.refreshAgentCatalog()
	s.requestGoogleModelSync()
	s.requestModelSync()
	if s.log != nil {
		s.log.Info("migration package imported", "module", "migration", "operation", "import",
			"imported", result.Imported, "skipped", result.Skipped, "failed", result.Failed,
			"history", result.HistoryImported, "contents", result.ContentsImported)
	}
	return result, nil
}
