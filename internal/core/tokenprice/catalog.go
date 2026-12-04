package tokenprice

import "strings"

// 价格来源与核对日期只记录在代码里，不进入请求／界面数据。
// 核对日期是人工读取发布商官方 API 价格页的日期；调价后必须重新核对。
const verifiedOn = "2026-12-04"

const (
	sourceOpenAI    = "https://developers.openai.com/api/docs/pricing"
	sourceGoogle    = "https://aistudio.google.com/docs/pricing"
	sourceAnthropic = "https://platform.claude.com/docs/en/about-claude/pricing"
	sourceDeepSeek  = "https://api-docs.deepseek.com/quick_start/pricing/"
	sourceKimi      = "https://platform.kimi.ai/docs/pricing/chat"
	sourceMiniMax   = "https://platform.minimax.io/docs/pricing/overview"
	sourceMiMo      = "https://mimo.mi.com/docs/en-US/price/pay-as-you-go"
	sourceZAI       = "https://docs.z.ai/guides/overview/pricing"
	sourceXAI       = "https://docs.grok.com/developers/pricing"
	sourceStepFun   = "https://platform.stepfun.ai/docs/en/guides/pricing/details"
	sourceQwen      = "https://www.alibabacloud.com/help/en/model-studio/qwen3-8-27b"
)

// entry 是一条官方标价及其出处，供 Lookup 与覆盖测试使用。
type entry struct {
	Price
	publisher  string
	source     string
	verifiedOn string
}

// prices 以模型发布商官方模型 ID（小写）为键。
//
// 同一模型只保留一条发布商价格：接入通道（直连、订阅、River、WorkBuddy、HowToFix
// 等）不改变参考价。官方未公布缓存读取价（例如不支持 prompt caching 的推理型号）时
// CachedInput 与 Input 相同，表示不虚构折扣。
var prices = buildPrices()

func buildPrices() map[string]entry {
	result := make(map[string]entry, 160)
	add := func(publisher, source string, models map[string]Price) {
		for model, price := range models {
			result[strings.ToLower(model)] = entry{Price: price, publisher: publisher, source: source, verifiedOn: verifiedOn}
		}
	}
	add("OpenAI", sourceOpenAI, openAIPrices)
	add("Google", sourceGoogle, googlePrices)
	add("Anthropic", sourceAnthropic, anthropicPrices)
	add("DeepSeek", sourceDeepSeek, deepSeekPrices)
	add("Moonshot AI", sourceKimi, kimiPrices)
	add("MiniMax", sourceMiniMax, miniMaxPrices)
	add("Xiaomi MiMo", sourceMiMo, miMoPrices)
	add("Z.AI", sourceZAI, zaiPrices)
	add("xAI", sourceXAI, xaiPrices)
	add("StepFun", sourceStepFun, stepFunPrices)
	add("Alibaba Cloud (Qwen)", sourceQwen, qwenPrices)
	return result
}

// aliases 只收录有依据的同义模型 ID：发布商历史名称／官方版本别名，或中转站
// 对同一发布商模型的变体命名。键与目标均为小写；目标必须是 prices 中的键。
// 没有依据的相似名称不得加入。
var aliases = map[string]string{
	// DeepSeek 官方说明：旧名称 deepseek-v4-flash、deepseek-v4-flash-vision-exp 仍可调用，
	// 由 DeepSeek-V4.1-Flash-1017 提供服务并按 Flash 价格计费。
	"deepseek-v4-flash":            "deepseek-flash",
	"deepseek-v4-flash-vision-exp": "deepseek-flash",
	// 发布商版本号／中转站地区后缀：底层仍是官方 deepseek-flash（DeepSeek-V4.1-Flash-1017）。
	"deepseek-v4.1-flash":         "deepseek-flash",
	"deepseek-v4.1-flash-1017":    "deepseek-flash",
	"deepseek-v4.1-flash-sg":      "deepseek-flash",
	"deepseek-v4.1-flash-1017-sg": "deepseek-flash",
	// MiniMax 目录里的预览名，官方计费页发布的是无 -Preview 的 MiniMax-M3.1-Flash。
	"minimax-m3.1-flash-preview": "minimax-m3.1-flash",
	// 中转站写法少了 v：mimo-2.6-flash 即 Xiaomi MiMo-V2.6-Flash。
	"mimo-2.6-flash": "mimo-v2.6-flash",
	// 中转站“liberated-sg”变体：发布商页没有该名称，但基础型号明确是同一 Grok 型号。
	"grok-4.7-liberated-sg": "grok-4.7",
	"grok-4.6-liberated-sg": "grok-4.6",
	"grok-4.5-liberated-sg": "grok-4.5",
	// Google 官方弃用页：2.5 Pro／2.5 Flash／3.7 Flash 的请求自动路由到后继型号并按后继型号
	// 的官方价计费；3.x 的 -preview 是同一模型的正式 ID 写法。
	"gemini-2.5-pro":                     "gemini-3.8-flash",
	"gemini-2.5-flash":                   "gemini-3.5-flash-lite",
	"gemini-3.7-flash":                   "gemini-3.8-flash",
	"gemini-3.1-pro-preview":             "gemini-3.1-pro",
	"gemini-3.1-pro-preview-customtools": "gemini-3.1-pro",
	"gemini-3-flash-preview":             "gemini-3-flash",
	// Antigravity／Cloud Code 客户端把同一模型发布成 “-tiered” 服务形态；发布商价格页
	// 只有基础型号，按基础型号官方价计（研究记录见任务 TASK-20261204-001）。
	"gemini-3.8-flash-tiered":  "gemini-3.8-flash",
	"gemini-3.7-flash-tiered":  "gemini-3.8-flash",
	"gemini-4-hydrogen-tiered": "gemini-4-hydrogen",
	// 官方弃用页：gemini-3.5-flash 的请求自动路由到 gemini-3.6-flash 并按后者价格计费。
	"gemini-3.5-flash": "gemini-3.6-flash",
	// River 的 “Qwen/Qwen3.8-27B-FP8” 是官方开放权重的 FP8 部署名；发布商按
	// qwen3.8-27b 计费，没有单独的 -FP8 价格。
	"qwen3.8-27b-fp8": "qwen3.8-27b",
}

// 2026-12-04 核对 https://developers.openai.com/api/docs/pricing 的 Standard 档：
// 标准按量、短上下文（≤272K 输入），USD / 百万 Token，顺序为输入／缓存读取／输出。
// 长上下文（>272K 输入）按官方同一页的 Long context 列记录；Batch／Flex／Fast／
// Ultrafast、缓存写入（30m／12h）、区域与 FedRAMP 加价、后台折扣不在此表内。
var openAIPrices = map[string]Price{
	// Flagship
	"gpt-6.2-astra": {Input: 8, CachedInput: 0.4, Output: 40, LongContext: &LongContext{FromInput: 272001, Input: 16, CachedInput: 0.8, Output: 60}},
	"gpt-6.2-sol":   {Input: 2, CachedInput: 0.1, Output: 10, LongContext: &LongContext{FromInput: 272001, Input: 4, CachedInput: 0.2, Output: 15}},
	"gpt-6-astra":   {Input: 10, CachedInput: 1, Output: 50, LongContext: &LongContext{FromInput: 272001, Input: 20, CachedInput: 2, Output: 75}},
	"gpt-6.1-sol":   {Input: 2, CachedInput: 0.1, Output: 10, LongContext: &LongContext{FromInput: 272001, Input: 4, CachedInput: 0.2, Output: 15}},
	"gpt-6.1-terra": {Input: 1, CachedInput: 0.05, Output: 5, LongContext: &LongContext{FromInput: 272001, Input: 2, CachedInput: 0.1, Output: 7.5}},
	"gpt-6-luna":    {Input: 0.1, CachedInput: 0.01, Output: 0.5, LongContext: &LongContext{FromInput: 272001, Input: 0.2, CachedInput: 0.02, Output: 0.75}},
	"gpt-6-sol":     {Input: 2, CachedInput: 0.2, Output: 10, LongContext: &LongContext{FromInput: 272001, Input: 4, CachedInput: 0.4, Output: 15}},
	"gpt-5.6-sol":   {Input: 5, CachedInput: 0.5, Output: 30, LongContext: &LongContext{FromInput: 272001, Input: 10, CachedInput: 1, Output: 45}},
	"gpt-5.6-terra": {Input: 2, CachedInput: 0.2, Output: 12, LongContext: &LongContext{FromInput: 272001, Input: 4, CachedInput: 0.4, Output: 18}},
	"gpt-5.6-luna":  {Input: 0.2, CachedInput: 0.02, Output: 1.2, LongContext: &LongContext{FromInput: 272001, Input: 0.4, CachedInput: 0.04, Output: 1.8}},
	"gpt-5.5":       {Input: 5, CachedInput: 0.5, Output: 30, LongContext: &LongContext{FromInput: 272001, Input: 10, CachedInput: 1, Output: 45}},
	// 官方未公布缓存读取价（不支持 prompt caching）：按输入价计，不给虚构折扣。
	"gpt-5.5-pro":   {Input: 30, CachedInput: 30, Output: 180, LongContext: &LongContext{FromInput: 272001, Input: 60, CachedInput: 60, Output: 270}},
	"gpt-5.4":       {Input: 2.5, CachedInput: 0.25, Output: 15, LongContext: &LongContext{FromInput: 272001, Input: 5, CachedInput: 0.5, Output: 22.5}},
	"gpt-5.4-pro":   {Input: 30, CachedInput: 30, Output: 180, LongContext: &LongContext{FromInput: 272001, Input: 60, CachedInput: 60, Output: 270}},
	"gpt-5.4-mini":  {Input: 0.75, CachedInput: 0.075, Output: 4.5},
	"gpt-5.4-nano":  {Input: 0.2, CachedInput: 0.02, Output: 1.25},
	"gpt-5.2":       {Input: 1.75, CachedInput: 0.175, Output: 14},
	"gpt-5.2-pro":   {Input: 21, CachedInput: 21, Output: 168},
	"gpt-5.1":       {Input: 1.25, CachedInput: 0.125, Output: 10},
	"gpt-5":         {Input: 1.25, CachedInput: 0.125, Output: 10},
	"gpt-5-mini":    {Input: 0.25, CachedInput: 0.025, Output: 2},
	"gpt-5-nano":    {Input: 0.05, CachedInput: 0.005, Output: 0.4},
	"gpt-5-pro":     {Input: 15, CachedInput: 15, Output: 120},
	"gpt-5.3-codex": {Input: 1.75, CachedInput: 0.175, Output: 14},
	// Legacy / 其他
	"gpt-4.1":      {Input: 2, CachedInput: 0.5, Output: 8},
	"gpt-4.1-mini": {Input: 0.4, CachedInput: 0.1, Output: 1.6},
	"gpt-4o":       {Input: 2.5, CachedInput: 1.25, Output: 10},
	"gpt-4o-mini":  {Input: 0.15, CachedInput: 0.075, Output: 0.6},
	"o3":           {Input: 2, CachedInput: 0.5, Output: 8},
	"o3-pro":       {Input: 20, CachedInput: 20, Output: 80},
	"chat-latest":  {Input: 5, CachedInput: 0.5, Output: 30},
}

// 2026-12-04 核对 https://aistudio.google.com/docs/pricing（Gemini API Standard 档，
// 付费层，USD／百万 Token）：标准按量价，不含上下文缓存存储费与 Batch／Flex／Priority。
// Gemini 4 系列在 1M 统一上下文内只有单一价格；Gemini 3 系列缓存读取约为输入价的 10%。
// 文字／图片／视频输入按页面列出的基础输入价；音频输入另有更高价，不建模。
// 3.8 Flash 当前价执行到 2026-12-31，官方公布 2027-01-01 起翻倍，届时需重新核对。
var googlePrices = map[string]Price{
	"gemini-4-carbon":   {Input: 4.00, CachedInput: 0.20, Output: 20.00},
	"gemini-4-neon":     {Input: 3.00, CachedInput: 0.15, Output: 15.00},
	"gemini-4-hydrogen": {Input: 1.50, CachedInput: 0.075, Output: 7.50},
	// 官方注明 2026-12-15 起请求自动路由到 Gemini 4 Carbon，并按相同价格计费。
	"gemini-4-argon":   {Input: 4.00, CachedInput: 0.20, Output: 20.00},
	"gemini-3.8-flash": {Input: 0.75, CachedInput: 0.075, Output: 3.75},
	// 3.6 Flash 是同价的上一代 Flash 型号；3.5 Flash 的请求由官方路由到它。
	"gemini-3.6-flash":      {Input: 0.75, CachedInput: 0.075, Output: 3.75},
	"gemini-3.5-flash-lite": {Input: 0.30, CachedInput: 0.03, Output: 2.50},
	"gemini-3.1-pro": {
		Input: 2.00, CachedInput: 0.20, Output: 12.00,
		LongContext: &LongContext{FromInput: 200001, Input: 4.00, CachedInput: 0.40, Output: 18.00},
	},
	"gemini-3.1-flash-lite": {Input: 0.25, CachedInput: 0.025, Output: 1.50},
	"gemini-3-flash":        {Input: 0.50, CachedInput: 0.05, Output: 3.00},
	"gemini-2.5-flash-lite": {Input: 0.10, CachedInput: 0.01, Output: 0.40},
}

// 2026-12-04 核对 https://platform.claude.com/docs/en/about-claude/pricing：
// USD / 百万 Token，Base input／Cache hits and refreshes／Output。缓存写入（5m 1.25x、
// 1h 2x）、Batch 5 折、Fast mode、US 区域 1.1x、工具与搜索附加费不建模。
// 4.6 及以后型号的 1M 上下文按标准价计；Haiku 5.5 按提示词长度分档（>100K 加价）。
// 4.5 及更早的退役型号仍按官方表保留价格（云端仍可能提供）。
var anthropicPrices = map[string]Price{
	"claude-fable-5-2":  {Input: 8, CachedInput: 0.20, Output: 40},
	"claude-mythos-5-2": {Input: 8, CachedInput: 0.20, Output: 40},
	"claude-fable-5-1":  {Input: 10, CachedInput: 0.25, Output: 50},
	"claude-mythos-5-1": {Input: 10, CachedInput: 0.25, Output: 50},
	"claude-fable-5":    {Input: 10, CachedInput: 1, Output: 50},
	"claude-mythos-5":   {Input: 10, CachedInput: 1, Output: 50},
	"claude-opus-5-5":   {Input: 4, CachedInput: 0.20, Output: 20},
	"claude-opus-5":     {Input: 5, CachedInput: 0.50, Output: 25},
	"claude-opus-4-8":   {Input: 5, CachedInput: 0.50, Output: 25},
	"claude-opus-4-7":   {Input: 5, CachedInput: 0.50, Output: 25},
	"claude-opus-4-6":   {Input: 5, CachedInput: 0.50, Output: 25},
	"claude-opus-4-5":   {Input: 5, CachedInput: 0.50, Output: 25},
	"claude-opus-4-1":   {Input: 15, CachedInput: 1.50, Output: 75},
	"claude-opus-4":     {Input: 15, CachedInput: 1.50, Output: 75},
	"claude-sonnet-5-5": {Input: 2, CachedInput: 0.10, Output: 10},
	"claude-sonnet-5":   {Input: 2, CachedInput: 0.20, Output: 10},
	"claude-sonnet-4-6": {Input: 3, CachedInput: 0.30, Output: 15},
	"claude-sonnet-4-5": {Input: 3, CachedInput: 0.30, Output: 15},
	"claude-sonnet-4":   {Input: 3, CachedInput: 0.30, Output: 15},
	"claude-haiku-5-5": {
		Input: 0.10, CachedInput: 0.01, Output: 0.50,
		LongContext: &LongContext{FromInput: 100001, Input: 0.50, CachedInput: 0.05, Output: 2.50},
	},
	"claude-haiku-4-5": {Input: 1, CachedInput: 0.10, Output: 5},
}

// 2026-12-04 核对 https://api-docs.deepseek.com/quick_start/pricing/：
// USD 标准按量价，取「高峰时段」列表价（空闲时段为半价，属于时段折扣，不建模）。
// 官方把旧名称 deepseek-v4-flash／deepseek-v4-flash-vision-exp 按 Flash 价格计费。
var deepSeekPrices = map[string]Price{
	// MODEL VERSION DeepSeek-V4.1-Flash-1017，1M 上下文、384K 输出。
	"deepseek-flash": {Input: 0.30, CachedInput: 0.006, Output: 1.20},
	// MODEL VERSION DeepSeek-V4-Pro-0813。
	"deepseek-v4-pro": {Input: 1.32, CachedInput: 0.044, Output: 3.96},
}

// 2026-12-04 核对 https://platform.kimi.ai/docs/pricing/chat（国际站 USD 标价）：
// 标准按量价，无峰谷档；缓存命中价按官方 Cached Input 列，缓存写入不建模。
var kimiPrices = map[string]Price{
	"kimi-k3":                  {Input: 3.00, CachedInput: 0.30, Output: 15.00},
	"kimi-k3.1-pro":            {Input: 2.00, CachedInput: 0.20, Output: 10.00},
	"kimi-k3.1-pro-highspeed":  {Input: 4.00, CachedInput: 0.20, Output: 20.00},
	"kimi-k2.7-code":           {Input: 0.95, CachedInput: 0.19, Output: 4.00},
	"kimi-k2.7-code-highspeed": {Input: 1.90, CachedInput: 0.38, Output: 8.00},
	"kimi-k2.6":                {Input: 0.95, CachedInput: 0.16, Output: 4.00},
}

// 2026-12-04 核对 https://platform.minimax.io/docs/pricing/overview（国际站 USD）：
// 标准按量价；M3 在 ≤512K 输入档的价格已含官方永久 5 折，>512K 单独一档。
// M2.5／M2.7 系列已于 2026-11-18 官方下线并从价格页移除，不再给参考价。
var miniMaxPrices = map[string]Price{
	"minimax-m3": {
		Input: 0.30, CachedInput: 0.06, Output: 1.20,
		LongContext: &LongContext{FromInput: 512001, Input: 0.60, CachedInput: 0.12, Output: 2.40},
	},
	"minimax-m3.1-flash": {Input: 0.15, CachedInput: 0.015, Output: 0.60},
}

// 2026-12-04 核对 https://mimo.mi.com/docs/en-US/price/pay-as-you-go（海外 USD）：
// 标准按量价，缓存命中价按官方 Cache Hit 列；缓存写入限时免费，不建模。
var miMoPrices = map[string]Price{
	"mimo-v2.6-pro":            {Input: 0.435, CachedInput: 0.0036, Output: 0.87},
	"mimo-v2.6-flash":          {Input: 0.14, CachedInput: 0.0028, Output: 0.28},
	"mimo-v2.6-pro-ultraspeed": {Input: 4.35, CachedInput: 0.036, Output: 8.70},
}

// 2026-12-04 核对 https://docs.z.ai/guides/overview/pricing（国际站 USD）：
// 标准按量价，缓存读取按 Cache Hit 列；GLM-5 系列国际站为单档价。
// GLM-5-Turbo（目录里的 glm-5.0-turbo）只在智谱国内站公布人民币价，不换算美元，故不收录。
var zaiPrices = map[string]Price{
	"glm-5.4":       {Input: 1.40, CachedInput: 0.26, Output: 4.40},
	"glm-5.3":       {Input: 1.40, CachedInput: 0.26, Output: 4.40},
	"glm-5.3-flash": {Input: 0.15, CachedInput: 0.03, Output: 0.50},
	"glm-5.2":       {Input: 1.40, CachedInput: 0.26, Output: 4.40},
	"glm-4.7":       {Input: 0.60, CachedInput: 0.11, Output: 2.20},
	"glm-4.6":       {Input: 0.60, CachedInput: 0.11, Output: 2.20},
	"glm-4.6v":      {Input: 0.30, CachedInput: 0.05, Output: 0.90},
}

// 2026-12-04 核对 https://docs.grok.com/developers/pricing：
// 标准按量价；提示词达到 200K Token 后整笔请求按长上下文档计价。
// 美国区域端点 1.1x、Batch 8 折、Priority 2x 不建模。
var xaiPrices = map[string]Price{
	"grok-4.7": {Input: 2.00, CachedInput: 0.50, Output: 6.00, LongContext: &LongContext{FromInput: 200000, Input: 4.00, CachedInput: 1.00, Output: 12.00}},
	"grok-4.6": {Input: 2.00, CachedInput: 0.50, Output: 6.00, LongContext: &LongContext{FromInput: 200000, Input: 4.00, CachedInput: 1.00, Output: 12.00}},
	"grok-4.5": {Input: 2.00, CachedInput: 0.30, Output: 6.00, LongContext: &LongContext{FromInput: 200000, Input: 4.00, CachedInput: 0.60, Output: 12.00}},
}

// 2026-12-04 核对 https://platform.stepfun.ai/docs/en/guides/pricing/details
// （国际站 USD 标准按量价）。step-router-v1 只按 Step Plan 积分结算、没有独立
// 按量价，保持未知。
var stepFunPrices = map[string]Price{
	"step-5-preview":      {Input: 1.00, CachedInput: 0.10, Output: 2.70},
	"step-5":              {Input: 1.00, CachedInput: 0.10, Output: 2.70},
	"step-3.7-flash":      {Input: 0.20, CachedInput: 0.04, Output: 1.15},
	"step-3.5-flash":      {Input: 0.10, CachedInput: 0.02, Output: 0.30},
	"step-3.5-flash-2603": {Input: 0.10, CachedInput: 0.02, Output: 0.30},
}

// 2026-12-04 核对 https://www.alibabacloud.com/help/en/model-studio/qwen3-8-27b
// （Alibaba Cloud Model Studio 新加坡／国际站原始标价，USD）：输入／隐式缓存命中／输出。
var qwenPrices = map[string]Price{
	"qwen3.8-27b": {Input: 0.50, CachedInput: 0.10, Output: 3.00},
}
