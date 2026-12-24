package migration

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"strings"

	"omniproxy/internal/application/account"
)

type querier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

type identityIndex struct {
	identities map[string]string
	ids        map[string]bool
}

func newIdentityIndex() *identityIndex {
	return &identityIndex{identities: map[string]string{}, ids: map[string]bool{}}
}

func (idx *identityIndex) add(id, identity string) {
	idx.ids[id] = true
	if identity != "" {
		idx.identities[identity] = id
	}
}

func (idx *identityIndex) find(id, identity string) (existingID string, duplicate, conflict bool) {
	if identity != "" {
		if found, ok := idx.identities[identity]; ok {
			return found, true, false
		}
	}
	if idx.ids[id] {
		return id, false, true
	}
	return "", false, false
}

func apiKeyIdentity(providerID string, key []byte) string {
	sum := sha256.Sum256([]byte(providerID + "\x00" + strings.TrimSpace(string(key))))
	return "key:" + providerID + ":" + hex.EncodeToString(sum[:])
}

func officialIdentity(providerID, authAccountID string) string {
	if authAccountID == "" {
		return ""
	}
	return "acct:" + providerID + "\x00" + authAccountID
}

func accountIdentity(rec accountRecord) (string, error) {
	if rec.AuthMethod == account.AuthAPIKey {
		if rec.Credential.Kind != credAPIKey || len(rec.Credential.Data) == 0 {
			return "", ErrInvalidInput
		}
		return apiKeyIdentity(rec.ProviderID, rec.Credential.Data), nil
	}
	return officialIdentity(rec.ProviderID, rec.AuthAccountID), nil
}

// buildTargetIndex reads existing account identities for duplicate detection.
// An unreadable existing API Key credential only disables fingerprint matching.
func buildTargetIndex(ctx context.Context, q querier, store Store) (*identityIndex, []string, error) {
	rows, err := q.QueryContext(ctx, `SELECT a.id,a.provider_id,a.auth_method,a.auth_account_id,a.credential_ref FROM accounts a ORDER BY a.id`)
	if err != nil {
		return nil, nil, ErrUnavailable
	}
	defer rows.Close()
	index := newIdentityIndex()
	warnings := []string{}
	for rows.Next() {
		var id, providerID, method, accountID, ref string
		if err := rows.Scan(&id, &providerID, &method, &accountID, &ref); err != nil {
			return nil, nil, ErrUnavailable
		}
		identity := officialIdentity(providerID, accountID)
		if method == account.AuthAPIKey || method == "" {
			identity = ""
			if ref != "" {
				key, getErr := store.Get(ref)
				if getErr != nil {
					warnings = append(warnings, "target_credential_unavailable")
				} else {
					identity = apiKeyIdentity(providerID, key)
					clear(key)
				}
			}
		}
		index.add(id, identity)
	}
	if rows.Err() != nil {
		return nil, nil, ErrUnavailable
	}
	return index, dedupeCodes(warnings), nil
}

func targetHasHistory(ctx context.Context, q querier) (bool, error) {
	var count int64
	err := q.QueryRowContext(ctx, `SELECT
		COALESCE((SELECT requests FROM usage_totals WHERE id=1),0) +
		(SELECT COUNT(*) FROM request_records) +
		(SELECT COUNT(*) FROM usage_buckets) +
		(SELECT COUNT(*) FROM usage_accounts) +
		(SELECT COUNT(*) FROM dashboard_buckets)`).Scan(&count)
	if err != nil {
		return false, ErrUnavailable
	}
	return count > 0, nil
}
