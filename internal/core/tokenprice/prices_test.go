package tokenprice

import (
	"math"
	"strings"
	"testing"
)

func TestPriceLookupAndCacheAwareCost(t *testing.T) {
	price, ok := Lookup("gpt-6.1-sol[1m]")
	cached := int64(160000)
	low, high := price.Cost(200000, 20000, &cached)
	if !ok || math.Abs(low-0.296) > 1e-9 || high != low {
		t.Fatal("cache reads were charged twice or reference model mismatched", low, high)
	}
	low, high = price.Cost(200000, 20000, nil)
	if math.Abs(low-0.22) > 1e-9 || math.Abs(high-0.6) > 1e-9 {
		t.Fatal("unknown historical cache counts became zero", low, high)
	}
	for _, unknown := range []string{"gpt-6.1-sol-new-unverified", "unknown", "glm-4-flash", "moonshot-v1-8k"} {
		if _, ok := Lookup(unknown); ok {
			t.Fatal("unknown model silently acquired a publisher price", unknown)
		}
	}
}

// 长上下文按发布商官方阈值整笔换档；阈值本身仍属于短上下文档。
func TestLongContextThreshold(t *testing.T) {
	price, ok := Lookup("gpt-6.1-sol")
	if !ok {
		t.Fatal("gpt-6.1-sol missing")
	}
	if low, high := price.Cost(272000, 1000, nil); math.Abs(low-0.0372) > 1e-9 || math.Abs(high-0.554) > 1e-9 {
		t.Fatalf("272K input must stay on the short-context tier: %v %v", low, high)
	}
	if low, high := price.Cost(272001, 1000, nil); math.Abs(low-0.0694002) > 1e-9 || math.Abs(high-1.103004) > 1e-9 {
		t.Fatalf("272K+ input must use the long-context tier: %v %v", low, high)
	}
	cached := int64(200000)
	if low, high := price.Cost(300000, 1000, &cached); math.Abs(low-0.455) > 1e-9 || high != low {
		t.Fatalf("long-context cached read priced incorrectly: %v %v", low, high)
	}
}

// 官方未公布缓存读取价时按输入价计，不虚构折扣。
func TestUnpublishedCachePriceKeepsInputRate(t *testing.T) {
	price, ok := Lookup("gpt-5.5-pro")
	if !ok {
		t.Fatal("gpt-5.5-pro missing")
	}
	cached := int64(200000)
	if low, high := price.Cost(200000, 0, &cached); math.Abs(low-6) > 1e-9 || high != low {
		t.Fatalf("unpublished cache price must not invent a discount: %v %v", low, high)
	}
}

// 归一规则只在基础型号有官方价时才生效，不能把名字像的未知型号算成有价。
func TestLookupNormalization(t *testing.T) {
	priced := []string{
		"gpt-6.1-sol[1m]",
		" GPT-6.1-Sol ",
		"gpt-5.4-2026-03-05",
		"gpt-5-2025-08-07",
		"gpt-4o-2024-11-20",
		"o3-2025-04-16",
		"gpt-6.1-sol(River)",
		"gpt-6.1-sol (WorkBuddy AI)",
		"gpt-6.2-sol[1m](HowToFix)",
		// 订阅／中转通道的档位变体与仓库前缀 ID。
		"claude-opus-5-5-high",
		"claude-sonnet-5-5-medium",
		"claude-opus-4-6-thinking",
		"gemini-4-carbon-high",
		"gemini-4-hydrogen-tiered-xhigh",
		"gemini-3.8-flash-tiered",
		"deepseek-ai/DeepSeek-V4.1-Flash-1017",
		"DeepSeek-V4.1-Flash-1017(River)",
		"deepseek-v4.1-flash-1017(HowToFix)",
		"moonshotai/Kimi-K3",
		"zai-org/GLM-5.3-Flash",
		"Qwen/Qwen3.8-27B-FP8",
		"grok-4.7-liberated-sg",
		"minimax-m3.1-flash-preview",
		"mimo-2.6-flash",
		"step-5-preview",
	}
	for _, model := range priced {
		if _, ok := Lookup(model); !ok {
			t.Errorf("model should resolve to its publisher price: %q", model)
		}
	}
	for _, model := range []string{
		"",
		"   ",
		"unknown-model",
		"unknown-model-high",
		"gpt-6.1-sol-new(River)",
		"gpt-9",
		"deepseek-ai/not-a-model",
		"model-text",
		// 发布商没有官方按量价的型号必须保持未知，不能拿同族价格顶替。
		"gemini-4-hydrogen-sonar",
		"gemini-helium-high",
		"gemini-helium-tiered-xhigh",
		"gemini-2.5-flash-thinking",
		"gemini-pro-agent",
		"nvidia/NVIDIA-Nemotron-3.5-Super-VL-120B-A12B-NVFP4",
		"gpt-live-1",
		"glm-5.0-turbo",
		"kimi-k2-thinking",
		"kimi-k2.8-preview",
		"hy3",
	} {
		if _, ok := Lookup(model); ok {
			t.Errorf("unknown model must stay unpriced: %q", model)
		}
	}
}

// 已核对数值的官方价回归；调价时同步修改本测试与 catalog.go 的来源注释。
func TestOfficialPriceSpotChecks(t *testing.T) {
	cases := map[string]Price{
		"gpt-6.2-sol":       {Input: 2, CachedInput: 0.1, Output: 10},
		"gpt-5.3-codex":     {Input: 1.75, CachedInput: 0.175, Output: 14},
		"claude-opus-5-5":   {Input: 4, CachedInput: 0.20, Output: 20},
		"claude-sonnet-4-6": {Input: 3, CachedInput: 0.30, Output: 15},
		"gemini-4-carbon":   {Input: 4, CachedInput: 0.20, Output: 20},
		"gemini-4-hydrogen": {Input: 1.5, CachedInput: 0.075, Output: 7.5},
		"deepseek-flash":    {Input: 0.30, CachedInput: 0.006, Output: 1.20},
		"deepseek-v4-pro":   {Input: 1.32, CachedInput: 0.044, Output: 3.96},
		"kimi-k3":           {Input: 3, CachedInput: 0.30, Output: 15},
		"kimi-k3.1-pro":     {Input: 2, CachedInput: 0.20, Output: 10},
		"minimax-m3":        {Input: 0.30, CachedInput: 0.06, Output: 1.20},
		"mimo-v2.6-pro":     {Input: 0.435, CachedInput: 0.0036, Output: 0.87},
		"glm-5.3":           {Input: 1.4, CachedInput: 0.26, Output: 4.4},
		"glm-5.3-flash":     {Input: 0.15, CachedInput: 0.03, Output: 0.50},
		"grok-4.7":          {Input: 2, CachedInput: 0.5, Output: 6},
		"step-5-preview":    {Input: 1, CachedInput: 0.10, Output: 2.7},
		"qwen3.8-27b":       {Input: 0.5, CachedInput: 0.10, Output: 3.0},
	}
	for model, want := range cases {
		got, ok := Lookup(model)
		if !ok {
			t.Errorf("%s: missing publisher price", model)
			continue
		}
		if got.Input != want.Input || got.CachedInput != want.CachedInput || got.Output != want.Output {
			t.Errorf("%s: got %+v, want %+v", model, got, want)
		}
	}
}

// 每条官方价都必须有发布商、来源、核对日期，且数值合法。
func TestPriceEntriesAreTraceable(t *testing.T) {
	if len(prices) < 30 {
		t.Fatalf("price catalog unexpectedly small: %d", len(prices))
	}
	for model, item := range prices {
		if model != strings.ToLower(model) {
			t.Errorf("%s: catalog key must be lower-case", model)
		}
		if item.publisher == "" || item.source == "" || item.verifiedOn != verifiedOn {
			t.Errorf("%s: missing publisher/source/verified date: %+v", model, item)
		}
		checkRates(t, model, item.Input, item.CachedInput, item.Output)
		if long := item.LongContext; long != nil {
			if long.FromInput <= 0 {
				t.Errorf("%s: long-context threshold must be positive", model)
			}
			checkRates(t, model+" (long context)", long.Input, long.CachedInput, long.Output)
			if long.Input < item.Input || long.Output < item.Output {
				t.Errorf("%s: long-context rates must not be cheaper than short-context rates", model)
			}
		}
	}
	for alias, target := range aliases {
		if alias != strings.ToLower(alias) {
			t.Errorf("alias %s must be lower-case", alias)
		}
		if _, ok := prices[target]; !ok {
			t.Errorf("alias %s points to unpriced model %s", alias, target)
		}
	}
}

func checkRates(t *testing.T, model string, input, cached, output float64) {
	t.Helper()
	if input <= 0 || output <= 0 {
		t.Errorf("%s: input/output rates must be positive: %v %v", model, input, output)
	}
	if cached <= 0 || cached > input {
		t.Errorf("%s: cached input rate must be positive and not exceed input: %v %v", model, cached, input)
	}
	if math.IsNaN(input) || math.IsNaN(cached) || math.IsNaN(output) || math.IsInf(input, 0) || math.IsInf(output, 0) {
		t.Errorf("%s: non-finite rate", model)
	}
}
