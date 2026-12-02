package gateway

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"omniproxy/internal/application/account"
	"omniproxy/internal/application/provider"
	routes "omniproxy/internal/application/routing"
	"omniproxy/internal/core/agentendpoint"
	"omniproxy/internal/core/proxy"
	"omniproxy/internal/infrastructure/database"
)

// antigravityFixture 建一个 Google 订阅账号与一个同名的第三方服务商：
// 全局目录因此在独立模式下被装饰，Antigravity 通道仍应只看到原始 ID。
func antigravityFixture(t *testing.T) (*Service, *routes.Service) {
	t.Helper()
	ctx := context.Background()
	db, err := database.Open(database.Config{Path: filepath.Join(t.TempDir(), "antigravity.db")})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err = database.Migrate(ctx, db, os.DirFS("../../../migrations")); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`INSERT INTO accounts(id,provider_id,name,credential_ref,enabled,created_at,updated_at,auth_method,auth_state) VALUES
		('acct_google','builtin_google','Google','unused',1,'2026-01-01T00:00:00Z','2026-01-01T00:00:00Z','subscription_login','authenticated');
		INSERT INTO account_models(account_id,model,name,fetched_at,account_version,metadata_json) VALUES
		('acct_google','gemini-test-high','Gemini Test (High)','now','unused:','{}'),
		('acct_google','gemini-test-low','Gemini Test (Low)','now','unused:','{}'),
		('acct_google','gemini-test-medium','Gemini Test (Medium)','now','unused:','{}'),
		('acct_google','claude-opus-5-5-high','Claude Opus 5.5 (High)','now','unused:','{}'),
		('acct_google','claude-opus-5-5-low','Claude Opus 5.5 (Low)','now','unused:','{}'),
		('acct_google','claude-opus-5-5-medium','Claude Opus 5.5 (Medium)','now','unused:','{}');
		INSERT INTO providers(id,kind,source,name,base_url,enabled,created_at,updated_at) VALUES('wb','workbuddy_ai','custom','WorkBuddy CN','',1,'2026-01-01T00:00:00Z','now');
		INSERT INTO accounts(id,provider_id,name,credential_ref,enabled,created_at,updated_at,auth_method,auth_state) VALUES
		('acct_wb','wb','WorkBuddy','unused',1,'2026-01-02T00:00:00Z','now','workbuddy_login','authenticated');
		INSERT INTO account_models(account_id,model,name,fetched_at,account_version,metadata_json) VALUES
		('acct_wb','gemini-test-high','Gemini Test (High)','now','unused:','{}');`); err != nil {
		t.Fatal(err)
	}
	router := routes.New(db, provider.NewService(db), account.NewService(db, &testStore{}))
	if _, err := router.SetMode(ctx, string(routes.ModeIndependent)); err != nil {
		t.Fatal(err)
	}
	return &Service{router: router}, router
}

// 独立模式下 Antigravity 桌面端仍拿到原始模型 ID：装饰 ID 会让客户端认不出模型与档位。
func TestAntigravityDesktopCatalogIgnoresDecoration(t *testing.T) {
	service, _ := antigravityFixture(t)
	entries, err := service.AntigravityCatalog(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) == 0 {
		t.Fatal("antigravity catalog is empty")
	}
	for _, entry := range entries {
		if entry.LogicalID != "" || entry.ID != entry.TargetModel {
			t.Fatalf("decorated entry leaked to antigravity client: %+v", entry)
		}
		if entry.ProviderKind != "google" {
			t.Fatalf("non-google entry leaked to antigravity client: %+v", entry)
		}
	}
	if models, err := service.AvailableModels(context.Background()); err != nil || len(models) == 0 {
		t.Fatalf("global catalog broken: %v", err)
	}
}

// 客户端同时发送 “-high 型号 + reasoning_effort: low” 时，型号表达的档位获胜并入库，
// 与上游实际使用的档位一致；空档位的家族名仍按客户端档位选变体。
func TestAntigravityDesktopUsesModelLevelAndClientLevel(t *testing.T) {
	service, _ := antigravityFixture(t)
	ctx := context.Background()
	for _, test := range []struct{ model, clientLevel, wantModel, wantEffort string }{
		{"gemini-test-high", "low", "gemini-test-high", "high"},
		{"claude-opus-5-5-high", "low", "claude-opus-5-5-high", "high"},
		{"claude-opus-5-5", "low", "claude-opus-5-5-low", "low"},
		{"claude-opus-5-5", "medium", "claude-opus-5-5-medium", "medium"},
	} {
		routed, err := service.RouteRequest(ctx, proxy.Request{
			Client:   agentendpoint.AntigravityDesktop,
			Protocol: "chat",
			Model:    test.model,
			Body:     familyBody(test.model, test.clientLevel),
		})
		if err != nil {
			t.Fatalf("%s/%s rejected: %v", test.model, test.clientLevel, err)
		}
		if routed.Model != test.wantModel || routed.Effort != test.wantEffort || routed.ProviderID != "builtin_google" {
			t.Fatalf("%s/%s routed to %q effort %q provider %q", test.model, test.clientLevel, routed.Model, routed.Effort, routed.ProviderID)
		}
		var parsed map[string]any
		if json.Unmarshal(routed.Body, &parsed) != nil {
			t.Fatal("body unreadable")
		}
		if _, kept := parsed["reasoning_effort"]; kept {
			t.Fatalf("%s kept a conflicting reasoning_effort", test.model)
		}
	}
}
