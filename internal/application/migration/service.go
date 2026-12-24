package migration

import (
	"database/sql"

	"omniproxy/internal/application/account"
	"omniproxy/internal/infrastructure/codex"
)

// Store is the protected credential storage used for export and import.
type Store interface {
	Put([]byte) (string, error)
	Get(string) ([]byte, error)
	Delete(string) error
}

// Service exports and imports encrypted cross-device migration packages.
type Service struct {
	db                 *sql.DB
	accounts           *account.Service
	store              Store
	cacheRoot          string
	appVersion         string
	workFactor         int
	useCodexClientAuth func(home, expectedID string, consume func([]byte) error) error
}

// New creates a migration service. cacheRoot is the isolated Codex auth root
// for the current profile; appVersion is recorded in the package manifest.
func New(db *sql.DB, accounts *account.Service, store Store, cacheRoot, appVersion string) *Service {
	return &Service{db: db, accounts: accounts, store: store, cacheRoot: cacheRoot, appVersion: appVersion, useCodexClientAuth: codex.UseClientAuth}
}
