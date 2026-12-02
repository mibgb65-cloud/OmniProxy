# TASK-20261202-011: Antigravity CLI 用量并入常规记录

## Status

In Progress

## Created

2026-12-02 21:20（Asia/Singapore）

## Request

> 这个没必要单独一个记录吧，你直接正常记录到一起就可以了

（附「用量 → Antigravity CLI」独立汇总卡片截图：请求数 20、已上报合计 446,363、
输入 440,643、输出 5,720、命中缓存 371,236、完整用量 15/20。）

## Goal

去掉用量页的「Antigravity CLI」独立累计台账与卡片：`agy` 的请求就按普通请求记账，
出现在请求明细与现有全局／服务商／模型聚合里，不再维护第二份只覆盖 CLI 的汇总。

## Background

- 迁移 `056` 新增 `usage_client_totals`，TASK-20261201-001 用它给 CLI 单独保存一份
  「不随请求明细淘汰」的累计；用量页据此显示独立卡片。
- CLI 请求本来就会写入 `request_records`（`client_id = antigravity-cli`）并计入
  `usage_totals`／`usage_buckets`／`usage_provider_models`。也就是说这张卡片展示的是
  全局用量里已经统计过的子集，属于重复展示。
- 用户明确表示不需要这份单独记录。

## Scope

- 删除 `usage_client_totals` 台账：迁移 `058` 删表，删除 `client_usage.go` 与相关调用。
- 删除用量页的 CLI 独立卡片、前端类型与 i18n 文案。
- 保留：`/agy` 独立接入 Key 与入口、Google 订阅选路、网关页启动 CLI、请求明细里的
  「Antigravity CLI」归属标签（那是单条请求的信息，不是单独记录）。
- 文档与发布说明同步。

## Out of Scope

- 不改 `/agy` 入口、鉴权归属、选路与额度策略。
- 不改请求明细的 Agent 归属规则与其它聚合口径。
- 不回填、不迁移历史 CLI 累计数值（该台账本就是要删掉的）。

## Existing Behavior

用量页在全局 KPI 之外还有一张「Antigravity CLI」卡片，数字来自 `usage_client_totals`；
它在请求明细淘汰后仍不减少，因此与全局聚合可能对不上。

## Expected Behavior

用量页只有常规聚合；CLI 请求按普通请求出现在请求明细（归属仍显示「Antigravity CLI」）
与各类聚合里，随既有的明细保留策略一起增减。

---

# Analysis

## Related Modules

- `migrations/056_client_usage_totals.sql`（历史迁移，保持不动）
- `internal/application/activity/{client_usage.go,client_usage_test.go,observer.go,usage.go,types.go}`
- `internal/application/gateway/accounting_test.go`（测试夹具读了 056）
- `frontend/src/features/activity/{antigravity-cli-usage.tsx,antigravity-cli-usage.test.tsx,usage-view.tsx}`
- `frontend/src/services/activity.ts`、`frontend/bindings/**`（重新生成）

## Risks

- 删表会丢掉历史 CLI 累计；该数据可从请求明细重算（除已被淘汰的部分），符合用户要求。
- 前端沿用生成绑定，必须重新生成而不是手改，否则类型与后端漂移。

---

# Implementation Plan

1. 迁移 `058` 删除 `usage_client_totals`；删掉 Go 侧台账与类型字段。
2. 更新测试夹具与前端（删卡片、删类型引用、重新生成绑定）。
3. 更新文档与发布说明，跑 `task verify`，提交。

---

# Progress

- 已创建任务记录。
- 2026-12-02 21:26 删除台账与卡片，重新生成前端绑定，Go／前端定向测试通过。
- 2026-12-02 21:32 `task verify` EXIT=0（日志 `.gotmp/verify-20261202-011.log`）。

---

# Implementation Result

## Changes

实际完成：

- 迁移 `058_drop_client_usage_totals.sql`：`DROP TABLE IF EXISTS usage_client_totals`。迁移
  `056` 保持原样（迁移只追加、不改历史）。
- `internal/application/activity`：删除 `client_usage.go` 与其测试；`observer.go` 去掉两处
  `addClientUsage` 调用与只为它读取的 `client` 列；`usage.go` 不再组装 CLI 用量；
  `types.go` 的 `UsageInfo` 删除 `antigravityCLI` 字段。`client_id` 仍写入 `request_records`。
- 前端：删除 `antigravity-cli-usage.tsx` 与其测试、`usage-view.tsx` 的渲染、`services/activity.ts`
  的 `ClientUsage` 导出、`activity-*.ts` 的 `activity.agy*` 文案；`task common:generate:bindings`
  重新生成绑定（`ClientUsage` 接口与 `antigravityCLI` 字段消失）。
- 测试：`antigravity_cli_test.go` 改断言「CLI 请求进全局聚合」而不是单独台账；
  `accounting_test.go` 不再加载迁移 056 的建表语句。
- 保留：`/agy` 独立入口与接入 Key、Google 订阅选路、网关页启动 CLI、请求明细的
  「Antigravity CLI」归属标签。

## Technical Notes

- CLI 请求本来就写 `request_records` 并计入 `usage_totals`／`usage_buckets`／
  `usage_provider_models`，所以删掉台账不会让任何一次 CLI 请求从统计里消失；改变的只是
  「按明细淘汰保留的 CLI 专属累计」这一份重复数据。
- 前端类型来自生成绑定，因此必须重新生成而不是手改，否则与后端漂移。

---

# Verification

## Tests

- [x] Unit Tests
- [x] Integration Tests
- [ ] E2E Tests：N/A（真实 `agy` 会话由用户本机验收）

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

- 日志 `.gotmp/verify-20261202-011.log`：格式检查、`go vet`、`staticcheck`、ESLint、类型检查、
  Go 全量、Vitest `165 passed (165)` / `1015 passed (1015)`（删掉 1 个卡片测试文件）、
  Windows 生产构建全部通过。
- 定向：`go test ./internal/application/activity/ ./internal/application/gateway/ -run "Usage|Antigravity|Accounting|Request"`
  通过；`TestAntigravityCLIUsesSubscriptionPoolAndAccountsUsage` 现在断言全局聚合
  （`AllTime.Requests=1`、`TotalTokens=5`）。

---

# Documentation

- [x] `docs/product/ACTIVITY.md`
- [x] `docs/product/GOOGLE_SUBSCRIPTION.md`
- [x] `docs/architecture/OVERVIEW.md`
- [x] `docs/releases/v2.5.2.md`
- [x] `docs/plans/CURRENT.md`

---

# Deviations

- 除了删卡片，还删了 `usage_client_totals` 表本身：只隐藏界面会留下没人读的写入路径和
  一份与全局聚合对不上的数据，等于把问题留在库里。
- 保留请求明细的「Antigravity CLI」归属标签：那是单条请求的信息，不是单独记录。

---

# Git

## Commit

```text
36f02782 refactor(activity): record antigravity cli usage with normal requests
```

---

# Result

用量页不再有「Antigravity CLI」独立卡片：`agy` 的请求按普通请求出现在请求明细与既有聚合里，
`usage_client_totals` 已由迁移 `058` 删除。

---

# Completed

2026-12-02 21:36（Asia/Singapore）
