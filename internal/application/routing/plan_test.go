package routing

import (
	"context"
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

func TestIndependentModeKeepsEverySamePoolCandidate(t *testing.T) {
	_, db := fixture(t)
	ctx := context.Background()
	// 同一个服务商的两个订阅账号都有目录记录时，装饰 ID 也必须解析出两个候选：
	// 用装饰 ID 判同池资格会让平衡轮换退化成永远用第一个账号。
	if _, err := db.Exec(`UPDATE accounts SET provider_id='builtin_openai',auth_method='subscription_login',auth_state='authenticated',auth_email=id||'@example.invalid',auth_account_id=id WHERE id IN ('acct_old','acct_other');
		INSERT INTO account_models(account_id,model,name,fetched_at,account_version) SELECT id,'gpt-test','GPT','2026-01-01T00:00:00Z',version FROM account_catalog_versions WHERE id IN ('acct_old','acct_other')`); err != nil {
		t.Fatal(err)
	}
	providers, err := provider.NewService(db).List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	label := ""
	for _, item := range providers {
		if item.ID == "builtin_openai" {
			label = providerLabel(item.Name, item.ID)
		}
	}
	if label == "" {
		t.Fatal("openai provider missing")
	}
	s := New(db, provider.NewService(db), account.NewService(db, unreadStore{}))
	if _, err := s.SetMode(ctx, string(ModeIndependent)); err != nil {
		t.Fatal(err)
	}
	plan, err := s.ResolvePlan(ctx, "gpt-test("+label+")")
	if err != nil || !plan.Decision.Routable || plan.Decision.Model != "gpt-test" || len(plan.Candidates) != 2 {
		t.Fatalf("decorated plan: %+v %v", plan, err)
	}
	if plan.Candidates[0].AccountID == plan.Candidates[1].AccountID {
		t.Fatalf("duplicate candidate: %+v", plan.Candidates)
	}
	// 聚合模式下同一个模型同样应保留这两个候选。
	if _, err := s.SetMode(ctx, string(ModeAggregate)); err != nil {
		t.Fatal(err)
	}
	plan, err = s.ResolvePlan(ctx, "gpt-test")
	if err != nil || len(plan.Candidates) != 2 {
		t.Fatalf("aggregate plan: %+v %v", plan, err)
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
