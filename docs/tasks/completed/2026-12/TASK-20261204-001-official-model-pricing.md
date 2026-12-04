# TASK-20261204-001: 模型参考价改为发布商官方 API 标价

## Status

Completed

## Created

2026-12-04 14:05

## Request

用户原始需求（2026-12-04）：

> 目前我这个里面的模型价格估算做的太差了，我们以后的模型价格就按照每个模型的官方服务商的
> API 价格计算，不需要考虑不同服务商的，就按模型发布商的官方价格即可。

要点：

- 价格估算质量太差，需要重做。
- 参考价按**模型发布商（publisher）的官方 API 标价**计算。
- 不需要考虑不同接入服务商（中转站、订阅通道、River 等）的差异化单价。

## Goal

把「估算成本／美元额度参考」使用的模型参考价改为「每个模型发布商官方 API 标准按量标价」：
同名模型无论走哪条通道都用发布商官方价；补齐实际在用和已发现型号的参考价，修正缓存读取
价，未知价格继续显示 `—` 而不是猜。

## Background

- 参考价唯一来源是 `internal/core/tokenprice/prices.go` 里的静态表（USD / 百万 Token）：
  `Input`、`CachedInput`、`Output` 三个字段。
- 消费方只有两处：
  - `internal/application/activity/request_cost.go`：请求明细／导出成本；
  - `internal/application/activity/quota_estimate.go`：Codex 5h／周美元额度参考估算。
- 现表最后一次逐项核对是 2026-10-20，只核对了 5 个 OpenAI 型号；其余价格迁移自旧版前端，
  且本机真实使用型号大多不在表内。
- 只读副本实测（`D:\OmniPProxy-data\omniproxy.db` 只读拷贝）近全部历史请求明细，
  18 个模型 ID 中只有 `gemini-2.5-flash-lite`、`gpt-6-luna`、`model-text` 能命中现表；
  使用量最高的 `gemini-4-carbon-high`（2427 次）、`gpt-6.2-sol`（2249 次）、
  `gemini-4-neon-high`（1896 次）、`deepseek-ai/DeepSeek-V4.1-Flash-1017`（1512 次）、
  `claude-opus-5-5-high`（404 次）全部显示 `—`。这就是「价格估算太差」的直接原因。
- 现表缓存价明显偏离发布商官方口径：Anthropic 缓存读取按输入同价（官方 0.1x 或更低）、
  Gemini 缓存读取按输入同价（官方约 0.1x）、DeepSeek 没有缓存命中价（官方缓存命中显著更低）。
- 现表按模型 ID 精确匹配，无法识别带推理档位后缀、`[1m]` 后缀、发布商仓库前缀
  （`deepseek-ai/`、`moonshotai/` 等）和独立路由装饰（`模型(服务商)`）的 ID。
- 历史记录里已实际出现 `DeepSeek-V4.1-Flash-1017(River)`、`deepseek-v4.1-flash-1017(HowToFix)`、
  `deepseek-v4.1-flash(WorkBuddy AI)` 等装饰 ID，说明装饰后缀也可能进入明细。

## Scope

- 重写 `internal/core/tokenprice`：按发布商维护官方标价、缓存读取价与来源／核对日期。
- 增加 ID 归一化：`[1m]`、独立路由 `(服务商)` 装饰、推理档位后缀（`-high` 等）、
  `-thinking`、日期版本后缀、带发布商仓库前缀的 ID；只在基础型号有已核对官方价时归一，
  不做前缀猜测。
- 补齐型号覆盖：本机实际使用型号、各内置服务商目录与账户已发现目录中的可识别型号，
  以及 OpenAI／Anthropic／Google 的历史型号。
- 更新请求成本与额度估算的文案、产品文档和回归测试。
- 增加「目录型号必须有价或明确无官方价」的覆盖回归测试，防止以后新增型号再次静默缺价。

## Out of Scope

- 不按接入服务商拆分价格（用户明确不要）；River／WorkBuddy／HowToFix 等通道使用发布商价格。
- 不抓取或缓存上游 `/api/pricing`、`modelPromotions` 等通道报价。
- 不为人民币报价换汇；发布商只公布人民币时，若没有官方美元标价则保持未知。
- 不建模批量／Flex／Fast／Ultrafast、缓存写入、工具调用、时段折扣、区域加价等附加计费；
  只取标准按量、短上下文（或标注的基准档）单价，并在文档中写明。
- 不改变成本公式、不改变额度估算的 5%／缺用量／未知价格门槛。
- 不新增 UI 页面；只更新现有说明文案。
- 不回溯修改已发布版本说明和历史任务记录。

## Existing Behavior

- `tokenprice.Lookup(model)` 精确匹配小写 ID（仅去 `[1m]`），未知型号返回 false。
- 请求成本：用量完整且型号有价才算，缓存明细未知时给未命中／全命中区间。
- 额度估算：窗口内任一模型无价则整窗 `unknown_price`，显示 `—`。
- 缓存读取按 `CachedInput` 单独计价，输入总量已包含缓存，不重复计费。

## Expected Behavior

- 参考价以发布商官方 API 标准按量美元标价为准，来源与核对日期写入代码与文档。
- 实际在用型号（含档位变体、仓库前缀 ID、装饰 ID）都能命中发布商基础型号的官方价。
- 缓存读取价按官方缓存命中价（OpenAI 0.1x、Anthropic 官方 cache read、DeepSeek 缓存命中、
  Gemini 缓存输入等）。
- 同一型号经不同通道（直连／River／订阅／中转）使用同一发布商价格。
- 无法确认发布商官方价的型号保持 `—`，并在测试中显式列为「无官方 API 标价」。
- 文案明确写出「按模型发布商官方 API 标价估算，不是账单」。

---

# Analysis

## Related Modules

- `internal/core/tokenprice`：参考价表与 `Cost` 计算（唯一数据源）。
- `internal/application/activity/request_cost.go`、`queries.go`、`export.go`：请求成本。
- `internal/application/activity/quota_estimate.go`：额度美元估算。
- `internal/application/activity/request_cost_test.go`、`quota_estimate*_test.go`。
- `internal/transport/wails/activity_export.go`：成本导出格式（不改）。
- `frontend/src/i18n/locales/activity-zh.ts`、`activity-en.ts`、`frontend/src/features/activity/*`：文案。
- `docs/product/ACTIVITY.md`、`docs/product/SUBSCRIPTION.md`、`docs/product/PRD.md`。
- 各 `internal/provider/*`：型号目录（用于覆盖回归测试，不修改运行时逻辑）。

## Dependencies

- 各发布商官方价格页（OpenAI、Anthropic、Google Gemini API、DeepSeek、Moonshot、MiniMax、
  Xiaomi MiMo、Z.AI、xAI、StepFun、Atria、Alibaba/Qwen、Tencent Hunyuan 等）。
- 2026-12-04 通过公开网页核对；核对结果记录在代码注释与产品文档中。
- 无新增 Go／前端依赖。

## Risks

- 发布商官方页可能同时列多个服务档（标准／批量／弹性／快速／超快速、峰谷时段、
  长上下文倍率、区域加价）。只取标准＋短上下文，必须逐项确认，不能把折扣价当标准价。
- 官方页可能只给人民币或按分钟／按张计价；这类型号不转换成美元，保持未知。
- 归一化规则过宽会把「只是名字像」的不同型号合并；必须显式别名表 + 基础型号有价才归一，
  不接受纯前缀猜测。
- 价格会随时间调整；写入核对日期并在文档提示「非实时价格」。
- 历史请求仍然只保留缓存读取计数，没有缓存写入计数，成本会略低于真实账单；保持既有说明。

---

# Implementation Plan

1. 建立任务记录，只读核对本机数据里实际使用的模型与目录发现型号。
2. 按发布商核对官方 API 标准按量价格（输入／缓存读取／输出，USD / 百万 Token），
   记录来源 URL 与核对日期；无法确认的型号显式记录为无官方价。
3. 重写 `internal/core/tokenprice`：
   - 价格条目带发布商、来源、核对日期；
   - 归一化：`[1m]`、`(服务商)` 装饰、档位后缀、日期版本、仓库前缀、别名；
   - 保持 `Lookup`／`Cost` 的既有调用契约。
4. 补齐覆盖测试：官方价回归、归一化、未知保持未知、目录型号覆盖守卫。
5. 更新前端文案与产品文档（成本口径、来源、限制）。
6. 运行 `task verify`，记录结果，检查 diff，提交并归档任务记录。

---

# Progress

- 2026-12-04 14:05 建立任务记录；只读核对本机数据库：18 个实际模型 ID，其中 15 个当前无价；
  发现请求明细中确实存在 `(服务商)` 装饰 ID。
- 2026-12-04 14:10 确认消费方只有请求成本与额度估算两处；现表缓存价口径与发布商官方不一致。
- 2026-12-04 14:20 开始按发布商核对官方价格页。
- 2026-12-04 14:20 完成 OpenAI、Anthropic、Google、DeepSeek、Moonshot、MiniMax、Xiaomi MiMo、
  Z.AI、xAI、StepFun、Alibaba Qwen 官方价核对；Atria、NVIDIA Nemotron、gpt-oss、DuMate 别名、
  WorkBuddy 内部别名等确认没有发布商官方按量美元价，保持未知。
- 2026-12-04 14:21 重写 `tokenprice`：发布商分组价格表（含来源与核对日期）、缓存读取价、
  官方长上下文分档、ID 归一（`[1m]`、`(服务商)`、仓库前缀、档位后缀、日期版本、Claude `-thinking`、
  显式别名）、目录型号覆盖守卫与实测型号回归测试。
- 2026-12-04 14:23 更新请求成本、额度估算的既有测试期望（长上下文按官方分档后金额变化）、
  前端成本提示文案、ACTIVITY／SUBSCRIPTION／PRD／CURRENT 文档与 ADR-032。

---

# Implementation Result

## Changes

- 价格表改为「发布商 → 官方模型 ID → USD／百万 Token 标准按量价」，每条带发布商、官方价格页与
  核对日期（`internal/core/tokenprice/catalog.go`）：
  - OpenAI Standard 档（含 >272K 长上下文档）：`gpt-6.2-astra/sol`、`gpt-6-astra/6.1-sol/6.1-terra/6-luna/6-sol`、
    `gpt-5.6-*`、`5.5/5.4/5.3`、`5.2/5.1/5`、`4.1/4o`、`o3` 等 30 款；未公布缓存价的 pro 型号按输入价计。
  - Anthropic 官方 Base input／Cache hits／Output 全表：Opus 5.5 `4 / 0.20 / 20`、Sonnet 4.6
    `3 / 0.30 / 15`、Haiku 5.5 按 100K 输入分档，Fable／Mythos／Opus／Sonnet 历史型号均保留。
  - Google Gemini 官方价：4 Carbon/Neon/Hydrogen/Argon、3.8／3.6／3.5 Flash(-Lite)、3.1 Pro
    （200K 分档）、3.1 Flash-Lite、3 Flash、2.5 Flash-Lite；官方弃用路由（2.5 Pro→3.8 Flash、
    2.5 Flash→3.5 Flash-Lite、3.7 Flash→3.8 Flash、3.5 Flash→3.6 Flash）按后继型号官方价计。
  - DeepSeek 高峰标准价＋缓存命中价；旧名称按官方说明归一到 `deepseek-flash`。
  - Moonshot Kimi、MiniMax（M3 512K 分档、M3.1 Flash）、Xiaomi MiMo、Z.AI GLM、xAI Grok
    （200K 分档）、StepFun、Alibaba Qwen 官方价。
  - 明确保持未知：Atria、NVIDIA Nemotron、gpt-oss、DuMate 别名、WorkBuddy 内部别名、
    已下线的 MiniMax M2.5／M2.7、只公布人民币的 GLM-5-Turbo／Hunyuan、按分钟计价的 gpt-live-1、
    无官方型号的 Gemini Sonar／thinking／pro-agent 变体、`step-router-v1` 等。
- ID 归一：`[1m]`、独立路由 `(服务商)` 装饰、发布商仓库前缀、ADR-022 档位后缀、日期版本后缀、
  Claude `-thinking`、显式别名；只有基础型号存在已核对官方价时才命中，未知型号仍返回未知。
- `Price` 增加官方长上下文分档（OpenAI 272K、Gemini 3.1 Pro／xAI 200K、MiniMax 512K、
  Claude Haiku 5.5 100K），`Cost` 按本次输入 Token 选档；缓存未知仍给未命中／全命中区间；
  缓存计数越界收敛，避免负成本。
- 回归与覆盖守卫：`TestOfficialPriceSpotChecks` 固定 17 个关键官方价；
  `TestProviderModelsArePricedOrDocumented` 要求内置服务商静态目录每个型号要么有价、
  要么在显式「无官方价」清单中带原因；`TestObservedRequestModelsArePriced` 固定本机实测型号。
- 文案与文档：请求成本提示改为「模型发布商官方 API 标准按量标价」；ACTIVITY／SUBSCRIPTION／
  PRD／CURRENT 与 ADR-032 同步。

## Files Changed

- `internal/core/tokenprice/prices.go`、`catalog.go`（新增）、`prices_test.go`、
  `catalog_coverage_test.go`（新增）
- `internal/application/activity/{request_cost.go,types.go,quota_estimate.go}`
  及 `request_cost_test.go`、`quota_estimate_test.go`、`quota_estimate_window_test.go`
- `frontend/src/i18n/locales/activity-zh.ts`、`activity-en.ts`
- `docs/decisions/ADR-032-publisher-official-model-pricing.md`（新增）
- `docs/product/{ACTIVITY,SUBSCRIPTION,PRD}.md`、`docs/plans/CURRENT.md`

## Technical Notes

- 长上下文分档让大输入请求更接近官方账单：本机 `gpt-6-luna` 1M 输入的成本由 `0.114` 变为
  `0.203`，既有 activity 测试按官方价更新期望值。
- 价格条目在 `buildPrices` 统一小写并写入发布商／来源／核对日期，测试校验三个字段非空；
  调价时只需改对应发布商分组与 `verifiedOn`。
- 不按通道计价：River 的 DeepSeek／Kimi／GLM／Qwen 与直连共用发布商价；中转站变体只做有
  发布商依据的别名（DeepSeek 旧名与地区后缀、Grok liberated 变体、MiMo 简写、MiniMax 预览名）。
- OpenAI／Anthropic 研究子代理中途失败，两家的官方价改由主代理直接读取官方价格页核对；
  其余发布商由子代理返回并附官方页面原文，主代理复核了关键数值。

---

# Verification

## Tests

- [x] Unit Tests
- [x] Integration Tests（activity 成本／额度估算既有用例）
- [ ] E2E Tests：N/A（未改请求链路）

## Quality Checks

- [x] Format（gofmt／prettier）
- [x] Lint（go vet／staticcheck／eslint）
- [x] Type Check（tsc）
- [x] Test（Go + Vitest）
- [x] Build（Windows production）
- [x] Verify（`task verify`）

## Verification Result

```text
task verify
VERIFY_EXIT=0
format:check              PASS（gofmt 无差异；Prettier 全部通过）
lint                      PASS（go vet／staticcheck 无问题；eslint 0 error，2 个既有 react-refresh warning）
typecheck                PASS（tsc --noEmit）
test                     PASS（go test . ./internal/...；frontend 165 files / 1015 tests）
build                    PASS（windows:build:native，bin/omniproxy.exe）
```

首次 `task verify`（14:27）在 24 个 jsdom worker 下出现一次与本次改动无关的超时：
`accounts-view.test.tsx` 的既有用例超过 5 秒默认超时；单独重跑该文件 14/14 通过，
第二次完整 `task verify` 1015/1015 全部通过。未修改该测试或其超时。

---

# Documentation

- [x] PRD（`docs/product/PRD.md`：额度估算按发布商官方 API 标价与缓存价）
- [ ] Architecture（无组件边界变化）
- [ ] Tech Stack
- [ ] Coding Rules
- [ ] Testing
- [ ] Build
- [x] ADR（`docs/decisions/ADR-032-publisher-official-model-pricing.md`）
- [x] CURRENT（`docs/plans/CURRENT.md`：进行中 → 已完成条目）
- [x] 产品文档（`docs/product/ACTIVITY.md`、`docs/product/SUBSCRIPTION.md`）

---

# Deviations

- 原计划不建模长上下文（只在 ADR 中列为可选项），实际纳入官方已公布的分档并更新既有测试期望；
  原因：官方价格页明确按输入分档，而本机已记录每次请求的输入 Token，不建模会系统性低估大请求成本。
- 原计划只补用户实际使用的型号，实际扩展到内置服务商静态目录与官方价格页可核对的全量型号，
  并加入覆盖守卫；原因：避免下一次新增型号再次静默缺价。
- 原计划不处理退役／弃用型号，实际保留 Anthropic 退役型号官方价，并按 Google 官方弃用路由
  映射到后继型号；原因：历史请求明细仍会读取这些型号，且官方明确按后继型号计费。

---

# Git

## Commit

```text
3175c737 feat(tokenprice): 按模型发布商官方 API 标价估算成本
```

---

# Result

- 模型参考价改为按发布商官方 API 标准按量美元标价计算，同一型号在直连、订阅、River、
  WorkBuddy、HowToFix 等通道使用同一价格；不再按通道报价或换汇。
- 价格表覆盖 OpenAI、Anthropic、Google、DeepSeek、Moonshot、MiniMax、Xiaomi MiMo、Z.AI、
  xAI、StepFun、Alibaba Qwen 共 92 个官方价格条目，条目带发布商、官方 URL 与核对日期。
- 修正缓存读取价（Anthropic／Gemini／DeepSeek／Kimi 等），并支持官方长上下文分档。
- 实际在用型号恢复成本显示：`gemini-4-carbon-high`、`gpt-6.2-sol`、`gemini-4-neon-high`、
  `deepseek-ai/DeepSeek-V4.1-Flash-1017`、`claude-opus-5-5-high` 等均可定价；
  无发布商官方价的型号继续显示 `—`，不会猜价。
- `task verify` EXIT=0（Go 全部包、前端 165 文件／1015 项、Windows production 构建）。

---

# Completed

2026-12-04 14:46（Asia/Singapore）
