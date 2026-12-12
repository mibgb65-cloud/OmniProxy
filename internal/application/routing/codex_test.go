package routing

import (
	"errors"
	"testing"

	catalog "omniproxy/internal/core/modelcatalog"
)

func TestCodexGatewayModePersistsIndependently(t *testing.T) {
	s, db := fixture(t)
	ctx := t.Context()
	if mode, err := s.GetCodexMode(ctx); err != nil || mode != CodexAll {
		t.Fatalf("unexpected default %q: %v", mode, err)
	}
	if err := s.SetCodexMode(ctx, CodexOfficial); err != nil {
		t.Fatal(err)
	}
	if err := s.SetCodexMode(ctx, "other"); !errors.Is(err, ErrInvalidInput) {
		t.Fatal("invalid mode accepted", err)
	}
	if mode, err := New(db, nil, nil).GetCodexMode(ctx); err != nil || mode != CodexOfficial {
		t.Fatal("mode did not persist", mode, err)
	}
	var rotation string
	if err := db.QueryRow("SELECT account_rotation_mode FROM codex_settings").Scan(&rotation); err != nil || rotation != "queue" {
		t.Fatal("changed account preference", err)
	}
	if _, err := db.Exec("DELETE FROM codex_settings"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CodexCatalog(ctx); err == nil {
		t.Fatal("missing setting widened the catalog")
	}
	if _, err := s.ResolveCodex(ctx, "deepseek-flash"); err == nil {
		t.Fatal("missing setting widened routing")
	}
	if err := s.SetCodexMode(ctx, CodexAll); err == nil {
		t.Fatal("saved a missing row")
	}
}

func TestCodexCatalogAndRoutesShareScope(t *testing.T) {
	for _, global := range []Mode{ModeAggregate, ModeIndependent} {
		t.Run(string(global), func(t *testing.T) {
			s, db := fixture(t)
			ctx := t.Context()
			setMode(t, s, global)
			if _, err := db.Exec(`UPDATE accounts SET provider_id='builtin_openai',auth_method='subscription_login',
				auth_state='authenticated',auth_email=id||'@example.invalid',auth_account_id=id WHERE id IN ('acct_old','acct_other');
				INSERT INTO account_models(account_id,model,name,fetched_at,account_version)
				SELECT id,'gpt-test','GPT Test','now',version FROM account_catalog_versions;
				INSERT INTO accounts(id,provider_id,name,credential_ref,enabled,created_at,updated_at)
				VALUES('paid','builtin_openai','API','unused',1,'2025-01-01T00:00:00Z','2025-01-01T00:00:00Z');
				INSERT INTO account_models(account_id,model,name,fetched_at,account_version)
				SELECT id,'paid-only','Paid','now',version FROM account_catalog_versions WHERE id='paid'`); err != nil {
				t.Fatal(err)
			}
			for _, alias := range []string{"custom", "gpt-test"} {
				if _, err := s.Create(ctx, input(alias)); err != nil {
					t.Fatal(err)
				}
			}
			read := func() map[string]catalog.Entry {
				t.Helper()
				entries, err := s.CodexCatalog(ctx)
				if err != nil {
					t.Fatal(err)
				}
				result := make(map[string]catalog.Entry)
				for _, entry := range entries {
					plan, err := s.ResolveCodex(ctx, entry.ID)
					if err != nil || !plan.Decision.Routable || plan.Decision.ProviderID != entry.ProviderID || plan.Decision.Model != entry.TargetModel {
						t.Fatalf("catalog mismatch %s: %+v %v", entry.ID, plan, err)
					}
					result[entry.ID] = entry
				}
				return result
			}
			all := read()
			if all["gpt-test"].Name != "GPT Test" || all["gpt-test"].ProviderKind != "openai" || all["gpt-test(OpenAI)"].ID != "" ||
				all["gpt-test(DeepSeek)"].Name != "gpt-test(DeepSeek)" || all["paid-only"].Name != "Paid" || !all["custom"].Alias {
				t.Fatalf("wrong all-model catalog: %v", all)
			}
			if err := s.SetCodexMode(ctx, CodexOfficial); err != nil {
				t.Fatal(err)
			}
			if official := read(); len(official) != 1 || official["gpt-test"].Name != "GPT Test" {
				t.Fatalf("wrong official catalog: %v", official)
			}
			for _, model := range []string{"gpt-test", "gpt-test(OpenAI)", "gpt-test(builtin_openai)"} {
				plan, err := s.ResolveCodex(ctx, model)
				if err != nil || plan.Fixed || len(plan.Candidates) != 2 || plan.Decision.Model != "gpt-test" {
					t.Fatalf("lost Codex candidates for %q: %+v %v", model, plan, err)
				}
			}
			for _, model := range []string{"custom", "paid-only", "gpt-test(DeepSeek)", "deepseek-flash"} {
				if plan, err := s.ResolveCodex(ctx, model); err != nil || plan.Decision.Routable {
					t.Fatalf("official scope accepted %q: %+v %v", model, plan, err)
				}
			}
			if plan, err := s.ResolvePlan(ctx, "gpt-test"); err != nil || plan.Decision.ProviderID != "builtin_deepseek" {
				t.Fatal("global alias changed", plan, err)
			}
			exposure := "gpt-test"
			if global == ModeIndependent {
				exposure += "(OpenAI)"
			}
			if err := s.SetModelEnabled(ctx, exposure, false); err != nil {
				t.Fatal(err)
			}
			for _, mode := range []CodexMode{CodexOfficial, CodexAll} {
				if err := s.SetCodexMode(ctx, mode); err != nil {
					t.Fatal(err)
				}
				entries := read()
				if entries["gpt-test"].ID != "" || (entries["gpt-test(DeepSeek)"].ID != "") != (mode == CodexAll && global == ModeIndependent) {
					t.Fatal("incorrect model exposure", mode)
				}
				if plan, err := s.ResolveCodex(ctx, "gpt-test"); err != nil || plan.Decision.ErrorCode != "model_disabled" {
					t.Fatal("disabled model accepted", plan, err)
				}
			}
		})
	}
}
