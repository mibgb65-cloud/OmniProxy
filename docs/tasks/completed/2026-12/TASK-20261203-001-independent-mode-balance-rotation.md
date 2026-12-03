# TASK-20261203-001: 独立路由模式下平衡切换失效

## Status

In Progress

## Created

2026-12-03 08:40（Asia/Singapore）

## Request

> 这个平衡切换是不是无效了？

（附账号页截图：三个 ChatGPT/Codex 订阅账号，5h 额度 100%／100%／51%，
周额度 99%／98%／76%；「订阅 → 账号轮换」为「平衡切换」。）

## Goal

让「平衡切换」在**模型独立路由模式**下真正生效：同一服务商的多个订阅账号按剩余额度
平滑轮换，而不是所有请求都落在第一个账号上。

## Background

本机只读核对（`D:\OmniPProxy-data\omniproxy.db` 与日志）：

- `codex_settings.account_rotation_mode = balanced`，`routing_settings.mode = independent`。
- 三个 OpenAI 订阅账号全部启用且 `authenticated`，目录里都有 `gpt-6.2-sol`。
- 2026-11-30／12-01 每天三个账号均衡分布（185/259/223、297/376/319）。
- 从 2026-12-02 11:00 起，除少数小时外全部请求落在 `acct_b0f36`（mibgb65）：
  12-03 当天 415 条请求、415 次尝试，账号全是 `acct_b0f36`；该账号 5h 额度已用到 51%，
  另外两个仍是 100%。
- 用真实数据库副本调用 `routing.ResolvePlan`：

  ```text
  independent  gpt-6.2-sol(OpenAI) → candidates=1   [acct_b0f36…]
  aggregate    gpt-6.2-sol         → candidates=3   [b0f36, bf1bf, bc6d]
  ```

根因：`resolvePlan` 把**客户端可见 ID**（独立模式下带 `(服务商)` 的装饰名）当成
「逻辑模型」交给同池资格判断 `eligible`／`uncataloguedSubscriptionBackup`，而账号目录里
保存的是装饰前的型号名，于是一个都不匹配：除首选账号外的同池账号全部被排除，
`rotateAccounts` 因 `len(candidates) < 2` 直接按原顺序返回，平衡轮换形同关闭。
网关 `evaluate` 内部用的是装饰前的基础名，所以首选账号本身能解析出来——请求成功、
但永远只有那一个账号。

## Scope

- `internal/application/routing/plan.go`：同池资格判断改用装饰前的逻辑型号。
- `internal/application/routing/plan_test.go`：独立模式下装饰 ID 仍返回完整同池候选。
- `internal/application/gateway/account_rotation_test.go`：真实 HTTP 入口在独立模式 +
  平衡切换下按账号轮换（`a,b,a,b`），与既有聚合模式用例并列。
- 文档与任务记录同步。

## Out of Scope

- 不改候选顺序、额度权重与冷却规则本身。
- 不改聚合模式的行为。
- 不追查 2026-12-02 11:00 之前的历史分布（与本次代码缺陷无关，无法从现存记录反推当时的冷却状态）。

## Existing Behavior

独立模式下 `ResolvePlan` 只返回 1 个候选，平衡切换退化成「永远用第一个账号」。

## Expected Behavior

独立模式下装饰 ID 解析出的候选与该服务商的同池账号一致；平衡切换按剩余额度权重轮换，
账号页的额度条随请求分摊下降。

---

# Analysis

## Related Modules

- `internal/application/routing/plan.go`（`resolvePlan`）
- `internal/application/routing/catalog.go`（`eligible`／`targetSupports`）
- `internal/application/routing/published.go`（`resolveDecoratedModel`）
- `internal/application/gateway/account_rotation.go`（`len(candidates) < 2` 早退）

## Risks

- 修复后独立模式会真的在多账号间分摊请求，原先「只用一个账号」的额度消耗历史不再复现：
  这是期望行为，但用户会看到所有账号的额度一起下降。
- 装饰 ID 解析失败（目录里没有该型号）时仍应保持 1 个候选，不能凭空扩大候选池。

---

# Implementation Plan

1. `resolvePlan` 用 `resolveDecoratedModel` 还原逻辑型号后判同池资格。
2. 补路由层与网关层回归测试（独立模式 + 平衡切换）。
3. 更新文档，跑 `task verify`，提交并构建新的本地 Beta。

---

# Progress

- 已创建任务记录并完成根因定位（真库副本复现：独立模式 candidates=1，聚合模式 3）。
- 2026-12-03 08:41 修复 `resolvePlan` 的同池资格口径，两个回归测试在修复前失败
  （`[a a a a]`）、修复后通过；真库副本复算独立模式 `candidates=3`。
- 2026-12-03 08:51 `task verify` EXIT=0（首轮被 staticcheck 拦下 `SA4006`，测试改用
  `_, db := fixture(t)` 后通过）。

---

# Implementation Result

## Changes

实际完成：

- `internal/application/routing/plan.go`：`resolvePlan` 计算同池候选前先用
  `resolveDecoratedModel` 还原装饰前的逻辑型号，`eligible` 与
  `uncataloguedSubscriptionBackup` 都按它判定。独立模式下装饰 ID 也能得到完整同池候选。
- `internal/application/routing/plan_test.go`：新增
  `TestIndependentModeKeepsEverySamePoolCandidate`，独立模式装饰 ID 与聚合模式裸 ID
  都必须返回两个同池候选。
- `internal/application/gateway/account_rotation_test.go`：新增
  `TestBalancedRotationDistributesDecoratedModelsInIndependentMode`，独立模式 + 平衡切换下
  四次真实 HTTP 请求按 `a,b,a,b` 分摊（修复前是 `a,a,a,a`）。
- 文档：`FAILOVER.md` 说明同池资格按装饰前型号判定；`ROUTING.md` 说明独立模式下也能在
  同一服务商的多个账号间轮换。

## Technical Notes

- 网关 `evaluate` 内部一直用装饰前的基础名选首选账号，只有 `resolvePlan` 的备用账号
  分支用了装饰 ID，两者口径不一致才出现「首选能解析、备用全部落选」。
- 修复只影响候选集合，不改顺序、权重、冷却与固定账号语义；装饰 ID 解析失败时仍是
  单候选，不会凭空扩大候选池。

---

# Verification

## Tests

- [x] Unit Tests
- [x] Integration Tests
- [ ] E2E Tests：N/A（真实账号的额度分摊由用户本机观察）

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

- 日志 `.gotmp/verify-20261203-001.log`：格式检查、`go vet`、`staticcheck`、ESLint、类型检查、
  Go 全量、Vitest `165 passed (165)` / `1015 passed (1015)`、Windows 生产构建全部通过。
- 反向验证：还原 `plan.go` 后两个新测试分别报 `candidates=1` 与 `[a a a a]`；恢复修复后通过。
- 真库副本（`VACUUM INTO` 的只读副本，副本已删除）复算：
  `independent gpt-6.2-sol(OpenAI) → candidates=3`，`aggregate gpt-6.2-sol → candidates=3`。

---

# Documentation

- [x] `docs/product/FAILOVER.md`
- [x] `docs/product/ROUTING.md`
- [x] `docs/plans/CURRENT.md`

---

# Deviations

- 原计划只加网关层用例；实际补了路由层用例，因为缺陷就在 `resolvePlan`，网关用例只能从
  行为上间接证明。
- 未追查 2026-12-02 11:00 之前的历史分布：那次偏移发生在独立模式上线（beta.5）之前，
  现存记录不足以证明当时的冷却状态，不写入结论。

---

# Git

## Commit

```text
5d91fb51 fix(routing): keep same-pool candidates for decorated model ids
```

---

# Result

独立路由模式下「平衡切换」恢复生效：装饰 ID 也能解析出该服务商的完整同池候选，
请求按额度权重在账号间分摊。

---

# Completed

2026-12-03 08:56（Asia/Singapore）
