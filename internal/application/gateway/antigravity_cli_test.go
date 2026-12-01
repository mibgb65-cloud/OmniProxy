package gateway

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"omniproxy/internal/core/agentendpoint"
	"omniproxy/internal/core/proxy"
)

func TestAntigravityCLIUsesSubscriptionPoolAndAccountsUsage(t *testing.T) {
	service, observer, auth, _, db := googleQuotaFixtureWithAuth(t, func(_ context.Context, key string) (string, bool) {
		switch key {
		case "fixture-cli":
			return agentendpoint.AntigravityCLI, true
		case "fixture-desktop":
			return "antigravity", true
		default:
			return "", false
		}
	})
	// API Key 与订阅有同名模型，且额外公布独有型号，CLI 不得发现或选择它。
	_, err := db.Exec(`INSERT INTO accounts(id,provider_id,name,credential_ref,enabled,created_at,updated_at) VALUES
		('acct_api','builtin_google','API Key','ref-api',1,'2026-01-01T00:00:00Z','2026-01-01T00:00:00Z');
		INSERT INTO account_models(account_id,model,name,fetched_at,account_version) VALUES
		('acct_api','gemini-test','same-model','now','ref-api:'),
		('acct_api','gemini-api-only','api-only','now','ref-api:');`)
	if err != nil {
		t.Fatal(err)
	}
	address := service.Info().Runtime.Address
	call := func(method, path, key, body string, status int) string {
		t.Helper()
		req, err := http.NewRequest(method, address+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		if key != "" {
			req.Header.Set("Authorization", "Bearer "+key)
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		data, err := io.ReadAll(res.Body)
		if err != nil || res.StatusCode != status {
			t.Fatalf("%s %s: status=%d, body=%s, read=%v", method, path, res.StatusCode, data, err)
		}
		return string(data)
	}
	call("GET", "/agy/v1/models", "", "", 401)
	call("GET", "/agy/v1/models", "fixture-desktop", "", 403)
	call("POST", "/agy/v1/messages", "fixture-cli", "{}", 404)
	list := call("GET", "/agy/v1/models", "fixture-cli", "", 200)
	if !strings.Contains(list, `"modelId":"gemini-test"`) || strings.Contains(list, "gemini-api-only") || strings.Contains(list, "google-pool") {
		t.Fatal("unexpected CLI catalog", list)
	}
	body := `{"model":"gemini-test","messages":[{"role":"user","content":"test"}],"stream":true,"stream_options":{"include_usage":true},"max_completion_tokens":4096}`
	data := call("POST", "/agy/v1/chat/completions", "fixture-cli", body, 200)
	if !strings.Contains(data, `"content":"ok"`) || !strings.Contains(data, `"completion_tokens":1`) || auth.sequence() != "acct_a,acct_b" {
		t.Fatalf("SSE or failover: %s (%s)", data, auth.sequence())
	}
	request := latestRequest(t, observer)
	if request.Client != agentendpoint.AntigravityCLI || request.AccountID != "acct_b" || request.AttemptCount != 2 {
		t.Fatalf("request attribution: %+v", request)
	}
	usage, err := observer.Usage(context.Background())
	if err != nil || usage.AntigravityCLI == nil || usage.AntigravityCLI.Total.Requests != 1 || usage.AntigravityCLI.Total.TotalTokens != "5" || usage.AllTime.TotalTokens != "5" {
		t.Fatalf("usage: %+v err=%v", usage.AntigravityCLI, err)
	}
	call("POST", "/agy/v1/chat/completions", "fixture-cli", strings.Replace(body, "gemini-test", "gemini-api-only", 1), 400)
	if auth.sequence() != "acct_a,acct_b" {
		t.Fatal("API-Key-only model reached subscription forwarder")
	}
}

func TestAntigravityCLIRoutesEffortVariantUsingActualModelEntitlement(t *testing.T) {
	service, _, _, _, db := googleQuotaFixture(t)
	_, err := db.Exec(`INSERT INTO account_models(account_id,model,name,fetched_at,account_version) VALUES
		('acct_b','gemini-test-high','Gemini (High)','now','ref-b:1002');`)
	if err != nil {
		t.Fatal(err)
	}
	body := `{"model":"gemini-test","messages":[{"role":"user","content":"test"}],"reasoning_effort":"high"}`
	req := proxy.Request{Client: agentendpoint.AntigravityCLI, Protocol: "chat", Model: "gemini-test", Body: []byte(body)}
	routed, err := service.RouteRequest(context.Background(), req)
	if err != nil || routed.Model != "gemini-test-high" || routed.AccountID != "acct_b" || len(routed.Candidates) != 1 {
		t.Fatalf("variant selected the wrong accounts: %+v, err=%v", routed.Candidates, err)
	}
}
