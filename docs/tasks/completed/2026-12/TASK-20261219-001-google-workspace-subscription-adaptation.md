# TASK-20261219-001: 适配 Google Workspace 商业套餐（ws-gemini-teams-standard-tier）

## Status

Completed

## Created

2026-12-19 09:16

## Request

用户提供 Google 订阅账号卡片截图：套餐徽章显示原始标识 `ws-gemini-teams-standard-tier`，
账号 `mimanchi@netava.net`（Google / Antigravity），模型列表可读取（15 个），
但「Antigravity 订阅额度」下「Gemini 模型」与「Third-Party Models」都显示
「Google 暂未返回可用额度窗口。」。用户要求适配 Gemini 商业套餐的账号信息，并确认能否
获取到额度等信息。

## Goal

确认 Google Workspace 商业套餐账号在 Antigravity 通道下的真实接口返回；在不猜测、
不伪造数据的前提下，尽可能读取并展示该套餐的账号信息（套餐名称等）与可用额度，
缺失时明确说明。

## Background

当前账号 `auth_plan` 保存 `loadCodeAssist` 的 `paidTier.id`／`currentTier.id`，
前端只映射 `g1-*` 与 `free-tier`，其余原样显示。`retrieveUserQuotaSummary` 对该账号
返回 `Gemini Models` 与 `Third-Party Models` 两组，但 `buckets` 均为空。

## Scope

- 只读探测真实账号的 `loadCodeAssist`、额度相关接口返回（不发送推理请求，不记录/暴露凭据）。
- 根据实测结果适配套餐徽章、账号信息与额度展示/读取。
- 补充契约测试与文档。

## Out of Scope

- 未确认的推断性额度换算或按套餐名伪造窗口。
- 其他任务记录与无关改动。

## Existing Behavior

`ws-gemini-teams-standard-tier` 原样显示；额度分组为空，界面提示 Google 暂未返回可用额度窗口。

## Expected Behavior

- `ws-gemini-teams-standard-tier` 在套餐徽章与账号分区显示官方名称「Gemini Teams Standard」，
  使用独立配色；不进入路由档位偏好列表，不改变档位排序。
- Workspace 套餐额度分组没有数值窗口时展示官方 `description`（说明配额由管理员管理／按量计费），
  不再只显示「Google 暂未返回可用额度窗口」；`Third-Party Models` 映射到第三方模型展示名。
- 不伪造、不推算额度窗口。

---

# Analysis

## 真实上游返回（2026-12-19，只读探测生产 profile 账号 `acct_13a84bb1af22bf7bde46e82e41a78f4a`）

- `loadCodeAssist`（`ideType: ANTIGRAVITY`）返回：
  - `paidTier.id = ws-gemini-teams-standard-tier`、`paidTier.name = Gemini Teams Standard`
  - `isWorkspaceUser = true`、`currentTier.id = free-tier`
  - `cloudaicompanionProject = aicode-consumers`
- `retrieveUserQuotaSummary` 返回 HTTP 200，两个分组均**没有 `buckets`**，但带有官方
  `description`：
  - `Gemini Models`：Gemini 用量由管理员管理的配额扣减，可选按量付费超额，详情联系管理员。
  - `Third-Party Models`：不包含在基础配额内，按量计费，联系管理员开通。
  - 两个主机（`daily-cloudcode-pa.googleapis.com` 与 `cloudcode-pa.googleapis.com`）返回一致；
    不带 `project` 也相同。`metadata` 字段会被 400 拒绝。
- `retrieveUserQuota` 只返回 `tab_*` 预览模型桶，与订阅额度无关。
- `fetchAvailableModels` 在 `entitlement.userTier = ws-...` 时返回 400 INVALID_ARGUMENT，
  现有代码已降级为不带权益请求并成功读取 15 个可选模型。
- 结论：Google 不为 Workspace 商业套餐返回数值额度窗口，额度由组织管理员管理；
  能获取的账号信息是官方套餐名（`Gemini Teams Standard`）与分组说明。不猜测或伪造窗口。

## Related Modules

- `internal/provider/antigravity/quota.go`、`quota_snapshot.go`：保留官方分组 `description`
- `internal/application/googlesubscription`：快照校验/缓存兼容
- `frontend/src/features/google/*`、`frontend/src/features/accounts/subscription-plan-badge.tsx`

## Risks

- 旧快照没有 `description`，必须保持兼容。
- 官方说明按原文展示，不翻译、不推断额度。


---

# Implementation Plan

1. `QuotaGroup` 增加可选 `Description`，解析并校验上游 `description`，快照校验兼容旧数据。
2. 前端额度分组在无窗口时展示官方 `description`，仍无说明时保留「暂未返回可用额度窗口」；
   映射 Workspace 的 `Third-Party Models` 分组名。
3. 套餐徽章与账号分区把 `ws-gemini-teams-standard-tier` 显示为官方名称 `Gemini Teams Standard`，
   不改变路由档位偏好列表与排序规则。
4. 补充 Go/前端契约测试，更新文档，运行 `task verify`。

---

# Progress

- 2026-12-19：建立任务记录；确认本机生产 profile 存在该账号（`ws-gemini-teams-standard-tier`），
  已保存快照显示上游返回两个空 `buckets` 分组。
- 2026-12-19：只读探测真实上游，确认 Workspace 套餐不返回数值额度窗口，仅返回官方套餐名与分组说明。

---

# Implementation Result

## Changes

- `QuotaGroup` 新增可选 `Description`，解析并校验上游 `description`（≤512 字符、无控制字符），
  额度快照校验与持久化兼容旧快照；真实账号 `ReadQuota` 已返回两组官方说明与空窗口。
- 前端额度分组展示官方说明，仍无说明时保留原有缺失提示；`Third-Party Models` 映射到
  第三方模型展示名。
- 套餐徽章与账号分区把 `ws-gemini-teams-standard-tier` 显示为官方 `paidTier.name`
  「Gemini Teams Standard」（violet 配色），不改变路由档位偏好与排序。
- 补充 Go 与前端契约测试，更新绑定与产品文档。

## Files Changed

- `internal/provider/antigravity/quota.go`、`quota_snapshot.go`、`quota_test.go`
- `internal/application/googlesubscription/quota_cache_test.go`
- `frontend/src/features/google/google-quota-model.ts`、`google-quota-values.tsx`、
  `google-subscription-tiers.ts`、`google-subscription-tiers.test.ts`、
  `google-subscription-quota.test.tsx`
- `frontend/src/features/accounts/subscription-plan-badge.tsx`、
  `subscription-plan-badge.test.tsx`
- `frontend/bindings/omniproxy/internal/provider/antigravity/models.ts`
- `docs/product/GOOGLE_SUBSCRIPTION.md`、`docs/product/SUBSCRIPTION.md`

## Technical Notes

- 实测 Workspace 套餐 `retrieveUserQuotaSummary` 只返回分组 `description` 与空 `buckets`；
  `retrieveUserQuota` 仅有 `tab_*` 模型桶，与订阅额度无关。因此不新增额度来源或推算逻辑。
- `fetchAvailableModels` 对 `ws-*` 权益返回 400，现有降级逻辑已能读取 15 个可选模型，本次不改。

---

# Verification

## Tests

- [x] Unit Tests
- [x] Integration Tests
- [x] E2E Tests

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
lint          go vet / staticcheck / eslint 通过
typecheck     tsc --noEmit 通过
test          Go 全包通过；前端 166 files / 1021 tests passed
build         wails3 Windows production 构建通过
```

真实账号只读验证：生产 profile `acct_13a84bb1af22bf7bde46e82e41a78f4a` 经正式
`antigravity.Client.ReadQuota` 返回两组官方 `description` 与空 `buckets`，未发送推理请求。

---

# Documentation

- [x] PRD（`docs/product/GOOGLE_SUBSCRIPTION.md`、`docs/product/SUBSCRIPTION.md`）
- [ ] Architecture
- [x] GOOGLE_SUBSCRIPTION
- [x] CURRENT（归档时更新）

---

# Deviations

None.

---

# Git

## Commit

```text
3b73b9af9 feat(google): adapt workspace subscription info and quota descriptions
```

---

# Result

Google Workspace 商业套餐（`ws-gemini-teams-standard-tier`）的套餐名称与官方额度分组说明
现在可正确显示：徽章显示「Gemini Teams Standard」，额度分组展示 Google 返回的官方说明。
实测确认 Google 不向该套餐返回数值额度窗口，界面不再只显示笼统的缺失提示，也不伪造窗口。

---

# Completed

2026-12-19 09:40
