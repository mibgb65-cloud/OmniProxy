# TASK-20261202-003: Routing Modes And Model Exposure

## Status

Completed

## Created

2026-12-02 15:30

## Request

> 我现在需要新增功能和进行一些优化：
> 1. 路由模式需要改为两种：第一种为模型聚合模式，这个模式下，不同服务商的同名模型会自动聚合为一个模型，由网关自动切换；第二种为模型独立模式，这个模式下，如果有同名模型，需要将模型服务商的名字加入到（）中，例如：deepseek-v4.1-flash(WorkBuddy CN)
> 2. 模型路由界面可以选择是否开启一些模型，可以全局控制客户端是否能接入的模型。
> 你看看该怎么修改

补充确认（用户回答）：

- 关闭模型 = 从客户端模型列表隐藏 **并且** 网关拒绝调用（返回明确的 `model_disabled`）。
- 独立模式下 **所有** 模型都带服务商名（不只同名冲突时），例如 `deepseek-v4.1-flash(WorkBuddy CN)`。
- 模型开关只作用于「默认映射」中的客户端可见模型 ID；自定义别名仍由各自的启停开关控制。

## Goal

1. 路由页存在两种全局路由模式：聚合（默认，现有行为）与独立（每个服务商一份模型，客户端可见 ID 带服务商名）。
2. 默认映射每个模型行可关闭；关闭后不出现在 `/v1/models`、受管客户端目录与模型目录中，网关直接调用返回稳定错误码。
3. 现有聚合模式行为与已有配置不受影响（默认值仍为聚合）。

## Scope

- 迁移 057：`routing_settings`（模式单例）与 `model_exposure`（被关闭的客户端可见模型 ID）。
- `internal/core/routing`：模型名边界扩展到可容纳 `(服务商)` 装饰。
- `internal/application/routing`：模式读写、开关读写、客户端可见模型投影（生成 / 解析 / 过滤）。
- `internal/application/gateway`：装饰 ID 路由到固定服务商；关闭模型返回 `model_disabled`；独立模式下裸模型名返回 `model_provider_required`。
- Wails 绑定与前端（路由页模式选择、每行开关、i18n、测试）。
- 文档：PRD、ROUTING.md、OVERVIEW.md、ADR-031、CURRENT.md。

## Out of Scope

- 不改服务商内部的账号调度、额度、冷却与失败重试策略。
- 不为独立模式引入「同一上游模型的多服务商前缀别名」（如 `p/`）等其他命名方案。
- 不改自定义规则（别名）语义，不因关闭默认映射而阻断显式别名。
- 不新增第三方依赖。

## Existing Behavior

- `originalModels` 只产出逻辑模型 ID（同名模型合并成一个 ID），`DefaultRoutes` 按该 ID 列出可用服务商与优先级。
- 网关对裸模型名按服务商优先级在多个服务商之间选择账号；不存在"客户端可见 ID 携带服务商"的概念。
- `/v1/models`、Codex/Antigravity/Claude 目录等全部由 `routing.Catalog` 派生，没有全局开关。
- `routing.ValidModel` 只允许 ASCII 字母数字与 `-_.:/`，所以带括号和空格的模型名目前会被拒绝。

## Expected Behavior

- 聚合模式（默认）：行为与今天一致；`/v1/models` 与客户端目录只有逻辑模型 ID。
- 独立模式：每个（服务商，模型）一行，客户端可见 ID 为 `逻辑模型(服务商名)`；裸模型 ID 不再发布也不再可路由。
- 两种模式下「关闭」的模型：不发布、网关返回 `model_disabled`（HTTP 403），默认映射仍显示该行并可重新开启。
- 模式与开关修改后即时生效，并刷新受管客户端目录。

---

# Analysis

## Related Modules

- `internal/application/routing`：`snapshot`、`preview.evaluate`、`default_routes`、`model_entries`、`catalog`、`preferences`。
- `internal/core/routing`：`ValidModel`。
- `internal/core/modelcatalog`：`Normalize` / `ClaudeEntries` 复用 `ValidModel`。
- `internal/application/gateway`：`RouteRequest` 错误映射。
- `internal/transport/wails`：新增绑定。
- `frontend/src/features/routing`、`frontend/src/services/routing.ts`、i18n。

## Dependencies

- 现有 SQLite 迁移（057）与既有 `Service`（DB + provider/account reader）。
- 无新增 Go / npm 依赖。

## Risks

- `ValidModel` 放宽会影响上游模型发现与别名校验：只增加空格、半角括号与非 ASCII 字母数字，仍保持 128 字节上限、拒绝控制字符与首尾空格。
- 客户端可见 ID 变化会使用户已保存的客户端默认模型在切换模式后失效：切换模式属显式操作，且目录会刷新；错误码明确提示。
- 独立模式行数按（服务商 × 模型）增长：仅在启用且声明该模型的服务商上生成，受现有 1000 模型上限约束。

---

# Implementation Plan

1. 迁移 057：`routing_settings(id=1, mode)`、`model_exposure(model PRIMARY KEY, created_at, updated_at)`。
2. `core/routing`：`MaxModelLength`、扩展 `ValidModel`（空格、`(`、`)`、非 ASCII 字母数字），更新边界测试。
3. `routing`：`Mode` 类型与 `GetMode`/`SetMode`；`disabledModels`/`SetModelEnabled`；`snapshot` 增加 `mode`、`disabled`。
4. `routing`：`published.go` 实现服务商标签清洗、装饰 ID 生成、装饰 ID 解析（后缀匹配 + 最长标签优先）、独立模式候选服务商。
5. `routing`：`originalModels` 按模式产出客户端可见 ID；`evaluate` 处理固定服务商、`model_disabled`、`model_provider_required`，`Preview` 增加 `locked`。
6. `routing`：`DefaultRoutes` 增加 `enabled`/`locked`，关闭的模型仍显示；`catalogEntries`/`Models` 按模式与开关过滤，并让装饰条目以 ID 作显示名。
7. `gateway`：`RouteRequest` 把 `model_disabled` 映射为 403、`model_provider_required` 映射为 400。
8. Wails：`RoutingMode`/`SetRoutingMode`/`SetModelEnabled`，成功后刷新受管客户端目录。
9. 前端：`services/routing.ts` 新函数、`use-routing` 查询与 mutation、默认映射页模式选择与行开关、i18n（zh/en）、现有测试 mock 更新与新测试。
10. 文档与 Task Record 回填；`task verify`。

---

# Progress

- 2026-12-02 15:30 记录需求，确认三项交互口径，完成代码分析。
- 2026-12-02 15:35 迁移 057、模式／开关服务、客户端可见模型投影（生成／解析／过滤）落地；网关新增两个稳定错误码。
- 2026-12-02 15:45 前端模式选择与行开关完成，路由与网关的定向测试通过；放宽 `ValidModel` 后修正 6 个 provider／catalog 测试的“非法模型 ID”样例。
- 2026-12-02 15:55 文档（ADR-031、ROUTING、PRD、OVERVIEW、CURRENT）更新，开始完整质量门。

---

# Implementation Result

## Changes

实际完成：

- 迁移 057：`routing_settings`（单例模式，默认 `aggregate`）与 `model_exposure`（只保存被关闭的客户端可见模型 ID，上限 1000）。
- 路由模式：`routing.Service.GetMode`／`SetMode`；`snapshot` 携带模式与关闭集合；`SetMode`/`SetModelEnabled` 由 Wails 暴露并在成功后刷新受管客户端目录。
- 客户端可见模型投影：`published.go` 生成聚合模式的逻辑模型 ID 或独立模式的 `模型(服务商名)`，清洗服务商显示名（括号折叠为空格）、处理同名服务商（退回提供商 ID 并对称解析）、遵守 128 字节上限。
- 解析：独立模式按完整 `(标签)` 后缀还原逻辑模型与固定服务商（更长标签优先、同长度取较小提供商 ID，再退回提供商 ID 后缀）；裸模型名返回 `model_provider_required`；关闭的模型返回 `model_disabled`。
- 目录与界面：`Catalog`／`Models`／`AvailableModels`／`DefaultRoutes` 共用同一发布集合；`DefaultRoute` 增加 `enabled`（仍返回关闭行）与 `locked`（服务商由模式固定）；关闭模型同时从 `/v1/models`、Codex／Antigravity／Claude 目录中消失。
- 网关：`model_disabled` → HTTP 403，`model_provider_required` → HTTP 400，均不再进入别名／档位变体回退。
- 模型名边界：`core/routing.ValidModel` 增加空格、半角括号与非 ASCII 字母数字，仍为 128 字节、拒绝控制字符／其它标点／首尾空格。
- 前端：默认映射页顶部「路由模式」选择（含两种模式说明与保存失败提示）、每行开关（关闭行仍显示并标注「已关闭」）、`locked` 行隐藏服务商优先级设置；zh/en 文案；新增与更新的 Vitest 用例。

## Files Changed

主要修改文件：

- `migrations/057_routing_mode_and_model_exposure.sql`（新增）
- `internal/core/routing/model.go`、`internal/core/routing/routing_test.go`
- `internal/application/routing/published.go`、`mode.go`、`exposure.go`（新增）
- `internal/application/routing/preview.go`、`default_routes.go`、`default_types.go`、`model_entries.go`、`catalog.go`、`types.go`
- `internal/application/routing/published_test.go`（新增）
- `internal/application/gateway/routing.go`、`model_exposure_test.go`（新增）、`routing_test.go`、`provider_preferences_test.go`
- `internal/transport/wails/routing_mode.go`（新增）
- `frontend/src/services/routing.ts`、`frontend/src/features/routing/{use-routing.ts,default-model-routes.tsx,default-model-route-row.tsx,default-provider-routes.tsx,routing-mode-select.tsx,routing-errors.ts,default-model-routes.test.tsx,各测试 mock}`
- `frontend/src/i18n/locales/{routing-defaults,routing}-{zh,en}.ts`
- `frontend/bindings/**`（`wails3 generate bindings` 重新生成）
- 文档：`docs/decisions/ADR-031-client-visible-model-identity-and-exposure.md`、`docs/product/ROUTING.md`、`docs/product/PRD.md`、`docs/architecture/OVERVIEW.md`、`docs/plans/CURRENT.md`

## Technical Notes

- 客户端可见模型 ID 是唯一身份：权限、开关、诊断都用它做键，因此两种模式的关闭状态天然互不影响。
- 独立模式不重建整张发布表解析请求：只按服务商列表与目录声明做后缀比较。
- 服务商标签清洗保证 `(…)` 只有一层，避免显示名自带括号时产生歧义；同名服务商在生成与解析两侧使用同一规则。
- 独立模式下推理档位变体按各自 ID 发布（不做档位折叠），聚合模式的折叠行为不变。

---

# Verification

## Tests

- [x] Unit Tests
- [x] Integration Tests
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
EXIT=0
```

- Go：`go test . ./internal/...` 全部通过（gateway 95s、agentconfig 89s、routing 30s 等）。
  新增 `internal/application/routing/published_test.go`（模式持久化、独立模式装饰与解析、
  服务商名清洗与同名退避、关闭模型隐藏与拒绝、按行开关）与
  `internal/application/gateway/model_exposure_test.go`（403 `model_disabled`／400 `model_provider_required`）。
- 前端：Vitest `166 passed (166)` / `1016 passed (1016)`，含默认映射页新增的 4 项（模式切换、
  关闭与重新开启、已关闭行标注、独立模式固定服务商）。
- `task verify` 依次通过 format:check（gofmt／Prettier）、lint（go vet、staticcheck、eslint）、
  typecheck、test、Windows production build（`bin/omniproxy.exe`，含 `wails3 generate bindings`）。
- 日志：`.gotmp/verify-20261202-003.log`。
- 未执行桌面端窗口内的实机目视检查；未使用真实账号验证独立模式下的上游调用。

---

# Documentation

- [x] PRD（路由模式与模型开关两条核心特性）
- [x] Architecture（OVERVIEW 顶部说明投影与开关）
- [ ] Tech Stack
- [ ] Coding Rules
- [ ] Testing
- [ ] Build
- [x] ADR（ADR-031）
- [x] CURRENT

---

# Deviations

- 原计划：独立模式只在同名冲突时加服务商名。**实际**：用户确认改为所有模型都带服务商名。
  改变原因：用户明确选择「全部加服务商名」，这样模型名也不会因为增删其他服务商而改变。
- 原计划未包含推理档位折叠的处理。**实际**：独立模式下档位变体按各自模型 ID 发布，
  不做「一行模型 + 档位控件」折叠；聚合模式行为不变。原因：折叠按显示名匹配，
  装饰后的显示名无法参与折叠；强行改造会触碰既有 Google 档位链路，超出本次范围。
  已写入 `ROUTING.md` 与 ADR-031 的已知限制。
- 模型名边界放宽后，6 个 provider／modelcatalog 测试里用「带空格的模型 ID」表示非法的样例
  改为 `bad!id` 一类真正非法的字符，避免把放宽后的合法输入误当成回归。

---

# Git

## Commit

Implementation commit: `9e9d2ec3 feat(routing): add aggregate/independent modes and global model switches`
（本 Task Record 的最终状态随后单独提交，避免在记录里写入自身哈希。）

---

# Result

路由页现在可在「模型聚合」与「模型独立」之间切换：聚合保持既有同名合并与服务商自动切换，
独立让每个服务商的模型各成一行、以 `模型(服务商名)` 发布，并由 ID 固定服务商。
默认映射每行新增全局开关：关闭后模型从 `/v1/models` 与全部受管客户端目录消失，
网关直接调用返回 `model_disabled`(403)；关闭的行仍显示并可重新开启。
迁移 057 为纯追加，默认仍为聚合模式与全部开启，既有用户行为不变。

---

# Completed

2026-12-02 15:58
