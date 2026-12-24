// Package migration exports and imports an encrypted cross-device migration package.
package migration

import (
	"errors"
	"unicode"
	"unicode/utf8"
)

const (
	// Format identifies the migration package format.
	Format = "omniproxy-migration"
	// FormatVersion is the current package format version.
	FormatVersion = 1
	// MinPassphraseRunes is the minimum user passphrase length.
	MinPassphraseRunes = 12
	// MaxPassphraseBytes bounds the user passphrase.
	MaxPassphraseBytes = 1024
)

var (
	// ErrInvalidInput means an export/import argument failed validation.
	ErrInvalidInput = errors.New("migration: invalid_input")
	// ErrInvalidPassphrase means the passphrase is empty, too short or malformed.
	ErrInvalidPassphrase = errors.New("migration: invalid_passphrase")
	// ErrInvalidPackage means the package is corrupt, unreadable or the passphrase is wrong.
	ErrInvalidPackage = errors.New("migration: invalid_package")
	// ErrUnsupportedVersion means the package format is newer than this build.
	ErrUnsupportedVersion = errors.New("migration: unsupported_version")
	// ErrUnavailable means a database or credential store operation failed.
	ErrUnavailable = errors.New("migration: unavailable")
)

// ExportInput is the UI request for exporting a migration package.
type ExportInput struct {
	Passphrase             string `json:"passphrase"`
	IncludeRequestContents bool   `json:"includeRequestContents"`
	Language               string `json:"language"`
}

// ExportOptions controls what an export writes into the package.
type ExportOptions struct {
	Passphrase             string
	IncludeRequestContents bool
	SourceProfile          string
}

// ExportResult reports what was written; it never contains credential values.
type ExportResult struct {
	Path                    string   `json:"path"`
	Cancelled               bool     `json:"cancelled"`
	Accounts                int      `json:"accounts"`
	SkippedAccounts         int      `json:"skippedAccounts"`
	RequestRecords          int      `json:"requestRecords"`
	IncludesHistory         bool     `json:"includesHistory"`
	IncludesRequestContents bool     `json:"includesRequestContents"`
	Bytes                   int64    `json:"bytes"`
	Warnings                []string `json:"warnings,omitempty"`
}

// AccountEntry is a credential-free preview or result row for one account.
type AccountEntry struct {
	Index        int    `json:"index"`
	Name         string `json:"name"`
	ProviderID   string `json:"providerId"`
	ProviderName string `json:"providerName"`
	AuthMethod   string `json:"authMethod"`
	Converted    bool   `json:"converted"`
	State        string `json:"state"`
}

// TableCount reports one table's row count and import state.
type TableCount struct {
	Name  string `json:"name"`
	Rows  int    `json:"rows"`
	State string `json:"state,omitempty"`
}

// Preview is the credential-free summary shown before import confirmation.
type Preview struct {
	Path                    string         `json:"path"`
	CreatedAt               string         `json:"createdAt"`
	AppVersion              string         `json:"appVersion"`
	FormatVersion           int            `json:"formatVersion"`
	IncludesHistory         bool           `json:"includesHistory"`
	IncludesRequestContents bool           `json:"includesRequestContents"`
	Accounts                []AccountEntry `json:"accounts"`
	Ready                   int            `json:"ready"`
	Duplicate               int            `json:"duplicate"`
	Conflict                int            `json:"conflict"`
	Unsupported             int            `json:"unsupported"`
	Tables                  []TableCount   `json:"tables"`
	TargetHasHistory        bool           `json:"targetHasHistory"`
	HistoryWillImport       bool           `json:"historyWillImport"`
}

// Result reports the outcome of an import.
type Result struct {
	Accounts              []AccountEntry `json:"accounts"`
	Imported              int            `json:"imported"`
	Skipped               int            `json:"skipped"`
	Failed                int            `json:"failed"`
	Tables                []TableCount   `json:"tables"`
	HistoryImported       bool           `json:"historyImported"`
	HistorySkippedReason  string         `json:"historySkippedReason,omitempty"`
	ContentsImported      bool           `json:"contentsImported"`
	ContentsSkippedReason string         `json:"contentsSkippedReason,omitempty"`
	AgentConnections      int            `json:"agentConnections"`
	Warnings              []string       `json:"warnings,omitempty"`
}

// ValidatePassphrase enforces the package passphrase boundary.
func ValidatePassphrase(value string) error {
	if !utf8.ValidString(value) || len(value) > MaxPassphraseBytes || utf8.RuneCountInString(value) < MinPassphraseRunes {
		return ErrInvalidPassphrase
	}
	for _, r := range value {
		if unicode.IsControl(r) {
			return ErrInvalidPassphrase
		}
	}
	return nil
}

type manifest struct {
	Format                  string       `json:"format"`
	Version                 int          `json:"version"`
	CreatedAt               string       `json:"createdAt"`
	AppVersion              string       `json:"appVersion"`
	SourceProfile           string       `json:"sourceProfile"`
	IncludesHistory         bool         `json:"includesHistory"`
	IncludesRequestContents bool         `json:"includesRequestContents"`
	Accounts                int          `json:"accounts"`
	Tables                  []TableCount `json:"tables"`
}
