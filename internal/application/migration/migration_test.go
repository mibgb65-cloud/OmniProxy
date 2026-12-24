package migration

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"omniproxy/internal/application/account"
	"omniproxy/internal/provider/antigravity"
	"omniproxy/internal/provider/dumate"
	"omniproxy/internal/provider/workbuddyai"
)

func TestExportImportRoundTrip(t *testing.T) {
	ctx := context.Background()
	source, sourceStore, secrets := seedFullSource(t)
	path := exportPackage(t, source, true)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for name, secret := range secrets {
		if strings.Contains(string(raw), string(secret)) {
			t.Fatalf("package contains plaintext %s credential", name)
		}
	}
	if strings.Contains(string(raw), "sk-deepseek-roundtrip-only") || strings.Contains(string(raw), "proxy-pass-roundtrip") {
		t.Fatal("package contains plaintext secret")
	}
	target, targetStore := newTestService(t)
	targetStore.seq = 1000
	preview, err := target.Preview(ctx, path, testPassphrase)
	if err != nil {
		t.Fatal(err)
	}
	if preview.Ready != 8 || preview.Duplicate != 0 || preview.Unsupported != 0 || len(preview.Accounts) != 8 {
		t.Fatalf("preview=%+v", preview)
	}
	if !preview.IncludesHistory || !preview.IncludesRequestContents || preview.TargetHasHistory || !preview.HistoryWillImport {
		t.Fatalf("preview flags=%+v", preview)
	}
	encoded, _ := json.Marshal(preview)
	for _, secret := range []string{"sk-deepseek-roundtrip-only", "proxy-pass-roundtrip", "opk_roundtrip_agent_key", "access-acct-iso"} {
		if strings.Contains(string(encoded), secret) {
			t.Fatalf("preview leaked %q", secret)
		}
	}
	var converted *AccountEntry
	for i := range preview.Accounts {
		if preview.Accounts[i].ProviderID == "builtin_openai" && preview.Accounts[i].Name == "Codex Isolated" {
			converted = &preview.Accounts[i]
		}
	}
	if converted == nil || !converted.Converted || converted.AuthMethod != account.AuthCodexFile {
		t.Fatalf("isolated preview entry=%+v", converted)
	}
	result, err := target.Import(ctx, path, testPassphrase)
	if err != nil {
		t.Fatal(err)
	}
	if result.Imported != 8 || result.Skipped != 0 || result.Failed != 0 {
		t.Fatalf("result=%+v", result)
	}
	if !result.HistoryImported || !result.ContentsImported || result.AgentConnections != 1 {
		t.Fatalf("result flags=%+v", result)
	}
	assertImportedAccounts(t, target, targetStore, source, sourceStore, secrets)
	assertImportedConfig(t, target, targetStore)
	assertImportedHistory(t, target)
	assertReimportSkipsEverything(t, target, targetStore, path)
}

func assertImportedAccounts(t *testing.T, target *Service, targetStore *memStore, source *Service, sourceStore *memStore, secrets map[string][]byte) {
	t.Helper()
	ctx := context.Background()
	if count := countRows(t, target, "accounts"); count != 8 {
		t.Fatalf("accounts count=%d", count)
	}
	for _, id := range []string{"acc-api", "acc-codex", "acc-iso", "acc-wb", "acc-dm", "acc-gg"} {
		var sourceRef, targetRef string
		if err := source.db.QueryRow(`SELECT credential_ref FROM accounts WHERE id=?`, id).Scan(&sourceRef); err != nil {
			t.Fatal(err)
		}
		if err := target.db.QueryRow(`SELECT credential_ref FROM accounts WHERE id=?`, id).Scan(&targetRef); err != nil {
			t.Fatal(err)
		}
		if sourceRef == targetRef || targetRef == "" {
			t.Fatalf("account %s credential ref not re-protected", id)
		}
		if targetStore.values[targetRef] == nil {
			t.Fatalf("account %s target credential missing", id)
		}
	}
	var method, state, ref, email string
	if err := target.db.QueryRow(`SELECT auth_method,auth_state,auth_email,credential_ref FROM accounts WHERE id='acc-iso'`).Scan(&method, &state, &email, &ref); err != nil {
		t.Fatal(err)
	}
	if method != account.AuthCodexFile || state != "authenticated" || email != "iso@example.test" || string(targetStore.values[ref]) != string(secrets["codexIso"]) {
		t.Fatalf("converted account method=%s state=%s email=%s", method, state, email)
	}
	var outRef string
	if err := target.db.QueryRow(`SELECT credential_ref FROM accounts WHERE id='acc-out'`).Scan(&outRef); err != nil || outRef != "" {
		t.Fatalf("logged-out account ref=%q err=%v", outRef, err)
	}
	accounts := account.NewService(target.db, targetStore)
	if err := accounts.UseAPIKey(ctx, "acc-api", func(key []byte) error {
		if string(key) != string(secrets["apiKey"]) {
			t.Fatalf("api key mismatch")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := accounts.UseCodexAuth(ctx, "acc-iso", func(body []byte) error {
		if string(body) != string(secrets["codexIso"]) {
			t.Fatal("isolated codex auth mismatch")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := accounts.UseGoogleCredentials(ctx, "acc-gg", func(_ account.Item, cred antigravity.Credentials) error {
		if cred.Subject != "1001" || cred.RefreshToken != "google-refresh-1001" {
			t.Fatalf("google credential mismatch: %+v", cred)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := accounts.UseWorkBuddyCredentials(ctx, "acc-wb", func(_ account.Item, cred workbuddyai.Credentials) error {
		if cred.UID != "uid-1" || cred.AccessToken != "wb-access-uid-1" {
			t.Fatalf("workbuddy credential mismatch: %+v", cred)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := accounts.UseDuMateCredentials(ctx, "acc-dm", func(_ account.Item, cred dumate.Credentials) error {
		if cred.AccountID != "dm-1" || len(cred.Cookies) == 0 {
			t.Fatalf("dumate credential mismatch: %+v", cred)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	_ = sourceStore
}

func assertImportedConfig(t *testing.T, target *Service, targetStore *memStore) {
	t.Helper()
	var enabled int
	if err := target.db.QueryRow(`SELECT enabled FROM providers WHERE id='builtin_deepseek'`).Scan(&enabled); err != nil || enabled != 0 {
		t.Fatalf("builtin provider state=%d err=%v", enabled, err)
	}
	var baseURL, proxyMode string
	if err := target.db.QueryRow(`SELECT base_url,proxy_mode FROM providers WHERE id='custom-1'`).Scan(&baseURL, &proxyMode); err != nil || baseURL != "https://example.test" || proxyMode != "proxy" {
		t.Fatalf("custom provider=%s/%s err=%v", baseURL, proxyMode, err)
	}
	var accountID string
	if err := target.db.QueryRow(`SELECT account_id FROM model_routes WHERE alias='alias-api'`).Scan(&accountID); err != nil || accountID != "acc-api" {
		t.Fatalf("route account=%s err=%v", accountID, err)
	}
	var mode string
	if err := target.db.QueryRow(`SELECT mode FROM routing_settings WHERE id=1`).Scan(&mode); err != nil || mode != "independent" {
		t.Fatalf("routing mode=%s err=%v", mode, err)
	}
	var exposed int
	if err := target.db.QueryRow(`SELECT COUNT(*) FROM model_exposure WHERE model='m-hidden'`).Scan(&exposed); err != nil || exposed != 1 {
		t.Fatalf("model exposure count=%d err=%v", exposed, err)
	}
	var ws, auto int
	var rot, upstream, gw string
	if err := target.db.QueryRow(`SELECT websocket_enabled,auto_quota_activation,account_rotation_mode,upstream_base_url,gateway_mode FROM codex_settings WHERE id=1`).
		Scan(&ws, &auto, &rot, &upstream, &gw); err != nil {
		t.Fatal(err)
	}
	if ws != 0 || auto != 1 || rot != "balanced" || upstream != "https://x.test/codex" || gw != "official" {
		t.Fatalf("codex settings=%d/%d/%s/%s/%s", ws, auto, rot, upstream, gw)
	}
	refCol := proxyRefColumn(t, target)
	var proxyEnabled, proxyPort int
	var proxyHost, proxyUser, proxyRef string
	if err := target.db.QueryRow(`SELECT enabled,host,port,username,`+quoteIdent(refCol)+` FROM proxy_settings WHERE id=1`).
		Scan(&proxyEnabled, &proxyHost, &proxyPort, &proxyUser, &proxyRef); err != nil {
		t.Fatal(err)
	}
	if proxyEnabled != 1 || proxyHost != "127.0.0.1" || proxyPort != 8080 || proxyUser != "u" || string(targetStore.values[proxyRef]) != "proxy-pass-roundtrip" {
		t.Fatalf("proxy settings=%d/%s/%d/%s", proxyEnabled, proxyHost, proxyPort, proxyUser)
	}
	var agentRef string
	if err := target.db.QueryRow(`SELECT credential_ref FROM agent_connections WHERE client='claude'`).Scan(&agentRef); err != nil || string(targetStore.values[agentRef]) != "opk_roundtrip_agent_key" {
		t.Fatalf("agent connection ref=%s err=%v", agentRef, err)
	}
	var maxRecords, recordContent int
	if err := target.db.QueryRow(`SELECT max_records,record_content FROM request_retention WHERE id=1`).Scan(&maxRecords, &recordContent); err != nil || maxRecords != 500 || recordContent != 1 {
		t.Fatalf("retention=%d/%d err=%v", maxRecords, recordContent, err)
	}
	var region, billing string
	var configVersion int
	if err := target.db.QueryRow(`SELECT region,billing_mode,config_version FROM mimo_account_options WHERE account_id='acc-mimo'`).Scan(&region, &billing, &configVersion); err != nil || region != "sgp" || billing != "token_plan" || configVersion != 2 {
		t.Fatalf("mimo options=%s/%s/%d err=%v", region, billing, configVersion, err)
	}
	var projectID string
	if err := target.db.QueryRow(`SELECT project_id FROM google_project_bindings WHERE account_id='acc-gg'`).Scan(&projectID); err != nil || projectID != "proj-1" {
		t.Fatalf("google binding=%s err=%v", projectID, err)
	}
	var modelVersion, currentVersion string
	if err := target.db.QueryRow(`SELECT account_version FROM account_models WHERE account_id='acc-iso' AND model='gpt-5'`).Scan(&modelVersion); err != nil {
		t.Fatal(err)
	}
	if err := target.db.QueryRow(`SELECT version FROM account_catalog_versions WHERE id='acc-iso'`).Scan(&currentVersion); err != nil {
		t.Fatal(err)
	}
	if modelVersion != currentVersion {
		t.Fatalf("catalog version not rebound: %s != %s", modelVersion, currentVersion)
	}
	var providerOrder, effort string
	if err := target.db.QueryRow(`SELECT provider_order FROM model_provider_preferences WHERE model='m1'`).Scan(&providerOrder); err != nil || providerOrder != `["builtin_deepseek"]` {
		t.Fatalf("provider order=%s err=%v", providerOrder, err)
	}
	if err := target.db.QueryRow(`SELECT effort FROM model_effort_pins WHERE model_id='gpt-5'`).Scan(&effort); err != nil || effort != "high" {
		t.Fatalf("effort pin=%s err=%v", effort, err)
	}
}

func assertImportedHistory(t *testing.T, target *Service) {
	t.Helper()
	if count := countRows(t, target, "request_records"); count != 1 {
		t.Fatalf("request_records=%d", count)
	}
	if count := countRows(t, target, "request_attempts"); count != 1 {
		t.Fatalf("request_attempts=%d", count)
	}
	var requests, inputTokens int
	if err := target.db.QueryRow(`SELECT requests,input_tokens FROM usage_totals WHERE id=1`).Scan(&requests, &inputTokens); err != nil || requests != 3 || inputTokens != 10 {
		t.Fatalf("usage totals=%d/%d err=%v", requests, inputTokens, err)
	}
	if count := countRows(t, target, "usage_buckets"); count != 1 {
		t.Fatalf("usage_buckets=%d", count)
	}
	if count := countRows(t, target, "dashboard_buckets"); count != 1 {
		t.Fatalf("dashboard_buckets=%d", count)
	}
	var capturedFrom int
	if err := target.db.QueryRow(`SELECT captured_from FROM dashboard_meta WHERE id=1`).Scan(&capturedFrom); err != nil || capturedFrom != 123 {
		t.Fatalf("dashboard meta=%d err=%v", capturedFrom, err)
	}
	var data []byte
	if err := target.db.QueryRow(`SELECT data FROM request_contents WHERE request_id='req-1'`).Scan(&data); err != nil || string(data) != "hi" {
		t.Fatalf("request content=%q err=%v", data, err)
	}
}

func assertReimportSkipsEverything(t *testing.T, target *Service, targetStore *memStore, path string) {
	t.Helper()
	ctx := context.Background()
	preview, err := target.Preview(ctx, path, testPassphrase)
	if err != nil {
		t.Fatal(err)
	}
	if preview.Ready != 0 || preview.Duplicate != 8 || preview.Conflict != 0 || preview.Unsupported != 0 {
		t.Fatalf("reimport preview=%+v", preview)
	}
	if !preview.TargetHasHistory || preview.HistoryWillImport {
		t.Fatalf("reimport preview history flags=%+v", preview)
	}
	putsBefore := targetStore.puts
	result, err := target.Import(ctx, path, testPassphrase)
	if err != nil {
		t.Fatal(err)
	}
	if result.Imported != 0 || result.Skipped != 8 || result.Failed != 0 {
		t.Fatalf("reimport result=%+v", result)
	}
	if result.HistoryImported || result.HistorySkippedReason != "target_has_history" || result.ContentsImported || result.ContentsSkippedReason != "history_skipped" {
		t.Fatalf("reimport history flags=%+v", result)
	}
	if targetStore.puts != putsBefore {
		t.Fatal("duplicate import wrote new credentials")
	}
	if count := countRows(t, target, "request_records"); count != 1 {
		t.Fatalf("history duplicated: %d", count)
	}
}

func TestExportWithoutContentsAndCredentialFailure(t *testing.T) {
	ctx := context.Background()
	source, sourceStore := newTestService(t)
	seedAccountRow(t, source, sourceStore, seedAccount{ID: "acc-api", ProviderID: "builtin_deepseek", Name: "DS", AuthMethod: account.AuthAPIKey, Credential: []byte("sk-only-test")})
	seedAccountRow(t, source, sourceStore, seedAccount{ID: "acc-broken", ProviderID: "builtin_openai", Name: "Broken", AuthMethod: account.AuthCodexFile, AuthState: "authenticated", AuthAccountID: "acct-broken", Credential: []byte(`{"broken":true}`)})
	seedHistory(t, source)
	path := filepath.Join(t.TempDir(), "no-contents.omnimigrate")
	result, err := source.Export(ctx, path, ExportOptions{Passphrase: testPassphrase})
	if err != nil {
		t.Fatal(err)
	}
	if result.Accounts != 1 || result.SkippedAccounts != 1 || result.IncludesRequestContents || result.RequestRecords != 1 {
		t.Fatalf("export result=%+v", result)
	}
	if len(result.Warnings) == 0 || result.Warnings[0] != "account_credential_unavailable" {
		t.Fatalf("warnings=%v", result.Warnings)
	}
	target, _ := newTestService(t)
	preview, err := target.Preview(ctx, path, testPassphrase)
	if err != nil {
		t.Fatal(err)
	}
	if preview.IncludesRequestContents || len(preview.Accounts) != 1 || preview.Ready != 1 {
		t.Fatalf("preview=%+v", preview)
	}
	imported, err := target.Import(ctx, path, testPassphrase)
	if err != nil {
		t.Fatal(err)
	}
	if !imported.HistoryImported || imported.ContentsImported || imported.ContentsSkippedReason != "not_selected" {
		t.Fatalf("import flags=%+v", imported)
	}
	if count := countRows(t, target, requestContentsTable); count != 0 {
		t.Fatalf("contents imported: %d", count)
	}
}
