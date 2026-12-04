package activity

import (
	"context"
	"math"
	"testing"

	"omniproxy/internal/core/proxy"
)

func providerModelItem(t *testing.T, info UsageInfo, providerID, model string) ProviderModel {
	t.Helper()
	for _, item := range info.ProviderModels {
		if item.ProviderID == providerID && item.Model == model {
			return item
		}
	}
	t.Fatalf("provider model %s/%s not found: %+v", providerID, model, info.ProviderModels)
	return ProviderModel{}
}

func costClose(got, want float64) bool { return math.Abs(got-want) < 1e-9 }

// 留存明细的缓存折扣与长上下文分档反映在有效费率里；累计 Token 用同一费率外推。
func TestProviderModelCostExtrapolatesRetainedRate(t *testing.T) {
	s := fixture(t)
	cached := int64(160_000)
	e := event(1, "a@example.invalid", "a")
	e.Model = "gpt-6.2-sol"
	e.Usage = proxy.UsageSnapshot{Input: 200_000, Output: 20_000, CachedInput: &cached, InputKnown: true, OutputKnown: true, Complete: true}
	record(t, s, e)
	// 模拟超出明细保留期的历史累计：Token 比留存明细大，但缓存/档位比例按留存明细外推。
	if _, err := s.db.Exec(`UPDATE usage_provider_models SET input_tokens=1000000,output_tokens=100000 WHERE provider_id='builtin_openai' AND model='gpt-6.2-sol'`); err != nil {
		t.Fatal(err)
	}
	info, err := s.Usage(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	item := providerModelItem(t, info, "builtin_openai", "gpt-6.2-sol")
	// 留存费率：输入 (200000-160000)*2 + 160000*0.1 = 0.096 USD／200K Tokens → 0.48/M；
	// 输出 10/M。累计 1M/100K → 0.48 + 1 = 1.48。
	if !item.CostKnown || !costClose(item.CostMin, 1.48) || !costClose(item.CostMax, 1.48) {
		t.Fatal("retained rate extrapolation lost", item)
	}
	if item.Summary.InputTokens != "1000000" || item.Summary.OutputTokens != "100000" {
		t.Fatal("cost estimation changed cumulative tokens", item.Summary)
	}
}

// 没有留存样本的模型按同提供商已知缓存命中比例与官方标准价折算。
func TestProviderModelCostFallsBackToProviderCacheRatio(t *testing.T) {
	s := fixture(t)
	cached := int64(800)
	sample := event(1, "a@example.invalid", "a")
	sample.Model = "gpt-6.2-sol"
	sample.Usage = proxy.UsageSnapshot{Input: 1_000, Output: 100, CachedInput: &cached, InputKnown: true, OutputKnown: true, Complete: true}
	record(t, s, sample)
	if _, err := s.db.Exec(`INSERT INTO usage_provider_models(provider_id,provider_name,model,requests,completed_usage,input_tokens,output_tokens) VALUES('builtin_openai','OpenAI','gpt-6.1-sol',10,10,1000000,100000)`); err != nil {
		t.Fatal(err)
	}
	info, err := s.Usage(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	item := providerModelItem(t, info, "builtin_openai", "gpt-6.1-sol")
	// 提供商缓存命中比例 0.8；gpt-6.1-sol 输入价 2／缓存价 0.1 → 0.48/M，输出 10/M。
	if !item.CostKnown || !costClose(item.CostMin, 1.48) || !costClose(item.CostMax, 1.48) {
		t.Fatal("provider cache ratio fallback failed", item)
	}
}

// 没有留存样本时，同提供商同阈值的留存长上下文占比也要参与折算，不能只按短上下文。
func TestProviderModelCostFallbackUsesProviderTierShare(t *testing.T) {
	s := fixture(t)
	cached := int64(200_000)
	sample := event(1, "a@example.invalid", "a")
	sample.Model = "gpt-6.2-sol"
	sample.Usage = proxy.UsageSnapshot{Input: 300_000, Output: 10_000, CachedInput: &cached, InputKnown: true, OutputKnown: true, Complete: true}
	record(t, s, sample)
	if _, err := s.db.Exec(`INSERT INTO usage_provider_models(provider_id,provider_name,model,requests,completed_usage,input_tokens,output_tokens) VALUES('builtin_openai','OpenAI','gpt-6.1-sol',10,10,1000000,100000)`); err != nil {
		t.Fatal(err)
	}
	info, err := s.Usage(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	item := providerModelItem(t, info, "builtin_openai", "gpt-6.1-sol")
	// 缓存命中比例 200K／300K；长上下文 Token 占比 100%（样本均 >272K）。
	// 长上下文档输入价 4／缓存价 0.2，输出 15/M；累计 1M/100K。
	longInputRate := (1-2.0/3)*4 + (2.0/3)*0.2
	want := longInputRate + 1.5
	if !item.CostKnown || !costClose(item.CostMin, want) || !costClose(item.CostMax, want) {
		t.Fatal("long-context share fallback failed", item, want)
	}
}

// 没有官方价、或完全没有 Token 的累计行必须保持未知，不能显示 0 美元。
func TestProviderModelCostUnknownWithoutPriceOrTokens(t *testing.T) {
	s := fixture(t)
	if _, err := s.db.Exec(`INSERT INTO usage_provider_models(provider_id,provider_name,model,requests,completed_usage,input_tokens,output_tokens) VALUES('builtin_openai','OpenAI','unpriced-model',2,2,1000,100),('builtin_openai','OpenAI','gpt-6-luna',5,0,0,0)`); err != nil {
		t.Fatal(err)
	}
	info, err := s.Usage(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if item := providerModelItem(t, info, "builtin_openai", "unpriced-model"); item.CostKnown || item.CostMin != 0 || item.CostMax != 0 {
		t.Fatal("unpriced model invented a cost", item)
	}
	if item := providerModelItem(t, info, "builtin_openai", "gpt-6-luna"); item.CostKnown {
		t.Fatal("usage without tokens invented a zero cost", item)
	}
}

// 推理档位变体归并后，成本必须按变体求和，而不是只取首行。
func TestProviderModelCostMergesFamilyVariants(t *testing.T) {
	s := fixture(t)
	cached := int64(800)
	sample := event(1, "a@example.invalid", "a")
	sample.Model = "gemini-4-carbon-high"
	sample.Target.ProviderID = "builtin_google"
	sample.Target.ProviderKind = "google"
	sample.Target.ProviderName = "Google"
	sample.Usage = proxy.UsageSnapshot{Input: 1_000, Output: 100, CachedInput: &cached, InputKnown: true, OutputKnown: true, Complete: true}
	record(t, s, sample)
	if _, err := s.db.Exec(`UPDATE usage_provider_models SET input_tokens=1000000,output_tokens=100000 WHERE provider_id='builtin_google' AND model='gemini-4-carbon-high';INSERT INTO usage_provider_models(provider_id,provider_name,model,requests,completed_usage,input_tokens,output_tokens) VALUES('builtin_google','Google','gemini-4-carbon-medium',5,5,500000,50000)`); err != nil {
		t.Fatal(err)
	}
	info, err := s.Usage(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var merged *ProviderModel
	for index := range info.ProviderModels {
		item := &info.ProviderModels[index]
		if item.ProviderID == "builtin_google" && item.Model == "gemini-4-carbon" {
			merged = item
			break
		}
	}
	if merged == nil || len(merged.Variants) != 2 {
		t.Fatal("variants were not merged", info.ProviderModels)
	}
	// high：留存费率 0.96/M 输入、20/M 输出 → 1M/100K 为 2.96；
	// medium：同提供商缓存比例 0.8 回退 → 0.48 + 1.00；合计 4.44。
	if !merged.CostKnown || !costClose(merged.CostMin, 4.44) || !costClose(merged.CostMax, 4.44) {
		t.Fatal("merged variants did not sum cost", merged)
	}
}
