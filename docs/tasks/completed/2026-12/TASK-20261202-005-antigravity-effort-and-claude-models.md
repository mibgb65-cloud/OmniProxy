# TASK-20261202-005: Antigravity 推理档位识别与 Claude 5.5 模型接入

## Status

Completed

## Created

2026-12-02 18:45（Asia/Singapore）

## Request

> 这个独立模型下的antigravity的客户端的请求无法识别到模型推理强度，我需要你优化一下，可以还是接入原始的那种可以在antigravity中选择推理强度的模式，或者你在omniproxy端进行优化，优化一下模型推理强度的识别，还有，图片上有些未接入的模型需要你接入一下，还是只接入给antigravity用即可

截图中的「上游可选 · 当前网关待接入」列表为 `claude-opus-5-5-high`、`claude-opus-5-5-low`、
`claude-opus-5-5-medium`、`claude-sonnet-5-5-high`。

## Goal

1. Antigravity 桌面端在「模型独立」路由模式下不再收到带服务商名的装饰 ID，恢复原来的模型身份；
   请求的推理档位被正确识别（模型 ID 表达的档位优先于正文里的默认档位）。
2. 截图中的 Claude 5.5 模型（以及同族的其它 Claude／GPT-OSS 型号）接入网关，只通过 Antigravity
   通道发布与调用，不再显示「当前网关待接入」。

## Background

本机只读核对（`D:\OmniPProxy-data\omniproxy.db`）：

- `routing_settings.mode = independent`。
- `request_records` 最近 Antigravity 桌面端请求：`input_model = gemini-4-carbon-high(Google)`、
  `model = gemini-4-carbon-high`、`reasoning_effort = low`、`status_code = 200`。
- `account_models`（Google 订阅）里没有任何 `claude-*` / `gpt-oss-*` 行。

## Scope

- `internal/provider/antigravity`：把第三方型号白名单改为按模型族判断适配能力。
- `internal/application/routing`：Antigravity 通道（桌面端 + CLI）使用 Google 作用域快照且不装饰 ID；
  目录条目携带去装饰后的逻辑模型 ID；关闭状态的判定覆盖两种可见 ID。
- `internal/application/gateway`：档位与家族解析按逻辑模型 ID 判断；Antigravity 桌面端请求使用
  Antigravity 作用域解析与目录；模型 ID 表达的档位优先于正文档位。
- `internal/core/proxy`：Antigravity 桌面端的 `/v1/models` 使用 Antigravity 目录。
- `internal/application/agentconfig`：Antigravity 接入计划使用同一目录。
- 前端不需要改动。

## Out of Scope

- 不改变聚合模式对其它客户端的目录内容（不同服务商同名模型的合并规则不变）。
- 不为其它客户端新增档位选择控件。
- 不把 Claude／GPT-OSS 发布给 Google API Key 账号或其它服务商。

## Existing Behavior

- `supportedModel` 只把 `claude-opus-4-6-thinking`、`claude-sonnet-4-6`、
  `claude-sonnet-4-6-thinking`、`gpt-oss-120b-medium` 四款第三方型号视为可接入；其它
  Claude／GPT-OSS 型号在账号模型列表显示「当前网关待接入」，且 `Models()` 会直接丢弃。
- 独立模式把 Google 订阅模型发布为 `gemini-4-carbon-high(Google)` 这类装饰 ID，Antigravity
  桌面端按该 ID 请求；目录条目没有去装饰后的逻辑 ID，`EffortVariantBaseName` 的兄弟档位确认
  在装饰 ID 上失效，于是正文里的 `reasoning_effort: low` 覆盖了型号表达的 high，记录与实际
  上游档位不一致。
- Antigravity 目录来自全局目录再过滤 google，独立模式下因此带装饰且可能把请求路由到其它服务商。

## Expected Behavior

- Antigravity 桌面端与 CLI 始终看到不带服务商名的模型 ID（聚合模式的原始形态），请求只在该
  Google 通道内解析。
- 当模型 ID 本身是已确认的档位变体（同族 ≥2 个档位）时，请求档位以 ID 为准并写入请求明细；
  正文档位仅在模型是家族名时生效。
- 截图中四款 Claude 5.5 型号同步后出现在「网关支持」区，可由 Antigravity 调用。

---

# Analysis

## Related Modules

- `internal/provider/antigravity/{discovery_models,account_models}.go`
- `internal/core/modelcatalog/model.go`（Entry 增加逻辑 ID）
- `internal/application/routing/{preview,catalog,model_entries,antigravity_cli,published,exposure}.go`
- `internal/application/gateway/{routing,effort_variant,family_variant,model_catalog}.go`
- `internal/core/proxy/models.go`
- `internal/application/agentconfig/{client_entries,plan}.go`

## Risks

- 放宽第三方型号白名单会让官方选择器里出现但网关卡不住能力的型号进入目录；因此仍要求
  `Models()` 只在官方 `agentModelSorts` 明确列出时才收录（现有约束不变）。
- Antigravity 作用域只保留 Google 提供商，若用户同时配置 Google API Key 账号，其模型也会进入
  该目录（与既有的 `AntigravityJSON` 过滤一致）。
- 关闭状态按「全部声明该模型的服务商都被关闭」折算到无装饰目录，可能比单行开关更宽松。

---

# Implementation Plan

1. `supportedModel` 改为模型族判断（gemini／claude／gpt-oss + 字符集），更新相关测试。
2. `catalog.Entry` 增加 `LogicalID`，由路由目录在装饰时写入。
3. 路由快照增加 `decorate` 开关；Antigravity 桌面端与 CLI 共用 Google 作用域快照并关闭装饰；
   新增 `AntigravityCatalog`／`ResolveAntigravity`；关闭判定覆盖装饰与逻辑 ID。
4. 网关家族／档位解析改用逻辑 ID；桌面端请求走 Antigravity 解析与目录；档位以型号为准。
5. `/v1/models` 与 agentconfig 对 Antigravity 使用 Antigravity 目录。
6. 测试、文档、`task verify`，然后按用户要求构建新 Beta。

---

# Progress

- 已创建任务记录，完成本机只读取证与代码分析。
- 2026-12-02 19:05 第三方型号改为按模型族接入；Antigravity 通道改为 Google 作用域、原始 ID；
  档位判断与家族解析改用去装饰的逻辑模型 ID；本地定向测试与全部 `internal/...` 测试通过。
- 2026-12-02 19:10 文档更新，开始完整质量门。

---

# Implementation Result

## Changes

实际完成：

- `provider/antigravity`：`supportedModel` 从四款白名单改为模型族判断（`gemini-*` 保留非对话型号排除，
  `claude-*` 与 `gpt-oss-*` 放行，仍校验字符集）；`Models()` 依旧只收录官方
  `agentModelSorts` 明确列出的第三方型号。截图中的 `claude-opus-5-5-high/-low/-medium`、
  `claude-sonnet-5-5-high` 同步后会进入目录并显示为「网关支持」。
- `core/modelcatalog.Entry` 增加 `LogicalID`，装饰 ID 的去装饰形态随目录一起下发。
- 路由：`snapshot` 增加 `decorate` 开关；新增 `AntigravityCatalog`／`ResolveAntigravity`
  （Google 作用域、原始 ID、可选保留指向 Google 的自定义别名）；Antigravity CLI 复用同一作用域；
  关闭状态对无装饰目录按「全部声明该模型的服务商行都被关闭」折算；升级前保存的
  `模型(服务商)` 会去掉末尾括号继续解析。
- 网关：家族／档位解析全部按 `LogicalID` 判断（`familyVariants`、`siblingEffortLevels`、
  `exactFamilyVariant`、`pickFamilyVariant`、`applyEffortVariant`、`applyFamilyVariant`）；
  Antigravity 桌面端请求改用 `ResolveAntigravity` 与 `AntigravityCatalog`；型号表达的档位
  优先于正文默认档位（`gemini-4-carbon-high` + `reasoning_effort: low` → 记录 `high`）。
- 代理：`/v1/models`（含 `format=antigravity`）对 Antigravity 桌面端使用作用域目录；未实现
  作用域目录的上游退回全局目录。
- `agentconfig`：Antigravity 接入计划使用同一作用域目录，默认模型与客户端看到的列表一致。
- `agentendpoint`：新增 `AntigravityDesktop` 常量，替换散落的字面量。

## Files Changed

主要修改文件：

- `internal/provider/antigravity/{discovery_models,agent_models_test,account_models_test}.go`
- `internal/core/modelcatalog/model.go`
- `internal/application/routing/{antigravity.go(改名),preview,model_entries,published,published_test}.go`
- `internal/application/gateway/{logical_model.go(新增),family_variant,effort_variant,model_catalog,routing}.go`
- `internal/application/gateway/{antigravity_desktop_test.go(新增)}`
- `internal/core/proxy/{models.go,antigravity_client.go,model_catalog_test.go}`
- `internal/application/agentconfig/client_entries.go`
- `internal/core/agentendpoint/agentendpoint.go`
- 文档：`docs/product/{ROUTING,GOOGLE_SUBSCRIPTION}.md`、`docs/architecture/OVERVIEW.md`

## Technical Notes

- 档位来自型号还是正文，取决于目录证据：同族至少两个已知档位后缀才认定型号里的后缀是档位；
  只有一个后缀时保留客户端档位，避免把恰好以 `-high` 结尾的普通型号误判。
- Antigravity 通道是「可见 ID = 逻辑模型」的作用域例外，因为客户端按 ID 识别模型与档位，
  而且该通道只连接 Google 提供商；全局目录仍按用户选择的独立模式发布装饰 ID。
- 旧装饰 ID 的兼容只在 Antigravity 解析入口做一次，不会把装饰重新写回目录。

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

- 定向测试：`internal/application/routing`（Antigravity 作用域不装饰、旧装饰 ID 兼容、
  关闭行折算）、`internal/application/gateway`（`TestAntigravityDesktopCatalogIgnoresDecoration`、
  `TestAntigravityDesktopUsesModelLevelAndClientLevel`）、`internal/core/proxy`
  （`TestAntigravityDesktopCatalogUsesScopedOriginalIDs`）、`internal/provider/antigravity`
  （模型族接入与未知族拒绝）。
- 全部 Go 包与 Vitest `166 passed (166)` / `1016 passed (1016)` 通过；日志
  `.gotmp/verify-20261202-005.log`。
- 未使用真实 Google 账号复放 Claude 5.5 请求；模型同步与实机请求由用户本机验收。

---

# Documentation

- [x] `docs/product/ROUTING.md`（Antigravity 通道例外与匹配顺序）
- [x] `docs/product/GOOGLE_SUBSCRIPTION.md`（按模型族接入、原始 ID、档位优先）
- [x] `docs/architecture/OVERVIEW.md`
- [x] `docs/plans/CURRENT.md`

---

# Deviations

- 原计划同时考虑「合成家族基础模型 + 客户端档位控件」。实际未做：上游只发布档位变体，
  Antigravity 客户端本来就按模型 ID 识别并合并这些档位；恢复原始 ID 即可让它重新提供
  档位选择，合成基础模型反而会让客户端收到上游不存在的型号。已记录在 ROUTING.md。
- Antigravity 作用域保留指向 Google 的自定义别名（CLI 维持不使用全局别名的既有边界）。

---

# Git

## Commit

实现提交见本任务对应 commit（见 `docs/plans/CURRENT.md` 与发布说明）。

---

# Result

独立路由模式下 Antigravity 客户端重新看到原始模型 ID 与推理档位，请求明细按型号记录真实档位；
Claude／GPT-OSS 型号按模型族接入，截图中的 Claude 5.5 型号在下次模型同步后出现在「网关支持」。
聚合模式与其它客户端行为不变。

---

# Completed

2026-12-02 19:10（Asia/Singapore）
