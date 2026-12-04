# TASK-20261204-003: 用量页按模型显示成本估算

## Status

Completed

## Created

2026-12-04 20:25（Asia/Singapore）

## Request

用户询问：用量页面是不是也可以显示每个模型花了多少钱？

承接 [TASK-20261204-001](../completed/2026-12/TASK-20261204-001-official-model-pricing.md)
（模型参考价改为发布商官方 API 标价）与 [TASK-20261204-002](../completed/2026-12/TASK-20261204-002-build-local-v2.5.2-beta.11.md)
（Beta.11 本地构建）。

## Goal

在用量页「按提供商与模型」表新增成本估算列，让用户看到每个模型累计折算的美元金额；
沿用发布商官方 API 标价与既有估算口径，明确标注不是账单。

## Background

- 累计用量表 `usage_provider_models` 只有请求数、完整用量数、输入／输出 Token，
  **没有缓存读取量和逐请求长上下文分档**；请求明细表只保留最近 10000 条
  （本机实测覆盖 2026-12-02～04，而累计用量覆盖 2026-10-18～12-04、109,143 条请求）。
- 因此历史累计无法逐请求重算成本。可用做法：用留存明细中每个模型的「实际折算费率」
  （逐请求按官方价计算时缓存命中与长上下文分档已经反映在费率里）乘以累计 Token，
  外推到累计成本；没有留存样本的模型用同提供商／全局的留存缓存命中比例折算官方价。
- 该金额与请求明细成本同源（`internal/core/tokenprice`），但属于**外推估算**，不是账单。

## Scope

- 后端：新增留存明细费率索引与外推估算；`ProviderModel` 增加成本字段；
  「按提供商与模型」读取时计算成本（含家族归并后的合计）。
- 前端：用量页「按提供商与模型」表新增「成本」列，复用现有成本格式化与提示语义；
  更新中英文说明，明确估算口径与未知显示 `—`。
- 测试：Go 回归（已知缓存费率、无留存样本回退、无官方价显示未知、家族归并合计）；
  前端表格成本列（单值、未知、合并行）。
- 文档：`docs/product/ACTIVITY.md`、任务记录、CURRENT。

## Out of Scope

- 不新增数据库迁移、不改写入路径、不回填历史缓存明细。
- 不把成本写入累计表（仍按当前官方价表在读取时估算，与请求明细一致）。
- 不在模型占比／每日趋势等其他卡片新增成本维度。
- 不按请求明细重算累计成本（留存明细覆盖不足）；不伪造官方账单金额。

## Existing Behavior

- 用量页「按提供商与模型」只有输入／输出／合计 Token 与请求数。
- 请求明细与额度美元估算有成本，但累计用量页没有金额。

## Expected Behavior

- 每个提供商／模型行显示累计成本估算；推理档位变体归并后合计。
- 金额按发布商官方 API 标价与累计 Token 估算，缓存与长上下文按近期留存明细的折算比例外推；
  无官方价的模型显示 `—`。
- 悬停／说明文字写明这是估算，不是账单，且历史明细缺失会带来偏差。

---

# Analysis

## Related Modules

- `internal/core/tokenprice`：官方价与单价查询（新增导出单价方法）。
- `internal/application/activity`：`provider_models.go`、`usage.go`、`types.go`、
  `request_records` 读取。
- `frontend/src/features/activity/provider-model-usage.tsx`、`activity-format.ts`、
  i18n `activity.providerModelsHint`。
- Wails 绑定 `frontend/bindings/omniproxy/internal/application/activity/models.ts`。

## Risks

- 外推比例来自留存明细，明细窗口短或流量结构变化时会产生偏差；必须在界面说明。
- 无法从累计表还原长上下文；无留存样本的模型按标准档回退，可能略低。
- 每次读取要多扫一遍留存明细（≤10000 行）；用量页 5 秒轮询，需要控制开销并只查必要列。
- 模型家族归并后金额要按变体合计，不能只取第一行。

---

# Implementation Plan

1. `tokenprice.Price` 导出按输入总量选档的单价方法，供费率索引复用。
2. 新增 activity 成本估算：从留存请求明细计算每模型实际折算费率、提供商／全局缓存比例；
   按累计 Token 外推单模型成本。
3. `ProviderModel` 返回 `costMin`／`costMax`／`costKnown`，家庭归并时求和并传播未知。
4. 前端表格新增成本列与说明，补 Go／前端测试。
5. 生成绑定、更新文档，运行 `task verify`，提交并归档。

---

# Progress

- 已创建任务记录；只读核对本机数据：留存明细 10000 条仅覆盖 12-02～04，而累计用量覆盖
  10-18～12-04（109,143 请求），确认必须用留存费率外推而不是逐请求重算。
- 2026-12-04 20:33 后端完成：留存费率索引、提供商缓存比例与同阈值长上下文占比回退、
  `ProviderModel` 成本字段、家族归并合计与 Go 回归测试。
- 2026-12-04 20:40 前端完成：表格新增成本列与说明、绑定重新生成、前端回归测试；
  更新 ACTIVITY／PRD 文档。用本机数据副本核对：累计成本合计约 $7,746（API 等值估算）。

---

# Implementation Result

## Changes

- 用量页「按提供商与模型」新增「成本」列：显示每个模型累计折算的美元估算。
- 后端 `internal/application/activity/model_cost.go`：
  - 从留存请求明细（按时间倒序最多 20000 条）计算每个模型的实际折算费率
    （逐请求按官方价计费，缓存命中与长上下文分档已反映在费率里）。
  - 没有留存样本的模型：按同提供商（无则全局）的缓存命中比例折算官方标准价；
    对官方有长上下文分档的型号，再用同提供商同阈值的留存 Token 占比折算长上下文部分。
  - `ProviderModel` 返回 `costMin`／`costMax`／`costKnown`；推理档位变体归并后成本求和，
    无 Token 的行不参与成本判定（避免空行把已定价家族标成未知）。
- 前端 `ProviderModelUsageView` 增加成本列，复用 `formatCost`（未知显示 `—`），
  并在卡片标题下增加估算口径说明；重新生成 Wails TypeScript 绑定。
- 用本机数据副本只读核对：累计已知成本合计约 `$7,746`（API 等值估算），
  例如 Gemini 4 Carbon ≈ `$4,111`、GPT-6.1 Sol ≈ `$979`、GPT-6.2 Sol ≈ `$430`、
  River DeepSeek V4.1 Flash ≈ `$75`；无官方价型号（如 `gemini-4-hydrogen-sonar`）显示 `—`。

## Files Changed

- `internal/application/activity/model_cost.go`（新增）、`model_cost_test.go`（新增）、
  `provider_models.go`、`model_family.go`
- `internal/core/tokenprice/prices.go`（导出 `UnitRates`）
- `frontend/src/features/activity/provider-model-usage.tsx`、对应测试、
  `frontend/src/i18n/locales/activity-{zh,en}.ts`
- `frontend/bindings/omniproxy/internal/application/activity/models.ts`
- `docs/product/ACTIVITY.md`、`docs/product/PRD.md`、`docs/plans/CURRENT.md`

## Technical Notes

- 不新增迁移：累计表无法回填历史缓存与逐请求长上下文，新增列也只能覆盖写入后的数据；
  读取时外推可以让全部历史立即有值，且与请求明细使用同一官方价表。
- 费率样本限制 20000 条并按时间倒序，避免保留上限调到 100 万时每次轮询全表扫描。
- 估算与请求明细、额度美元估算同源（`internal/core/tokenprice`），并明确不是账单。

---

# Verification

## Tests

- [x] Unit Tests：`go test ./internal/core/tokenprice ./internal/application/activity`
  （新增 5 项成本估算用例；tokenprice 全部通过）
- [x] Integration Tests：`Usage()` 全链路（留存明细 → 费率 → 累计成本 → 家族归并）
- [x] Frontend Tests：`provider-model-usage.test.tsx`（成本列、未知占位、归并行）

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
VERIFY_EXIT=0
format:check              PASS（gofmt 无差异；Prettier 全部通过）
lint                      PASS（go vet／staticcheck；eslint 0 error，2 个既有 warning）
typecheck                PASS（tsc --noEmit）
test                     PASS（Go 全部包；frontend 165 files / 1015 tests）
build                    PASS（windows:build:native）
```

另用本机数据库只读副本运行 `Usage()` 核对真实输出与性能，确认金额方向与已知缓存比例一致。

---

# Documentation

- [x] `docs/product/ACTIVITY.md`（按提供商与模型的成本估算口径）
- [x] `docs/product/PRD.md`（用量页模型成本估算）
- [x] `docs/plans/CURRENT.md`

---

# Deviations

- 最初考虑新增迁移，在累计表保存缓存 Token 与长上下文分档；但本机留存明细只覆盖 109,143 条
  请求中的最后 10,000 条（约 9%），历史无法回填，新增列只能让新数据更准，故改为读取时外推。
- 外推最初只按提供商缓存比例回退，本机核对发现 GPT-6.1 Sol 没有留存样本而累计 4.07B 输入 Token，
  仅按短上下文档会明显低估；因此补充「同提供商同阈值长上下文 Token 占比」回退。

---

# Git

## Commit

```text
2cf02e2d feat(activity): 用量页按模型显示成本估算
```

---

# Result

用量页「按提供商与模型」现在会显示每个模型的累计成本估算；金额按发布商官方 API 标价与
累计 Token 外推，缓存与长上下文按近期留存明细折算，无官方价显示 `—`，并明确标注不是账单。

---

# Completed

2026-12-04 20:52（Asia/Singapore）
