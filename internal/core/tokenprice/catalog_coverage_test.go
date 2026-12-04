package tokenprice

import (
	"testing"

	"omniproxy/internal/provider/atria"
	"omniproxy/internal/provider/deepseek"
	"omniproxy/internal/provider/dumate"
	"omniproxy/internal/provider/kimi"
	"omniproxy/internal/provider/mimo"
	"omniproxy/internal/provider/minimax"
	"omniproxy/internal/provider/river"
	"omniproxy/internal/provider/stepfun"
	"omniproxy/internal/provider/workbuddyai"
)

// unpriced 是已确认没有「发布商官方按量美元价」的模型清单与原因。
// 新增目录型号时，要么在 catalog.go 补官方价，要么在这里显式记录为什么没有。
var unpriced = map[string]string{
	// 官方 2026-11-18 下线并移出价格页。
	"MiniMax-M2.7":           "官方已下线并从价格页移除",
	"MiniMax-M2.7-highspeed": "官方已下线并从价格页移除",
	"MiniMax-M2.5":           "官方已下线并从价格页移除",
	"MiniMax-M2.5-highspeed": "官方已下线并从价格页移除",
	// 发布商没有官方按量美元价。
	"Atria-Dawn-Preview": "发布商未公布按 token 的官方价",
	"nvidia/NVIDIA-Nemotron-3.5-Super-VL-120B-A12B-NVFP4": "发布商未公布按 token 的官方价（开源权重）",
	"hy3": "发布商只公布人民币或订阅权益，没有官方美元按量价",
	// 中转站／个人版内部路由别名，不指向可确认的发布商模型。
	"default-model":         "中转站内部路由别名，不暴露底层发布商模型",
	"fast-model":            "中转站内部路由别名，不暴露底层发布商模型",
	"balanced-model":        "中转站内部路由别名，不暴露底层发布商模型",
	"primary-model":         "中转站内部路由别名，不暴露底层发布商模型",
	"deep-model":            "中转站内部路由别名，不暴露底层发布商模型",
	"model-text":            "个人版登录态别名，上游不暴露底层模型",
	"dm-auto-model/text.L0": "个人版登录态别名，上游不暴露底层模型",
}

// TestProviderModelsArePricedOrDocumented 防止新增可路由型号后静默失去成本显示。
// 覆盖有静态 Models() 列表的内置服务商；动态发现的目录由上面的实测型号清单覆盖。
func TestProviderModelsArePricedOrDocumented(t *testing.T) {
	groups := map[string][]string{
		"deepseek":  deepseek.Models(),
		"kimi":      kimi.Models(),
		"minimax":   append([]string{minimax.PreviewModel}, minimax.Models()...),
		"mimo":      mimo.Models(),
		"stepfun":   stepfun.Models(),
		"atria":     atria.Models(),
		"river":     river.Models(),
		"workbuddy": workbuddyai.Models(),
		"dumate":    dumate.Models(),
	}
	for provider, models := range groups {
		for _, model := range models {
			if _, ok := Lookup(model); ok {
				continue
			}
			if reason, ok := unpriced[model]; ok && reason != "" {
				continue
			}
			t.Errorf("%s: model %q has no publisher price and no documented reason", provider, model)
		}
	}
}

// TestObservedRequestModelsArePriced 是本机真实请求明细（2026-12-04 只读核对）的回归：
// 这些型号都必须能按发布商官方价定价；确实没有官方价的型号显式列出。
func TestObservedRequestModelsArePriced(t *testing.T) {
	priced := []string{
		"gemini-4-carbon-high",
		"gemini-4-carbon",
		"gemini-4-carbon-medium",
		"gemini-4-neon",
		"gemini-4-neon-high",
		"gpt-6.2-sol",
		"gpt-6-luna",
		"deepseek-ai/DeepSeek-V4.1-Flash-1017",
		"deepseek-v4.1-flash",
		"deepseek-v4.1-flash-1017",
		"DeepSeek-V4.1-Flash-1017(River)",
		"deepseek-v4.1-flash-1017(HowToFix)",
		"deepseek-v4.1-flash(WorkBuddy AI)",
		"gemini-2.5-flash-lite",
		"claude-opus-5-5-high",
	}
	for _, model := range priced {
		if _, ok := Lookup(model); !ok {
			t.Errorf("observed request model lost its publisher price: %q", model)
		}
	}
	for _, model := range []string{"gemini-4-hydrogen-sonar", "model-text", ""} {
		if _, ok := Lookup(model); ok {
			t.Errorf("observed request model without publisher price became priced: %q", model)
		}
	}
}
