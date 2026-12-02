package routing

import (
	"context"
	"errors"
	"testing"

	"omniproxy/internal/application/account"
	"omniproxy/internal/application/provider"
)

func setMode(t *testing.T, s *Service, mode Mode) {
	t.Helper()
	if _, err := s.SetMode(context.Background(), string(mode)); err != nil {
		t.Fatal(err)
	}
}

func findRoute(items []DefaultRoute, model string) (DefaultRoute, bool) {
	for _, item := range items {
		if item.Model == model {
			return item, true
		}
	}
	return DefaultRoute{}, false
}

func TestRoutingModeDefaultsAndPersists(t *testing.T) {
	s, db := fixture(t)
	ctx := context.Background()
	if mode, err := s.GetMode(ctx); err != nil || mode != ModeAggregate {
		t.Fatalf("default mode: %q %v", mode, err)
	}
	saved, err := s.SetMode(ctx, string(ModeIndependent))
	if err != nil || saved != ModeIndependent {
		t.Fatalf("save mode: %q %v", saved, err)
	}
	reloaded := New(db, provider.NewService(db), account.NewService(db, unreadStore{}))
	if mode, err := reloaded.GetMode(ctx); err != nil || mode != ModeIndependent {
		t.Fatalf("persisted mode: %q %v", mode, err)
	}
	if _, err := reloaded.SetMode(ctx, "mixed"); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("invalid mode accepted: %v", err)
	}
}

func TestIndependentModePublishesProviderDecoratedModels(t *testing.T) {
	s, _ := preferenceFixture(t)
	ctx := context.Background()
	setMode(t, s, ModeIndependent)

	items, err := s.DefaultRoutes(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"deepseek-flash(DeepSeek)", "deepseek-flash(Backup DeepSeek)"} {
		item, ok := findRoute(items, id)
		if !ok {
			t.Fatalf("missing row %q in %d rows", id, len(items))
		}
		if !item.Locked || !item.Enabled || len(item.Providers) != 1 || !item.Preview.Routable {
			t.Fatalf("row %q not locked to one provider: %+v", id, item)
		}
	}
	if _, ok := findRoute(items, "deepseek-flash"); ok {
		t.Fatal("bare model id still published in independent mode")
	}

	preview, err := s.Resolve(ctx, "deepseek-flash")
	if err != nil || preview.Routable || preview.ErrorCode != "model_provider_required" {
		t.Fatalf("bare model routed in independent mode: %+v %v", preview, err)
	}
	preview, err = s.Resolve(ctx, "deepseek-flash(Backup DeepSeek)")
	if err != nil || !preview.Routable || preview.ProviderID != "backup_ds" || preview.AccountID != "acct_backup" || !preview.Locked {
		t.Fatalf("decorated model not pinned: %+v %v", preview, err)
	}
	preview, err = s.Resolve(ctx, "deepseek-flash(DeepSeek)")
	if err != nil || !preview.Routable || preview.ProviderID != "builtin_deepseek" || preview.AccountID != "acct_old" {
		t.Fatalf("decorated primary model not pinned: %+v %v", preview, err)
	}

	entries, err := s.Catalog(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.ID == "deepseek-flash" {
			t.Fatal("catalog still publishes the bare id")
		}
		if entry.ID == "deepseek-flash(Backup DeepSeek)" && entry.Name != entry.ID {
			t.Fatalf("decorated entry name not disambiguated: %+v", entry)
		}
	}
}

func TestIndependentModeSanitizesAndDisambiguatesProviderNames(t *testing.T) {
	s, db := preferenceFixture(t)
	ctx := context.Background()
	setMode(t, s, ModeIndependent)
	if _, err := db.Exec(`UPDATE providers SET name='Backup (DS) LTD' WHERE id='backup_ds'`); err != nil {
		t.Fatal(err)
	}
	if preview, err := s.Resolve(ctx, "deepseek-flash(Backup DS LTD)"); err != nil || !preview.Routable || preview.ProviderID != "backup_ds" {
		t.Fatalf("sanitized label not resolved: %+v %v", preview, err)
	}
	// 两个服务商显示名相同：后一个退回提供商 ID，且两条都能回到正确服务商。
	if _, err := db.Exec(`UPDATE providers SET name='DeepSeek' WHERE id='backup_ds'`); err != nil {
		t.Fatal(err)
	}
	if preview, err := s.Resolve(ctx, "deepseek-flash(DeepSeek)"); err != nil || !preview.Routable || preview.ProviderID != "backup_ds" {
		t.Fatalf("colliding label not resolved to the smaller provider id: %+v %v", preview, err)
	}
	if preview, err := s.Resolve(ctx, "deepseek-flash(builtin_deepseek)"); err != nil || !preview.Routable || preview.ProviderID != "builtin_deepseek" {
		t.Fatalf("collision fallback not resolved: %+v %v", preview, err)
	}
	if preview, err := s.Resolve(ctx, "deepseek-flash(Nobody)"); err != nil || preview.Routable || preview.ErrorCode != "model_provider_required" {
		t.Fatalf("unknown provider accepted: %+v %v", preview, err)
	}
}

func TestModelExposureHidesAndRejectsClientAccess(t *testing.T) {
	s, db := preferenceFixture(t)
	ctx := context.Background()
	if err := s.SetModelEnabled(ctx, "deepseek-flash", false); err != nil {
		t.Fatal(err)
	}
	preview, err := s.Resolve(ctx, "deepseek-flash")
	if err != nil || preview.Routable || preview.ErrorCode != "model_disabled" {
		t.Fatalf("closed model still routable: %+v %v", preview, err)
	}
	models, err := s.Models(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range models {
		if id == "deepseek-flash" {
			t.Fatal("closed model still advertised")
		}
	}
	entries, err := s.Catalog(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.ID == "deepseek-flash" {
			t.Fatal("closed model still in the catalog")
		}
	}
	items, err := s.DefaultRoutes(ctx)
	if err != nil {
		t.Fatal(err)
	}
	item, ok := findRoute(items, "deepseek-flash")
	if !ok || item.Enabled || !item.Preview.Routable || len(item.Providers) != 2 {
		t.Fatalf("closed row must stay visible with its providers: %+v", item)
	}
	// 关闭只作用于客户端可见模型；显式别名有自己的启停开关。
	if _, err := s.Create(ctx, Input{Alias: "my-fast", ProviderID: "builtin_deepseek", Model: "deepseek-flash", Enabled: true}); err != nil {
		t.Fatal(err)
	}
	if preview, err := s.Resolve(ctx, "my-fast"); err != nil || !preview.Routable {
		t.Fatalf("alias blocked by model switch: %+v %v", preview, err)
	}
	// 重新开启后恢复发布。
	if err := s.SetModelEnabled(ctx, "deepseek-flash", true); err != nil {
		t.Fatal(err)
	}
	if preview, err := s.Resolve(ctx, "deepseek-flash"); err != nil || !preview.Routable {
		t.Fatalf("model not restored: %+v %v", preview, err)
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM model_exposure`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("enabling must drop the row: %d %v", count, err)
	}
	if err := s.SetModelEnabled(ctx, "no-such-model", false); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("unknown model accepted: %v", err)
	}
}

// Antigravity 桌面端与 CLI 共用 Google 通道：独立模式下目录仍是原始模型 ID，
// 请求也在这个作用域内解析；全局目录照常按服务商装饰。
func TestAntigravityScopeStaysUndecoratedInIndependentMode(t *testing.T) {
	s, db := fixture(t)
	ctx := context.Background()
	if _, err := db.Exec(`INSERT INTO accounts(id,provider_id,name,credential_ref,enabled,created_at,updated_at,auth_method,auth_state) VALUES
		('acct_google','builtin_google','Google','unused',1,'2026-01-01T00:00:00Z','2026-01-01T00:00:00Z','subscription_login','authenticated');
		INSERT INTO account_models(account_id,model,name,fetched_at,account_version,metadata_json) VALUES
		('acct_google','gemini-test-high','Gemini Test (High)','now','unused:','{}'),
		('acct_google','gemini-test-low','Gemini Test (Low)','now','unused:','{}'),
		('acct_google','gemini-test-medium','Gemini Test (Medium)','now','unused:','{}');
		INSERT INTO providers(id,kind,source,name,base_url,enabled,created_at,updated_at) VALUES('wb','workbuddy_ai','custom','WorkBuddy CN','',1,'2026-01-01T00:00:00Z','now');
		INSERT INTO accounts(id,provider_id,name,credential_ref,enabled,created_at,updated_at,auth_method,auth_state) VALUES('acct_wb','wb','WorkBuddy','unused',1,'2026-01-02T00:00:00Z','now','workbuddy_login','authenticated');
		INSERT INTO account_models(account_id,model,name,fetched_at,account_version,metadata_json) VALUES
		('acct_wb','gemini-test-high','Gemini Test (High)','now','unused:','{}');`); err != nil {
		t.Fatal(err)
	}
	setMode(t, s, ModeIndependent)

	// 全局目录把两个服务商的同名模型分开，并带上服务商名。
	items, err := s.DefaultRoutes(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"gemini-test-high(Google)", "gemini-test-high(WorkBuddy CN)"} {
		if _, ok := findRoute(items, id); !ok {
			t.Fatalf("global catalog missing decorated row %q", id)
		}
	}

	// Antigravity 目录与解析只保留 Google 通道，且使用原始模型 ID。
	entries, err := s.AntigravityCatalog(ctx)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, entry := range entries {
		seen[entry.ID] = true
		if entry.LogicalID != "" {
			t.Fatalf("antigravity entry %q must not be decorated", entry.ID)
		}
	}
	for _, id := range []string{"gemini-test-high", "gemini-test-low", "gemini-test-medium"} {
		if !seen[id] {
			t.Fatalf("antigravity catalog missing %q: %v", id, seen)
		}
	}
	plan, err := s.ResolveAntigravity(ctx, "gemini-test-high")
	if err != nil || !plan.Decision.Routable || plan.Decision.ProviderID != "builtin_google" || plan.Decision.Model != "gemini-test-high" {
		t.Fatalf("antigravity resolve: %+v %v", plan.Decision, err)
	}
	if preview, err := s.Resolve(ctx, "gemini-test-high"); err != nil || preview.Routable || preview.ErrorCode != "model_provider_required" {
		t.Fatalf("global scope accepted a bare model: %+v %v", preview, err)
	}
	// 升级前客户端可能保存了装饰 ID：Antigravity 通道仍按原始模型解析它。
	if plan, err := s.ResolveAntigravity(ctx, "gemini-test-high(Google)"); err != nil || !plan.Decision.Routable || plan.Decision.Model != "gemini-test-high" {
		t.Fatalf("legacy decorated model rejected in antigravity scope: %+v %v", plan.Decision, err)
	}

	// 关闭 Google 那一行时，Antigravity 通道不再发布也不再解析该原始 ID。
	if err := s.SetModelEnabled(ctx, "gemini-test-high(Google)", false); err != nil {
		t.Fatal(err)
	}
	entries, err = s.AntigravityCatalog(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.ID == "gemini-test-high" {
			t.Fatal("closed Google row still published to Antigravity")
		}
	}
	if preview, err := s.ResolveAntigravity(ctx, "gemini-test-high"); err != nil || preview.Decision.Routable || preview.Decision.ErrorCode != "model_disabled" {
		t.Fatalf("closed model still routable in antigravity scope: %+v %v", preview.Decision, err)
	}
}

func TestIndependentExposureIsPerProviderRow(t *testing.T) {
	s, _ := preferenceFixture(t)
	ctx := context.Background()
	setMode(t, s, ModeIndependent)
	if err := s.SetModelEnabled(ctx, "deepseek-flash(Backup DeepSeek)", false); err != nil {
		t.Fatal(err)
	}
	if preview, err := s.Resolve(ctx, "deepseek-flash(Backup DeepSeek)"); err != nil || preview.Routable || preview.ErrorCode != "model_disabled" {
		t.Fatalf("closed provider row still routable: %+v %v", preview, err)
	}
	if preview, err := s.Resolve(ctx, "deepseek-flash(DeepSeek)"); err != nil || !preview.Routable {
		t.Fatalf("other provider row was closed too: %+v %v", preview, err)
	}
	// 开关按客户端可见 ID 保存，切回聚合模式时裸模型名独立判断。
	setMode(t, s, ModeAggregate)
	if preview, err := s.Resolve(ctx, "deepseek-flash"); err != nil || !preview.Routable {
		t.Fatalf("aggregate id affected by independent-mode switch: %+v %v", preview, err)
	}
}
