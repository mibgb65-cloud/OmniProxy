package migration

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"omniproxy/internal/application/account"
	"omniproxy/internal/infrastructure/codex"
	"omniproxy/internal/infrastructure/credential"
	"omniproxy/internal/provider/antigravity"
	"omniproxy/internal/provider/dumate"
	"omniproxy/internal/provider/workbuddyai"
)

const (
	credAPIKey             = "api_key"
	credCodexAuthJSON      = "codex_auth_json"
	credGoogleSubscription = "google_subscription"
	credWorkBuddyLogin     = "workbuddy_login"
	credDuMateCookie       = "dumate_cookie"
	credNone               = "none"

	maxAPIKeyBytes = 8192
)

type credentialRecord struct {
	Kind string `json:"kind"`
	Data []byte `json:"data,omitempty"`
}

type accountRecord struct {
	ID               string           `json:"id"`
	ProviderID       string           `json:"providerId"`
	ProviderName     string           `json:"providerName,omitempty"`
	Name             string           `json:"name"`
	Priority         int              `json:"priority"`
	Enabled          bool             `json:"enabled"`
	CreatedAt        string           `json:"createdAt"`
	UpdatedAt        string           `json:"updatedAt"`
	AuthMethod       string           `json:"authMethod"`
	SourceAuthMethod string           `json:"sourceAuthMethod,omitempty"`
	AuthEmail        string           `json:"authEmail"`
	AuthPlan         string           `json:"authPlan"`
	AuthState        string           `json:"authState"`
	AuthAccountID    string           `json:"authAccountId"`
	Credential       credentialRecord `json:"credential"`
}

func (s *Service) exportCredential(ctx context.Context, acc accountRecord, providerKind, ref string) (credentialRecord, error) {
	if ref == "" {
		if acc.AuthMethod == account.AuthAPIKey {
			return credentialRecord{}, ErrUnavailable
		}
		return credentialRecord{Kind: credNone}, nil
	}
	switch acc.AuthMethod {
	case account.AuthAPIKey:
		var data []byte
		err := s.accounts.UseAPIKey(ctx, acc.ID, func(key []byte) error {
			data = append([]byte(nil), key...)
			return nil
		})
		if err != nil {
			return credentialRecord{}, ErrUnavailable
		}
		return credentialRecord{Kind: credAPIKey, Data: data}, nil
	case account.AuthCodexFile:
		var data []byte
		err := s.accounts.UseCodexAuth(ctx, acc.ID, func(raw []byte) error {
			data = append([]byte(nil), raw...)
			return nil
		})
		if err != nil {
			return credentialRecord{}, ErrUnavailable
		}
		return credentialRecord{Kind: credCodexAuthJSON, Data: data}, nil
	case account.AuthSubscription:
		return s.exportSubscriptionCredential(ctx, acc, providerKind)
	case account.AuthDuMateCookie:
		var data []byte
		err := s.accounts.UseDuMateCredentials(ctx, acc.ID, func(_ account.Item, cred dumate.Credentials) error {
			body, marshalErr := json.Marshal(cred)
			if marshalErr != nil {
				return marshalErr
			}
			data = body
			return nil
		})
		if err != nil {
			return credentialRecord{}, ErrUnavailable
		}
		return credentialRecord{Kind: credDuMateCookie, Data: data}, nil
	case account.AuthWorkBuddyLogin:
		var data []byte
		err := s.accounts.UseWorkBuddyCredentials(ctx, acc.ID, func(_ account.Item, cred workbuddyai.Credentials) error {
			body, marshalErr := json.Marshal(cred)
			if marshalErr != nil {
				return marshalErr
			}
			data = body
			return nil
		})
		if err != nil {
			return credentialRecord{}, ErrUnavailable
		}
		return credentialRecord{Kind: credWorkBuddyLogin, Data: data}, nil
	default:
		return credentialRecord{}, ErrInvalidInput
	}
}

func (s *Service) exportSubscriptionCredential(ctx context.Context, acc accountRecord, providerKind string) (credentialRecord, error) {
	switch providerKind {
	case "openai":
		if s.cacheRoot == "" || acc.AuthAccountID == "" {
			return credentialRecord{}, ErrUnavailable
		}
		_, profile, err := s.accounts.SubscriptionProfile(ctx, acc.ID)
		if err != nil {
			return credentialRecord{}, ErrUnavailable
		}
		home := filepath.Join(s.cacheRoot, profile)
		var body []byte
		useAuth := s.useCodexClientAuth
		if useAuth == nil {
			useAuth = codex.UseClientAuth
		}
		err = useAuth(home, acc.AuthAccountID, func(raw []byte) error {
			body = append([]byte(nil), raw...)
			return nil
		})
		if err != nil {
			return credentialRecord{}, ErrUnavailable
		}
		parsed, err := codex.ParseAuthFile(body)
		if err != nil || parsed.AccountID != acc.AuthAccountID {
			clear(body)
			return credentialRecord{}, ErrUnavailable
		}
		return credentialRecord{Kind: credCodexAuthJSON, Data: body}, nil
	case "google":
		var data []byte
		err := s.accounts.UseGoogleCredentials(ctx, acc.ID, func(_ account.Item, cred antigravity.Credentials) error {
			body, marshalErr := json.Marshal(cred)
			if marshalErr != nil {
				return marshalErr
			}
			data = body
			return nil
		})
		if err != nil {
			return credentialRecord{}, ErrUnavailable
		}
		return credentialRecord{Kind: credGoogleSubscription, Data: data}, nil
	default:
		return credentialRecord{}, ErrInvalidInput
	}
}

// validateCredential rejects corrupt or mismatched credentials before storing them.
func validateCredential(rec accountRecord) error {
	data := rec.Credential.Data
	if len(data) > credential.MaxSecretSize {
		return ErrInvalidInput
	}
	switch rec.Credential.Kind {
	case credNone:
		if rec.AuthMethod == account.AuthAPIKey {
			return ErrInvalidInput
		}
		return nil
	case credAPIKey:
		if rec.AuthMethod != account.AuthAPIKey || !validAPIKey(data) {
			return ErrInvalidInput
		}
	case credCodexAuthJSON:
		if rec.AuthMethod != account.AuthCodexFile {
			return ErrInvalidInput
		}
		auth, err := codex.ParseAuthFile(data)
		if err != nil || auth.AccountID == "" || auth.RefreshToken == "" || rec.AuthAccountID != "" && rec.AuthAccountID != auth.AccountID {
			return ErrInvalidInput
		}
	case credGoogleSubscription:
		if rec.AuthMethod != account.AuthSubscription {
			return ErrInvalidInput
		}
		var cred antigravity.Credentials
		if json.Unmarshal(data, &cred) != nil || !cred.Valid() || rec.AuthAccountID != "" && cred.Subject != rec.AuthAccountID {
			return ErrInvalidInput
		}
	case credWorkBuddyLogin:
		if rec.AuthMethod != account.AuthWorkBuddyLogin {
			return ErrInvalidInput
		}
		if _, err := workbuddyai.ParseCredentials(data); err != nil {
			return ErrInvalidInput
		}
	case credDuMateCookie:
		if rec.AuthMethod != account.AuthDuMateCookie {
			return ErrInvalidInput
		}
		if _, err := dumate.ParseCredentials(data); err != nil {
			return ErrInvalidInput
		}
	default:
		return ErrInvalidInput
	}
	return nil
}

func validAPIKey(data []byte) bool {
	key := strings.TrimSpace(string(data))
	if key == "" || !utf8.ValidString(key) || len(key) > maxAPIKeyBytes {
		return false
	}
	for _, r := range key {
		if unicode.IsControl(r) {
			return false
		}
	}
	return true
}
