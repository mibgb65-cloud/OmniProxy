package routing

import (
	"context"
	"fmt"
	"omniproxy/internal/application/account"
	"omniproxy/internal/application/provider"
	"omniproxy/internal/provider/mimo"
	"testing"
)

func TestCandidatePlanPreservesFixedAndConfigurationBoundaries(t *testing.T) {
	s, db := fixture(t)
	ctx := context.Background()
	plan, err := s.ResolvePlan(ctx, "deepseek-flash")
	if err != nil || plan.Fixed || len(plan.Candidates) != 2 || plan.Candidates[0].AccountID != "acct_old" || plan.Candidates[1].AccountID != "acct_new" {
		t.Fatalf("wrong plan: %+v %v", plan, err)
	}
	i := input("fixed")
	i.AccountID = "acct_new"
	if _, err = s.Create(ctx, i); err != nil {
		t.Fatal(err)
	}
	plan, err = s.ResolvePlan(ctx, "fixed")
	if err != nil || !plan.Fixed || len(plan.Candidates) != 1 || plan.Candidates[0].AccountID != "acct_new" {
		t.Fatal("fixed account widened", plan, err)
	}
	if _, err = db.Exec(`UPDATE accounts SET enabled=0 WHERE id='acct_new'`); err != nil {
		t.Fatal(err)
	}
	plan, err = s.ResolvePlan(ctx, "deepseek-flash")
	if err != nil || len(plan.Candidates) != 1 {
		t.Fatal("disabled account included", plan, err)
	}
}

// 独立模式给所有服务商的模型都加上服务商名。装饰 ID 必须还原成裸型号后再判同池资格，
// 否则除首选外的账号全部落选：平衡轮换与同池故障切换会一起失效。
func TestIndependentModeKeepsEverySamePoolCandidate(t *testing.T) {
	for _, testCase := range []struct {
		name     string
		provider string
		accounts string
		patch    string
		model    string
		decorate string
	}{
		{name: "openai subscription", provider: "builtin_openai", accounts: "'acct_old','acct_other'",
			patch: `auth_method='subscription_login',auth_state='authenticated',auth_email=id||'@example.invalid',auth_account_id=id`,
			model: "gpt-test", decorate: "gpt-test"},
		{name: "google subscription", provider: "builtin_google", accounts: "'acct_old','acct_other'",
			patch: `auth_method='subscription_login',auth_state='authenticated',auth_email=id||'@example.invalid',auth_account_id=id`,
			model: "gemini-test", decorate: "gemini-test"},
		{name: "river api key", provider: "builtin_river", accounts: "'acct_old','acct_other'",
			patch: `auth_method='api_key'`,
			model: "deepseek-ai/DeepSeek-V4.1-Flash-1017", decorate: "DeepSeek-V4.1-Flash-1017"},
		{name: "howtofix api key", provider: "builtin_howtofix", accounts: "'acct_old','acct_other'",
			patch: `auth_method='api_key'`,
			model: "grok-4.5", decorate: "grok-4.5"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			_, db := fixture(t)
			ctx := context.Background()
			statement := fmt.Sprintf(`UPDATE accounts SET provider_id='%s',%s WHERE id IN (%s);
				INSERT INTO account_models(account_id,model,name,fetched_at,account_version)
				SELECT id,'%s','Model','2026-01-01T00:00:00Z',version FROM account_catalog_versions WHERE id IN (%s)`,
				testCase.provider, testCase.patch, testCase.accounts, testCase.model, testCase.accounts)
			if _, err := db.Exec(statement); err != nil {
				t.Fatal(err)
			}
			providers, err := provider.NewService(db).List(ctx)
			if err != nil {
				t.Fatal(err)
			}
			label := ""
			for _, item := range providers {
				if item.ID == testCase.provider {
					label = providerLabel(item.Name, item.ID)
				}
			}
			if label == "" {
				t.Fatalf("%s missing", testCase.provider)
			}
			s := New(db, provider.NewService(db), account.NewService(db, unreadStore{}))
			if _, err := s.SetMode(ctx, string(ModeIndependent)); err != nil {
				t.Fatal(err)
			}

			plan, err := s.ResolvePlan(ctx, testCase.decorate+"("+label+")")
			if err != nil || !plan.Decision.Routable || len(plan.Candidates) != 2 {
				t.Fatalf("decorated plan: %+v %v", plan, err)
			}
			if plan.Candidates[0].AccountID == plan.Candidates[1].AccountID {
				t.Fatalf("duplicate candidate: %+v", plan.Candidates)
			}
			// 聚合模式下同一个模型同样应保留这两个候选。
			if _, err := s.SetMode(ctx, string(ModeAggregate)); err != nil {
				t.Fatal(err)
			}
			plan, err = s.ResolvePlan(ctx, testCase.decorate)
			if err != nil || len(plan.Candidates) != 2 {
				t.Fatalf("aggregate plan: %+v %v", plan, err)
			}
		})
	}
}

func TestAccountPoolSeparatesBillingRegionAndAuthentication(t *testing.T) {
	a := account.Item{ID: "a", ProviderID: "p", AuthMethod: "api_key", MiMo: &mimo.Options{BillingMode: "token_plan", Region: "sgp"}}
	b := a
	b.ID = "b"
	if !SameAccountPool(a, b) {
		t.Fatal("same channel excluded")
	}
	for _, change := range []func(*account.Item){
		func(b *account.Item) { b.ProviderID = "another" },
		func(b *account.Item) { b.AuthMethod = "subscription_login" },
		func(b *account.Item) { b.MiMo = &mimo.Options{BillingMode: "payg"} },
		func(b *account.Item) { b.MiMo = &mimo.Options{BillingMode: "token_plan", Region: "cn"} },
	} {
		b := a
		b.ID = "b"
		change(&b)
		if SameAccountPool(a, b) {
			t.Fatal("crossed account pool", b)
		}
	}
}
