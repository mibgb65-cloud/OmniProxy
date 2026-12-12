package gateway

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"omniproxy/internal/core/proxy"
)

func TestCodexGatewayModeSwitchesCatalogAndActualRequests(t *testing.T) {
	s, db, _, access := subscriptionQuotaFixture(t)
	if _, err := db.Exec(`UPDATE accounts SET provider_id='builtin_deepseek',auth_method='api_key',enabled=1 WHERE id='c';
		UPDATE routing_settings SET mode='independent'`); err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	var received []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct{ Model string }
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Model != "gpt-test" {
			t.Error("expected an official model", err)
		}
		mu.Lock()
		received = append(received, r.Header.Get("ChatGPT-Account-ID"))
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"id":"resp_test"}`)
	}))
	defer server.Close()
	s.SetCodexUpstreamBase(func(_ context.Context) (string, error) { return server.URL, nil })
	s.SetAccountRotationMode(NewCodexSettingsService(db).AccountRotationMode)
	s.SetSubscription(balanceSubscription{access, map[string]int{"a": 80, "b": 20}})
	address := s.Info().Runtime.Address
	checkCatalog := func(path string, official bool) {
		t.Helper()
		res, err := http.Get(address + path)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		raw, err := io.ReadAll(res.Body)
		if err != nil || res.StatusCode != 200 || !json.Valid(raw) || !strings.Contains(string(raw), `"slug":"gpt-test"`) ||
			strings.Contains(string(raw), "(OpenAI)") || strings.Contains(string(raw), "deepseek-flash(DeepSeek)") == official {
			t.Fatalf("incorrect Codex model list at %s: %d %v", path, res.StatusCode, err)
		}
	}
	send := func(name string, status int) {
		t.Helper()
		body := fmt.Sprintf(`{"model":%q,"input":[]}`, name)
		res, err := http.Post(address+"/codex/v1/responses", "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		if res.StatusCode != status {
			t.Fatalf("request for %s: got %d, want %d", name, res.StatusCode, status)
		}
	}
	checkCatalog("/codex/v1/codex-models", false)
	send("gpt-test", 200)
	send("gpt-test(OpenAI)", 200)
	if _, err := db.Exec(`UPDATE codex_settings SET gateway_mode='official'`); err != nil {
		t.Fatal(err)
	}
	checkCatalog("/codex/v1/codex-models?client_version=1.0", true)
	checkCatalog("/v1/codex-models", true)
	send("deepseek-flash(DeepSeek)", 400)
	send("unknown", 400)
	for range 5 {
		send("gpt-test", 200)
	}
	if _, err := db.Exec(`UPDATE codex_settings SET gateway_mode='all'`); err != nil {
		t.Fatal(err)
	}
	send("gpt-test", 200)
	send("gpt-test", 200)
	mu.Lock()
	defer mu.Unlock()
	if got := strings.Join(received, ","); got != "remote-a,remote-a,remote-a,remote-a,remote-b,remote-a,remote-a,remote-a,remote-a" {
		t.Fatalf("expected queue, weighted balance, queue: %s", got)
	}
}

func TestCodexOfficialDoesNotFallbackToPaidOrThirdPartyAccounts(t *testing.T) {
	s, db, _, _ := subscriptionQuotaFixture(t)
	ctx := t.Context()
	if _, err := db.Exec(`UPDATE codex_settings SET gateway_mode='official';
		UPDATE accounts SET auth_method='api_key',auth_state='' WHERE provider_id='builtin_openai';
		UPDATE accounts SET provider_id='builtin_deepseek' WHERE id='b'`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.OpenPassthrough(ctx, proxy.PassthroughRequest{Path: "/v1/responses"}); err == nil {
		t.Fatal("handshake switched to an API key")
	}
	if entries, err := s.CodexCatalog(ctx); err != nil || len(entries) != 0 {
		t.Fatal("official catalog included paid accounts", err)
	}
	for _, name := range []string{"gpt-test", "deepseek-flash"} {
		if _, err := s.RouteRequest(ctx, proxy.Request{Client: "codex", Model: name}); err == nil {
			t.Fatalf("official protocol route accepted %s", name)
		}
		if _, err := s.RouteRequest(ctx, proxy.Request{Client: "opencode", Model: name}); err != nil {
			t.Fatalf("unrelated client lost %s: %v", name, err)
		}
	}
}

func TestCodexOfficialHandshakeBalancesWithinOneLoginPool(t *testing.T) {
	s, db, _, _ := subscriptionQuotaFixture(t)
	if _, err := db.Exec(`UPDATE codex_settings SET gateway_mode='official';
		UPDATE accounts SET auth_method='codex_auth_json' WHERE id IN ('a','b')`); err != nil {
		t.Fatal(err)
	}
	if first, second := fallbackFirst(t, s), fallbackFirst(t, s); first == second {
		t.Fatal("imported logins did not rotate")
	}
	if _, err := db.Exec(`UPDATE accounts SET auth_method='subscription_login' WHERE id='a'`); err != nil {
		t.Fatal(err)
	}
	session, err := s.OpenPassthrough(t.Context(), proxy.PassthroughRequest{Path: "/v1/responses"})
	if err != nil {
		t.Fatal(err)
	}
	if candidates := session.(*passthroughSession).request.Candidates; len(candidates) != 1 {
		t.Fatal("handshake mixed credential types")
	}
}
