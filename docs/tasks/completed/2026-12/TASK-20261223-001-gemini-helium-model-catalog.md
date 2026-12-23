# TASK-20261223-001: 适配 Gemini 新模型名（Helium／tiered／Nano Banana 3）

## Status

Completed

## Created

2026-12-23 11:27

## Request

用户反馈：最近 Gemini 似乎更新了模型名字，询问 OmniProxy 是否需要适配，并提到目前使用
时有时候会报错。

## Goal

确认 Google 订阅（Antigravity）目录最近新增的模型名对 OmniProxy 目录发布、档位解析、
用量归并、定价与路由的影响；修复确认的兼容性问题，不猜测上游语义、不伪造价格。

## Background

2026-12-23 生产 profile 的 Google 目录快照（`D:\OmniPProxy-data\omniproxy.db`，只读核对）
比此前文档新增了：

- 新家族 `gemini-helium`：`gemini-helium-low／medium／high／xhigh`，以及
  `gemini-helium-tiered-high／tiered-xhigh`；
- `gemini-4-hydrogen-tiered-high／tiered-xhigh`、`gemini-4-hydrogen-sonar`；
- `gemini-3.8-flash-tiered`、`gemini-nano-banana-3`。

本机 `agy` 二进制内置模型注册表已包含 `gemini-helium` 家族及显示名
`Gemini Helium (High／Low／Medium／XHigh)`，以及 `gemini-nano-banana-3`（与
`lyria-3-clip-preview` 等媒体模型并列），不含 `-tiered-`／`sonar` 条目。

## Scope

- 修复「家族名 + xhigh」在目录同时存在 `…-xhigh` 与 `…-tiered-xhigh` 时解析到
  `-tiered-` 变体的问题（`gemini-helium`、`gemini-4-hydrogen` 等家族均受影响）。
- 排除非对话的图片生成模型 `gemini-nano-banana-3`，不把它作为聊天模型发布。
- 补充对应测试与文档说明。
- 确认新增型号的定价状态与用量归并行为。

## Out of Scope

- 不猜测、不新增 `gemini-helium`／`gemini-nano-banana-3` 的官方价格（未核对官方价格页）。
- 不改动用户账号、额度、代理或路由偏好配置。
- 不处理与模型名无关的上游内容拒绝（见 Analysis 中本机日志结论）。

## Existing Behavior

- `familyVariants` 收集所有以「家族名-」开头的同提供商条目，`exactFamilyVariant` 与
  `pickFamilyVariant` 按后缀匹配；目录里 `gemini-helium-tiered-xhigh` 排在
  `gemini-helium-xhigh` 之前，因此 `gemini-helium` + `xhigh` 会选到 `-tiered-xhigh`。
- `supportedModel` 只按 `image／embedding／tts／audio／robotics／computer-use` 排除
  非对话 Gemini 型号，`gemini-nano-banana-3` 被发布为支持图片输入和工具调用的聊天模型。
- 新增 `gemini-helium-*` 家族按通用档位规则工作：用量统计会归并为
  `gemini-helium`（≥2 个档位后缀）；`gemini-helium-tiered-high／xhigh` 归并为
  `gemini-helium-tiered`；`gemini-helium` 暂无官方价格，成本显示 `—`。

## Expected Behavior

- 客户端发送 `gemini-helium` + `xhigh` 时路由到 `gemini-helium-xhigh`，发送
  `gemini-helium` + `high` 路由到 `gemini-helium-high`；`gemini-helium-tiered` +
  `xhigh` 仍路由到 `gemini-helium-tiered-xhigh`。`gemini-4-hydrogen` + `xhigh` 同理。
- `gemini-nano-banana-3` 不进入 Google 订阅模型目录，也不发布给 Antigravity 客户端。
- `gemini-helium` 在未核对官方价格前保持无价（成本 `—`），不套用同族价格。

---

# Analysis

## 真实目录与客户端对照（2026-12-23，只读）

- 生产目录快照中 Pro 账号 34 个型号、Workspace 账号 28 个（少 Claude 6 个档位变体），
  两边都包含上述新条目；网关 `/v1/models?format=antigravity` 已发布 32 个型号。
- `agy 1.9.x` 内置注册表包含 `gemini-helium` 与四个档位显示名，远程目录解析走
  `http://127.0.0.1:3000/v1/models?format=antigravity`，刷新后 advertised count 由 26 增至 32。
- 今天（2026-12-23 UTC）请求失败全部集中在 `@netava.net` Workspace 账号
  （`access_denied`／`invalid_request`，均发生在 02:57 UTC 之后），6 个 Gmail Pro 账号
  同一模型 `gemini-4-neon-high` 请求全部 200；失败请求为同一份约 500 KB 正文跨账号重试，
  属于上游拒绝，与模型改名无直接关系。用户在 03:10–03:11 UTC 停用 Workspace 账号后恢复。

## Related Modules

- `internal/application/gateway/family_variant.go`、`effort_variant.go`
- `internal/provider/antigravity/discovery_models.go`
- `internal/core/modelcatalog/effort_variants.go`（现有规则已覆盖 Helium 家族）
- `internal/application/activity/model_family.go`（现有规则已覆盖 Helium 家族）
- `internal/core/tokenprice/catalog.go`（新增型号暂无官方价）

## Risks

- 家族变体匹配改动会影响所有 Google 家族（Argon／Carbon／Hydrogen／Helium／3.8 Flash），
  必须保留 `gpt-oss-120b` 等单一档位家族的解析。
- 排除 `nano-banana` 仅按模型 ID 子串判断，需避免误伤未来可能出现的对话型号。

---

# Implementation Plan

1. `family_variant.go`：优先精确匹配 `家族名-档位` 的直接变体，再回退到单一候选。
2. `discovery_models.go`：在非对话 Gemini 型号排除列表加入 `nano-banana`。
3. 补充 gateway 家族变体测试（Helium + tiered 兄弟、Hydrogen）与 Antigravity 目录过滤测试。
4. 更新 `docs/product/GOOGLE_SUBSCRIPTION.md`、`docs/plans/CURRENT.md` 与任务记录，运行 `task verify`。

---

# Progress

- 2026-12-23 11:27：建立任务记录；完成生产目录、客户端二进制、日志与数据库只读分析。
- 2026-12-23 11:30：修复家族档位直接变体匹配、排除 `nano-banana` 非对话模型，补充测试与文档。
- 2026-12-23 11:35：`task verify` 通过（EXIT=0）。

---

# Implementation Result

## Changes

- `family_variant.go`：新增 `directFamilyVariant`，`exactFamilyVariant` 与
  `pickFamilyVariant` 优先匹配逻辑 ID 恰好为 `家族名-档位` 的直接变体，再回退到单一候选；
  `gemini-helium`／`gemini-4-hydrogen` + `xhigh` 不再误选 `…-tiered-xhigh`，
  `gemini-helium-tiered` 家族仍解析到 `gemini-helium-tiered-xhigh`。
- `discovery_models.go`：`supportedModel` 的非对话 Gemini 排除列表加入 `nano-banana`，
  `gemini-nano-banana-3` 不再发布为聊天模型。
- `prices_test.go`：显式锁定 `gemini-helium-high`、`gemini-helium-tiered-xhigh` 保持无价
  （未核对发布商官方价格前不套用同族价格）。
- `docs/product/GOOGLE_SUBSCRIPTION.md`：记录直接变体匹配、Nano Banana 排除与 Helium 定价／归并口径。

## Files Changed

- `internal/application/gateway/family_variant.go`、`family_variant_test.go`
- `internal/provider/antigravity/discovery_models.go`、`agent_models_test.go`
- `internal/core/tokenprice/prices_test.go`
- `docs/product/GOOGLE_SUBSCRIPTION.md`

## Technical Notes

- `gemini-helium-*` 用量统计按现有家族规则自动归并为 `gemini-helium`，
  `gemini-helium-tiered-*` 归并为 `gemini-helium-tiered`，无需改动 `model_family.go`。
- 未找到已核对的 `gemini-helium` 官方价格，成本估算保持 `—`，不新增价格或别名。
- 2026-12-23 请求失败集中在 `@netava.net` Workspace 账号的 `access_denied`／
  `invalid_request`；同模型在 Gmail Pro 账号上正常返回 200，与模型改名无直接关系。

---

# Verification

## Tests

- [x] Unit Tests
- [ ] Integration Tests
- [ ] E2E Tests

## Quality Checks

- [x] Format
- [x] Lint
- [x] Type Check
- [x] Test
- [x] Build
- [x] Verify

## Verification Result

```text
task verify
PASS (EXIT=0)
format:check  gofmt / prettier 通过
lint          go vet / staticcheck / eslint 通过（2 条既有 react-refresh warning）
typecheck     tsc --noEmit 通过
test          Go 全包通过；前端 166 files / 1021 tests passed
build         wails3 Windows production 构建通过
```

定向测试：`go test ./internal/application/gateway -run 'TestRequestedFamilyVariant|...'`
与 `go test ./internal/provider/antigravity -run 'TestSupportedModelFamiliesAndCharset'`
以及 `go test ./internal/core/tokenprice` 均通过。

---

# Documentation

- [x] PRD（`docs/product/GOOGLE_SUBSCRIPTION.md`）
- [ ] Architecture
- [ ] Tech Stack
- [ ] Coding Rules
- [ ] Testing
- [ ] Build
- [ ] ADR
- [x] CURRENT

---

# Deviations

None.

---

# Git

## Commit

```text
63589693f fix(google): adapt gemini helium catalog and skip nano-banana
```

---

# Result

新增 Gemini 模型名已确认并完成必要适配：家族名 + `xhigh` 正确落到直接变体，
`gemini-nano-banana-3` 不再作为聊天模型发布；`gemini-helium-*` 的目录发布、用量归并
与无价展示沿用现有通用规则，未猜测官方价格。

---

# Completed

2026-12-23 11:35
