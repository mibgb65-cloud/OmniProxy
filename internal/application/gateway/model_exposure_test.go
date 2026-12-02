package gateway

import (
	"context"
	"net/http"
	"os"
	"testing"

	"omniproxy/internal/application/account"
	"omniproxy/internal/application/provider"
	routes "omniproxy/internal/application/routing"
)

// 关闭的模型与独立模式下的裸模型名必须在网关边界返回稳定错误码，不再回退。
func TestGatewayRejectsClosedAndUndecoratedModels(t *testing.T) {
	ctx := context.Background()
	service, db, store := setupService(t, http.HandlerFunc(successfulHandler))
	if _, err := db.Exec(`CREATE TABLE account_models(account_id TEXT,model TEXT,name TEXT,fetched_at TEXT,account_version TEXT,metadata_json TEXT NOT NULL DEFAULT '{}')`); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"003_model_routes.sql", "012_model_provider_preferences.sql", "015_model_provider_order.sql", "026_mimo_settings.sql", "027_stepfun_settings.sql", "057_routing_mode_and_model_exposure.sql"} {
		sql, err := os.ReadFile("../../../migrations/" + name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(string(sql)); err != nil {
			t.Fatal(err)
		}
	}
	router := routes.New(db, provider.NewService(db), account.NewService(db, store))
	if _, err := service.Stop(ctx); err != nil {
		t.Fatal(err)
	}
	service.SetRouter(router)
	if _, err := service.Start(); err != nil {
		t.Fatal(err)
	}
	if err := router.SetModelEnabled(ctx, "deepseek-flash", false); err != nil {
		t.Fatal(err)
	}
	status, body := localGatewayRequest(t, service, "deepseek-flash", false)
	if status != http.StatusForbidden || gatewayResponseError(t, body) != "model_disabled" {
		t.Fatalf("closed model accepted: status=%d code=%s", status, gatewayResponseError(t, body))
	}
	if err := router.SetModelEnabled(ctx, "deepseek-flash", true); err != nil {
		t.Fatal(err)
	}
	if status, body := localGatewayRequest(t, service, "deepseek-flash", false); status != http.StatusOK {
		t.Fatalf("reopened model rejected: %d %s", status, gatewayResponseError(t, body))
	}

	if _, err := router.SetMode(ctx, string(routes.ModeIndependent)); err != nil {
		t.Fatal(err)
	}
	status, body = localGatewayRequest(t, service, "deepseek-flash", false)
	if status != http.StatusBadRequest || gatewayResponseError(t, body) != "model_provider_required" {
		t.Fatalf("bare model accepted in independent mode: status=%d code=%s", status, gatewayResponseError(t, body))
	}
	if status, body := localGatewayRequest(t, service, "deepseek-flash(DeepSeek)", false); status != http.StatusOK {
		t.Fatalf("decorated model rejected: %d %s", status, gatewayResponseError(t, body))
	}
}
