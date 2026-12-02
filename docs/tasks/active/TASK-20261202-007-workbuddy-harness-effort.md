# TASK-20261202-007: WorkBuddy 模型在 Harness 中没有思考等级

## Status

Completed

## Created

2026-12-02 19:35（Asia/Singapore）

## Request

> workbuddy的模型没有获取到思考等级呢？

## Goal

让 DeepSeek Harness（Web／Desktop）里由 WorkBuddy AI／WorkBuddy 国内版提供的模型按目录已确认的
档位显示 Effort 菜单，并发送对应的 `reasoning_effort`；未声明档位的模型保持没有该菜单。

## Background

本机只读核对（`D:\OmniPProxy-data\omniproxy.db`）：

- WorkBuddy 两个构建的目录元数据里已有 `reasoningEfforts`，例如
  `deepseek-v4.1-flash` = `low/high/max`、`kimi-k3` = `low/medium/high/max`。
- 最近 DSH 请求：`input_model = deepseek-v4.1-flash(WorkBuddy AI)`，`reasoning_effort` 为空。
- `internal/application/agentconfig/harness_effort.go` 的 `harnessReasoningEfforts`
  只对 `ProviderKind == "river"` 输出映射，其它提供商一律写 `reasoningEfforts: false`，
  Harness 因此不显示 Effort 菜单。

## Scope

- `harnessReasoningEfforts` 增加 WorkBuddy 两个 kind（仍按目录已确认枚举输出，单档位不输出）。
- 档位候选增加 `xhigh`（WorkBuddy 的 `gpt-6.1-sol` 等模型已声明该档）。
- `thinkingFormat: deepseek` 仍只用于 River（WorkBuddy 走 OpenAI 兼容 Chat，不需要该兼容开关）。
- 测试与文档更新。

## Out of Scope

- 不改 WorkBuddy 目录解析（档位已正确）。
- 不改 Claude Code／Claude Desktop 的档位推断规则。
- 不新增档位映射或把 `none` 暴露给 WorkBuddy（目录本来就已去掉 `none`）。

## Existing Behavior

Harness 的 Effort 菜单只对 River 模型出现；WorkBuddy 模型写 `reasoningEfforts: false`，
即使目录里有档位枚举。DSH 因此不能选择思考等级，请求也不带 `reasoning_effort`。

## Expected Behavior

WorkBuddy 模型在 Harness 中出现 Effort 菜单，档位与目录一致（例如 `deepseek-v4.1-flash`
为 low／high／max），选择后请求携带对应 `reasoning_effort`；只声明一个档位或没有档位的模型
仍然不显示该菜单。

---

# Analysis

## Related Modules

- `internal/application/agentconfig/harness_effort.go`
- `internal/application/agentconfig/harness_effort_test.go`
- `docs/product/LOCAL_AGENTS.md`、`docs/product/WORKBUDDY.md`

## Risks

- 上游是否接受 `reasoning_effort` 只有社区插件的实测口径（TASK-20261117-004 已记录该假设），
  没有本项目真实账号复放；若上游拒绝，用户会看到上游错误，届时按真实反馈收窄。
- 增加 `xhigh` 会让 River 中也声明 xhigh 的模型多一个菜单项，属于已有枚举的如实发布。

---

# Implementation Plan

1. 放宽 `harnessReasoningEfforts` 到 WorkBuddy 两个 kind，档位候选加入 `xhigh`。
2. 更新测试：WorkBuddy 有档位时输出映射、无档位/单档位时不输出、thinkingFormat 仍不写。
3. 更新文档与任务记录，跑 `task verify`，随后构建新的本地 Beta。

---

# Progress

- 已创建任务记录并完成本机只读核对。
- 2026-12-02 19:42 放宽 Harness 档位提供商范围并加入 `xhigh`，测试与文档更新；`task verify` EXIT=0。

---

# Implementation Result

## Changes

实际完成：

- `harnessReasoningEfforts` 增加 WorkBuddy AI 与 WorkBuddy 国内版两个 kind：Harness 按账号
  `/v3/config` 的已确认档位输出 `reasoningEfforts` 映射，选择后发送对应的 `reasoning_effort`。
- 档位候选增加 `xhigh`（WorkBuddy 的 `gpt-6.1-sol` 等模型已声明该档），仍只发布目录里
  确实存在的档位；单档位模型继续不显示 Effort 菜单。
- `off → none` 与 `compat.thinkingFormat: deepseek` 保持 River 专属：WorkBuddy 走 OpenAI 兼容
  Chat，不需要该开关，也不伪造关闭档位。
- 文档：`docs/product/LOCAL_AGENTS.md` 的 Harness 推理强度一节与 `docs/product/WORKBUDDY.md`
  的协议边界表注明 WorkBuddy 档位与 DSH 菜单的关系。

## Technical Notes

- 档位声明来自目录元数据，网关不编造未知档位；`reasoning_effort` 由 Chat 正文原样透传，
  与 TASK-20261117-004 记录的社区插件口径一致。
- 用户 DSH 里已有的 `deepseek-v4.1-flash(WorkBuddy AI)` 条目需要 OmniProxy 重新应用一次
  Harness 接入（或等待自动目录刷新）才会写入 `reasoningEfforts`。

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

- 新增 `TestHarnessReasoningEffortsCoverWorkBuddy`：两个 WorkBuddy kind 的档位、`xhigh`、
  单档位不声明、无 `off`／无 `thinkingFormat`；既有 River 与配置形状测试保持通过。
- 全部 Go 包与 Vitest `166 passed (166)` / `1016 passed (1016)`；日志 `.gotmp/verify-20261202-007.log`。
- 未用真实 WorkBuddy 账号复放带 `reasoning_effort` 的请求；上游是否接受该字段沿用社区插件口径。

---

# Documentation

- [x] `docs/product/LOCAL_AGENTS.md`
- [x] `docs/product/WORKBUDDY.md`
- [x] `docs/plans/CURRENT.md`

---

# Deviations

- 原计划只放宽提供商范围；实际同时把 `xhigh` 加入 Harness 档位候选，否则 WorkBuddy 已声明的
  该档位会被丢弃（River 中声明 xhigh 的模型也会如实多出该项）。

---

# Git

## Commit

见本次修复对应的 commit 与后续 Beta 构建记录。

---

# Result

WorkBuddy 模型在 DeepSeek Harness 的模型菜单中出现 Effort 菜单，档位与账号目录一致；
未声明档位的模型保持原状。

---

# Completed

2026-12-02 19:45（Asia/Singapore）
