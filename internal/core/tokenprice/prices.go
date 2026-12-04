// Package tokenprice 提供按模型发布商官方 API 标价折算的美元参考成本。
//
// 只服务本机用量估算（请求成本、订阅额度参考），不是实时账单、订阅余额或接入通道报价：
// 同一模型无论经直连、订阅通道、聚合服务商还是中转站到达，都按发布商官方标价计算
// （见 docs/decisions/ADR-032-publisher-official-model-pricing.md）。
// 无法确认发布商官方价的型号保持未知，不按名称猜测、不换汇。
package tokenprice

import (
	"regexp"
	"strings"

	catalog "omniproxy/internal/core/modelcatalog"
)

// LongContext 是同一模型在输入 Token 超过官方阈值后的加价档，
// 单位与 Price 相同，均为 USD / 百万 Token。
type LongContext struct {
	// FromInput 是官方公布的阈值：输入 Token 达到该值时整笔请求按本档计价。
	// 例如官方“短上下文 ≤272K、长上下文 >272K”写作 272001，“≥200K”写作 200000。
	FromInput int64
	// Input／CachedInput／Output 是对应档位的官方标准按量单价。
	Input, CachedInput, Output float64
}

// Price 是模型发布商官方 API 的标准按量参考价，单位为 USD / 百万 Token。
// CachedInput 是官方缓存读取（cached input / cache hit）价；官方未公布缓存价时
// 与 Input 相同，表示不虚构缓存折扣。
type Price struct {
	Input       float64
	CachedInput float64
	Output      float64
	// LongContext 只在发布商官方价格页明确公布上下文分档时填写，否则为 nil。
	LongContext *LongContext
}

// rates 返回本次输入 Token 总量适用的官方单价。
func (p Price) rates(input int64) (cacheMiss, cacheHit, output float64) {
	if p.LongContext != nil && input >= p.LongContext.FromInput {
		return p.LongContext.Input, p.LongContext.CachedInput, p.LongContext.Output
	}
	return p.Input, p.CachedInput, p.Output
}

// UnitRates 返回本次输入 Token 总量适用的官方单价（USD／百万 Token），
// 供累计用量按与请求成本相同的分档口径折算，避免调用方复制长上下文阈值逻辑。
func (p Price) UnitRates(input int64) (cacheMiss, cacheHit, output float64) {
	if input < 0 {
		input = 0
	}
	return p.rates(input)
}

// Cost 返回缓存未知时的上下界；输入总量已经包含缓存读取，不能重复计费。
// 缓存计数非法时按输入量收敛，避免把历史脏数据算成负成本。
func (p Price) Cost(input, output int64, cached *int64) (float64, float64) {
	if input < 0 {
		input = 0
	}
	if output < 0 {
		output = 0
	}
	cacheMiss, cacheHit, outputRate := p.rates(input)
	if cached != nil {
		hit := *cached
		if hit < 0 {
			hit = 0
		}
		if hit > input {
			hit = input
		}
		value := (float64(input-hit)*cacheMiss + float64(hit)*cacheHit + float64(output)*outputRate) / 1e6
		return value, value
	}
	return (float64(input)*cacheHit + float64(output)*outputRate) / 1e6,
		(float64(input)*cacheMiss + float64(output)*outputRate) / 1e6
}

// Lookup 按发布商官方价匹配模型；未知型号绝不回退为其他型号或通道的价格。
//
// 匹配顺序：先精确匹配小写 ID，再按有依据的归一规则（[1m]、独立路由装饰、
// 发布商仓库前缀、档位后缀、日期版本、显式别名）逐层放宽。归一后的候选只有
// 在价格表里存在时才会命中，因此不会把「名字像」的型号合并。
func Lookup(model string) (Price, bool) {
	for _, candidate := range candidates(model) {
		if price, ok := prices[candidate]; ok {
			return price.Price, true
		}
		if target, ok := aliases[candidate]; ok {
			if price, ok := prices[target]; ok {
				return price.Price, true
			}
		}
	}
	return Price{}, false
}

// maxCandidates 限制归一展开的规模；正常模型 1～3 步即可命中。
const maxCandidates = 24

// candidates 生成模型 ID 的归一候选，按精确到宽松的广度优先顺序。
func candidates(model string) []string {
	start := strings.ToLower(strings.TrimSpace(model))
	for {
		trimmed := strings.TrimSpace(strings.TrimSuffix(start, "[1m]"))
		if trimmed == start {
			break
		}
		start = trimmed
	}
	result := make([]string, 0, 4)
	seen := map[string]bool{}
	queue := []string{start}
	for len(queue) > 0 && len(result) < maxCandidates {
		current := queue[0]
		queue = queue[1:]
		if current == "" || seen[current] {
			continue
		}
		seen[current] = true
		result = append(result, current)
		for _, next := range derive(current) {
			if next != "" && next != current && !seen[next] {
				queue = append(queue, next)
			}
		}
	}
	return result
}

// derive 返回一步归一结果；每条规则都只做有依据的字符串变换，不猜价格。
func derive(model string) []string {
	derived := make([]string, 0, 6)
	// 装饰后缀可能包住长上下文后缀（模型[1m](服务商)），逐层归一后仍要去掉 [1m]。
	if value := strings.TrimSpace(strings.TrimSuffix(model, "[1m]")); value != model && value != "" {
		derived = append(derived, value)
	}
	if value, ok := stripProviderDecoration(model); ok {
		derived = append(derived, value)
	}
	if value, ok := stripRepoPrefix(model); ok {
		derived = append(derived, value)
	}
	if base, _, ok := catalog.EffortVariantBaseName(model); ok {
		derived = append(derived, strings.ToLower(base))
	}
	if value, ok := stripThinkingVariant(model); ok {
		derived = append(derived, value)
	}
	if value, ok := stripDateSuffix(model); ok {
		derived = append(derived, value)
	}
	if target, ok := aliases[model]; ok {
		derived = append(derived, target)
	}
	return derived
}

// stripProviderDecoration 去掉独立路由模式发布的 “模型(服务商)” 装饰后缀。
// 只接受「非空前缀 + 末尾括号」形状；带空格的前缀不是模型 ID，保持原样。
func stripProviderDecoration(model string) (string, bool) {
	open := strings.LastIndex(model, "(")
	if open <= 0 || !strings.HasSuffix(model, ")") {
		return "", false
	}
	if strings.ContainsAny(model[open+1:len(model)-1], "()") {
		return "", false
	}
	prefix := strings.TrimSpace(model[:open])
	if prefix == "" || strings.ContainsAny(prefix, " ") {
		return "", false
	}
	return prefix, true
}

// repoPrefixes 是已确认的发布商仓库前缀；只接受这些前缀，不把任意 “a/b” 当别名。
var repoPrefixes = []string{
	"deepseek-ai/",
	"moonshotai/",
	"zai-org/",
	"qwen/",
	"nvidia/",
	"openai/",
	"anthropic/",
	"google/",
	"minimaxai/",
	"minimax/",
	"xiaomimimo/",
}

// stripRepoPrefix 去掉发布商仓库前缀，例如 deepseek-ai/deepseek-v4.1-flash。
func stripRepoPrefix(model string) (string, bool) {
	for _, prefix := range repoPrefixes {
		if strings.HasPrefix(model, prefix) {
			value := strings.TrimSpace(model[len(prefix):])
			return value, value != ""
		}
	}
	return "", false
}

var versionedSuffix = regexp.MustCompile(`-\d{4}-\d{2}-\d{2}$`)

// stripThinkingVariant 去掉订阅通道为 Claude 模型发布的 “…-thinking” 变体后缀。
// Anthropic 官方模型 ID 不带该后缀；其他发布商的 “-thinking” 可能是独立型号
// （例如 kimi-k2-thinking），因此只在 claude- 前缀下使用这条规则。
func stripThinkingVariant(model string) (string, bool) {
	if !strings.HasPrefix(model, "claude-") || !strings.HasSuffix(model, "-thinking") {
		return "", false
	}
	base := strings.TrimSuffix(model, "-thinking")
	return base, base != "" && base != model
}

// stripDateSuffix 去掉 OpenAI／Anthropic 等发布商的日期版本后缀，如 -2026-03-05。
func stripDateSuffix(model string) (string, bool) {
	if !versionedSuffix.MatchString(model) {
		return "", false
	}
	return versionedSuffix.ReplaceAllString(model, ""), true
}
