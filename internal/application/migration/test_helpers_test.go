package migration

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"omniproxy/internal/application/account"
	"omniproxy/internal/infrastructure/database"
	"omniproxy/internal/provider/antigravity"
	"omniproxy/internal/provider/dumate"
	"omniproxy/internal/provider/workbuddyai"
)

const testPassphrase = "correct-horse-battery"

type memStore struct {
	values map[string][]byte
	seq    int
	puts   int
	failAt int
}

func newMemStore() *memStore {
	return &memStore{values: map[string][]byte{}}
}

func (s *memStore) Put(data []byte) (string, error) {
	s.puts++
	if s.failAt > 0 && s.puts == s.failAt {
		return "", errors.New("store failure")
	}
	s.seq++
	ref := fmt.Sprintf("ref-%d", s.seq)
	s.values[ref] = append([]byte(nil), data...)
	return ref, nil
}

func (s *memStore) Get(ref string) ([]byte, error) {
	value, ok := s.values[ref]
	if !ok {
		return nil, errors.New("missing credential")
	}
	return append([]byte(nil), value...), nil
}

func (s *memStore) Delete(ref string) error {
	delete(s.values, ref)
	return nil
}

func newTestService(t *testing.T) (*Service, *memStore) {
	t.Helper()
	db, err := database.Open(database.Config{Path: filepath.Join(t.TempDir(), "omniproxy.db")})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := database.Migrate(context.Background(), db, os.DirFS("../../../migrations")); err != nil {
		t.Fatal(err)
	}
	store := newMemStore()
	service := New(db, account.NewService(db, store), store, t.TempDir(), "2.5.2-test")
	service.workFactor = 10
	return service, store
}

func codexAuthJSON(accountID, email string) []byte {
	body := map[string]any{
		"auth_mode": "chatgpt",
		"tokens": map[string]string{
			"id_token":      "x.e30.y",
			"access_token":  "access-" + accountID,
			"refresh_token": "refresh-" + accountID,
			"account_id":    accountID,
		},
	}
	body["email"] = email
	data, _ := json.Marshal(body)
	return data
}

func googleCredentialJSON(t *testing.T, subject string) []byte {
	t.Helper()
	cred := antigravity.Credentials{
		OAuthConfig: antigravity.OAuthConfig{
			ClientID:     "1071006060591-tmhssin2h21lcre235vtolojh4g403ep.apps.googleusercontent.com",
			ClientSecret: "GOCSPX-" + strings.Repeat("a", 28),
		},
		AccessToken: "google-access-" + subject, RefreshToken: "google-refresh-" + subject,
		ExpiresAt: time.Now().Add(time.Hour), Subject: subject, Email: subject + "@example.test",
		Project: "project-" + subject, Plan: "pro-tier",
	}
	data, err := json.Marshal(cred)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func workBuddyCredentialJSON(t *testing.T, uid string) []byte {
	t.Helper()
	data, err := json.Marshal(workbuddyai.Credentials{
		AccessToken: "wb-access-" + uid, RefreshToken: "wb-refresh-" + uid, UID: uid,
		AccountName: "WorkBuddy " + uid, Plan: "free",
	})
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func dumateCredentialJSON(t *testing.T, id string) []byte {
	t.Helper()
	data, err := json.Marshal(dumate.Credentials{
		Cookies: []dumate.Cookie{{Name: dumate.SessionCookie, Value: "cookie-" + id}},
		Source:  dumate.SourceManual, AccountID: id, Name: "DuMate " + id,
	})
	if err != nil {
		t.Fatal(err)
	}
	return data
}

type seedAccount struct {
	ID            string
	ProviderID    string
	Name          string
	AuthMethod    string
	AuthState     string
	AuthEmail     string
	AuthPlan      string
	AuthAccountID string
	Credential    []byte
}

func seedAccountRow(t *testing.T, svc *Service, store *memStore, seed seedAccount) {
	t.Helper()
	ref := ""
	if seed.Credential != nil {
		var err error
		ref, err = store.Put(seed.Credential)
		if err != nil {
			t.Fatal(err)
		}
	}
	_, err := svc.db.Exec(`INSERT INTO accounts(id,provider_id,name,credential_ref,priority,enabled,created_at,updated_at,
		auth_method,auth_email,auth_plan,auth_state,auth_account_id) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		seed.ID, seed.ProviderID, seed.Name, ref, 0, 1, "2026-12-24T00:00:00Z", "2026-12-24T00:00:00Z",
		seed.AuthMethod, seed.AuthEmail, seed.AuthPlan, seed.AuthState, seed.AuthAccountID)
	if err != nil {
		t.Fatal(err)
	}
}

func execSQL(t *testing.T, svc *Service, query string, args ...any) {
	t.Helper()
	if _, err := svc.db.Exec(query, args...); err != nil {
		t.Fatalf("exec %q: %v", query, err)
	}
}

func proxyRefColumn(t *testing.T, svc *Service) string {
	t.Helper()
	var name string
	if err := svc.db.QueryRow(`SELECT name FROM pragma_table_info('proxy_settings') WHERE name LIKE '%_ref'`).Scan(&name); err != nil {
		t.Fatal(err)
	}
	return name
}

func exportPackage(t *testing.T, svc *Service, includeContents bool) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "migration.omnimigrate")
	result, err := svc.Export(context.Background(), path, ExportOptions{
		Passphrase: testPassphrase, IncludeRequestContents: includeContents, SourceProfile: "test",
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Bytes == 0 {
		t.Fatal("export produced empty file")
	}
	return path
}

func countRows(t *testing.T, svc *Service, table string) int {
	t.Helper()
	var count int
	if err := svc.db.QueryRow("SELECT COUNT(*) FROM " + quoteIdent(table)).Scan(&count); err != nil {
		t.Fatal(err)
	}
	return count
}

func seedFullSource(t *testing.T) (*Service, *memStore, map[string][]byte) {
	t.Helper()
	svc, store := newTestService(t)
	secrets := map[string][]byte{}
	seedAccounts(t, svc, store, secrets)
	seedConfig(t, svc, store)
	seedHistory(t, svc)
	return svc, store, secrets
}

func seedAccounts(t *testing.T, svc *Service, store *memStore, secrets map[string][]byte) {
	t.Helper()
	execSQL(t, svc, `UPDATE providers SET enabled=0 WHERE id='builtin_deepseek'`)
	execSQL(t, svc, `INSERT INTO providers(id,kind,name,base_url,enabled,created_at,updated_at,source,proxy_mode)
		VALUES('custom-1','openai-compatible','Custom','https://example.test',1,'t','t','custom','proxy')`)
	apiKey := []byte("sk-deepseek-roundtrip-only")
	secrets["apiKey"] = apiKey
	seedAccountRow(t, svc, store, seedAccount{ID: "acc-api", ProviderID: "builtin_deepseek", Name: "DS Key", AuthMethod: account.AuthAPIKey, Credential: apiKey})
	seedAccountRow(t, svc, store, seedAccount{ID: "acc-mimo", ProviderID: "builtin_mimo", Name: "MiMo Key", AuthMethod: account.AuthAPIKey, Credential: []byte("sk-mimo-roundtrip-only")})
	codexSelf := codexAuthJSON("acct-self", "codex@example.test")
	secrets["codexSelf"] = codexSelf
	seedAccountRow(t, svc, store, seedAccount{ID: "acc-codex", ProviderID: "builtin_openai", Name: "Codex Self", AuthMethod: account.AuthCodexFile, AuthState: "authenticated", AuthEmail: "codex@example.test", AuthPlan: "plus", AuthAccountID: "acct-self", Credential: codexSelf})
	profile := strings.Repeat("a", 32)
	locator, _ := json.Marshal(map[string]any{"kind": "codex-keyring", "profile": profile})
	seedAccountRow(t, svc, store, seedAccount{ID: "acc-iso", ProviderID: "builtin_openai", Name: "Codex Isolated", AuthMethod: account.AuthSubscription, AuthState: "authenticated", AuthEmail: "iso@example.test", AuthPlan: "pro", AuthAccountID: "acct-iso", Credential: locator})
	isolatedAuth := codexAuthJSON("acct-iso", "iso@example.test")
	secrets["codexIso"] = isolatedAuth
	svc.useCodexClientAuth = func(home, expectedID string, consume func([]byte) error) error {
		if expectedID != "acct-iso" || home != filepath.Join(svc.cacheRoot, profile) {
			return errors.New("unexpected isolated auth lookup")
		}
		return consume(append([]byte(nil), isolatedAuth...))
	}
	wb := workBuddyCredentialJSON(t, "uid-1")
	secrets["workbuddy"] = wb
	seedAccountRow(t, svc, store, seedAccount{ID: "acc-wb", ProviderID: "builtin_workbuddy_ai", Name: "WB", AuthMethod: account.AuthWorkBuddyLogin, AuthState: "authenticated", AuthAccountID: "uid-1", AuthPlan: "free", Credential: wb})
	dm := dumateCredentialJSON(t, "dm-1")
	secrets["dumate"] = dm
	seedAccountRow(t, svc, store, seedAccount{ID: "acc-dm", ProviderID: "builtin_dumate", Name: "DM", AuthMethod: account.AuthDuMateCookie, AuthState: "authenticated", AuthAccountID: "dm-1", Credential: dm})
	google := googleCredentialJSON(t, "1001")
	secrets["google"] = google
	seedAccountRow(t, svc, store, seedAccount{ID: "acc-gg", ProviderID: "builtin_google", Name: "Google", AuthMethod: account.AuthSubscription, AuthState: "authenticated", AuthAccountID: "1001", AuthEmail: "1001@example.test", AuthPlan: "pro-tier", Credential: google})
	seedAccountRow(t, svc, store, seedAccount{ID: "acc-out", ProviderID: "builtin_google", Name: "Google Out", AuthMethod: account.AuthSubscription, AuthState: "logged_out", AuthAccountID: "1002"})
}

func seedConfig(t *testing.T, svc *Service, store *memStore) {
	t.Helper()
	execSQL(t, svc, `INSERT INTO model_routes(id,alias,provider_id,model,account_id,enabled,created_at,updated_at)
		VALUES('r1','alias-api','builtin_deepseek','deepseek-chat','acc-api',1,'t','t')`)
	execSQL(t, svc, `INSERT INTO model_routes(id,alias,provider_id,model,account_id,enabled,created_at,updated_at)
		VALUES('r2','alias-iso','builtin_openai','gpt-5','acc-iso',1,'t','t')`)
	execSQL(t, svc, `INSERT INTO model_provider_preferences(model,provider_id,updated_at,provider_order) VALUES('m1','builtin_deepseek','t','["builtin_deepseek"]')`)
	execSQL(t, svc, `INSERT INTO model_effort_pins(model_id,effort,updated_at) VALUES('gpt-5','high','t')`)
	execSQL(t, svc, `UPDATE routing_settings SET mode='independent' WHERE id=1`)
	execSQL(t, svc, `INSERT INTO model_exposure(model,created_at,updated_at) VALUES('m-hidden','t','t')`)
	execSQL(t, svc, `UPDATE codex_settings SET websocket_enabled=0,auto_quota_activation=1,account_rotation_mode='balanced',upstream_base_url='https://x.test/codex',gateway_mode='official' WHERE id=1`)
	execSQL(t, svc, `UPDATE gateway_failover_settings SET enabled=0 WHERE id=1`)
	refCol := proxyRefColumn(t, svc)
	proxyRef, err := store.Put([]byte("proxy-pass-roundtrip"))
	if err != nil {
		t.Fatal(err)
	}
	execSQL(t, svc, `UPDATE proxy_settings SET enabled=1,scheme='http',host='127.0.0.1',port=8080,username='u',`+quoteIdent(refCol)+`=?,no_proxy='localhost',updated_at='t' WHERE id=1`, proxyRef)
	execSQL(t, svc, `UPDATE mimo_settings SET preferred_billing_mode='payg' WHERE id=1`)
	execSQL(t, svc, `UPDATE stepfun_settings SET preferred_billing_mode='payg' WHERE id=1`)
	execSQL(t, svc, `UPDATE kimi_settings SET preferred_billing_mode='payg',preferred_region='global' WHERE id=1`)
	execSQL(t, svc, `UPDATE river_settings SET account_rotation_mode='balanced' WHERE id=1`)
	execSQL(t, svc, `UPDATE google_settings SET account_rotation_mode='balanced',preferred_subscription_tier='g1-pro-tier' WHERE id=1`)
	execSQL(t, svc, `UPDATE request_retention SET max_records=500,record_content=1 WHERE id=1`)
	keyRef, err := store.Put([]byte("opk_roundtrip_agent_key"))
	if err != nil {
		t.Fatal(err)
	}
	execSQL(t, svc, `INSERT INTO agent_connections(client,credential_ref,enabled,updated_at) VALUES('claude',?,1,'t')`, keyRef)
	execSQL(t, svc, `INSERT INTO mimo_account_options(account_id,region,billing_mode,config_version) VALUES('acc-mimo','sgp','token_plan',2)`)
	var version string
	if err := svc.db.QueryRow(`SELECT version FROM account_catalog_versions WHERE id='acc-iso'`).Scan(&version); err != nil {
		t.Fatal(err)
	}
	execSQL(t, svc, `INSERT INTO account_models(account_id,model,name,fetched_at,account_version,metadata_json) VALUES('acc-iso','gpt-5','GPT-5','t',?,'{"context":123}')`, version)
	execSQL(t, svc, `INSERT INTO google_project_bindings(account_id,project_id,credential_version,updated_at) VALUES('acc-gg','proj-1','v1','t')`)
}

func seedHistory(t *testing.T, svc *Service) {
	t.Helper()
	execSQL(t, svc, `INSERT INTO request_records(id,started_at,day,protocol,transport,model,provider_id,provider_name,account_id,account_name,state,status_code,input_tokens,output_tokens,usage_complete)
		VALUES('req-1','2026-12-24T00:00:00Z','2026-12-24','chat','http','m1','builtin_deepseek','DeepSeek','acc-api','DS Key','success',200,10,20,1)`)
	execSQL(t, svc, `INSERT INTO request_attempts(request_id,attempt_index,started_at,provider_id,provider_name,account_id,account_name,model,state,status_code)
		VALUES('req-1',1,'2026-12-24T00:00:00Z','builtin_deepseek','DeepSeek','acc-api','DS Key','m1','success',200)`)
	execSQL(t, svc, `UPDATE usage_totals SET requests=3,completed_usage=3,input_tokens=10,output_tokens=20 WHERE id=1`)
	execSQL(t, svc, `INSERT INTO usage_buckets(day,subject,model,provider_name,account_name,email,workspace_id,requests,completed_usage,input_tokens,output_tokens)
		VALUES('2026-12-24','subject-1','m1','DeepSeek','DS Key','','',3,3,10,20)`)
	execSQL(t, svc, `INSERT INTO usage_provider_models(provider_id,provider_name,model,requests,completed_usage,input_tokens,output_tokens)
		VALUES('builtin_deepseek','DeepSeek','m1',3,3,10,20)`)
	execSQL(t, svc, `INSERT INTO usage_accounts(subject,provider_name,account_name,requests,completed_usage,input_tokens,output_tokens)
		VALUES('subject-1','DeepSeek','DS Key',3,3,10,20)`)
	execSQL(t, svc, `INSERT INTO dashboard_buckets(bucket,requests,success,latency_ms,input_tokens,output_tokens,complete_usage,first_token_ms,first_token_samples)
		VALUES(900,1,1,100,10,20,1,10,1)`)
	execSQL(t, svc, `UPDATE dashboard_meta SET captured_from=123,history_incomplete=0 WHERE id=1`)
	execSQL(t, svc, `INSERT INTO request_contents(request_id,data,format,preview,original_bytes,stored_bytes,truncated,captured_at)
		VALUES('req-1',?,'text','hi',2,2,0,'2026-12-24T00:00:00Z')`, []byte("hi"))
}
