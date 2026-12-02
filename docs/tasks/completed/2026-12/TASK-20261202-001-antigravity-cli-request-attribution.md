# TASK-20261202-001: Antigravity CLI 请求被记成桌面端

## Status

Completed

## Created

2026-12-02 14:20（Asia/Singapore）

## Request

用户实测：`agy` 已经自动通过 OmniProxy 走 Google 订阅池（不需要从网关页启动），
但「请求明细」的 Agent 列仍显示「Antigravity 桌面端」，没有记录成 CLI；要求优化归属。

## Goal

`agy` 的请求在请求明细与 CLI 用量中按 CLI 归属，桌面端请求保持桌面端归属，
两者共用同一个接入 Key 时也能区分。

## Background

- 实测 `agy 1.5.21` 会读取桌面端的用户级配置
  （`~/.gemini/config/config.json` 的 `gateway` 与 `models.listSource`），
  因此它带着桌面端的接入 Key、以 `/v1/chat/completions`（无 `/agy` 前缀）访问网关，
  网关按 Key 归属只能得到 `antigravity`。
- 网关已有「同一接入 Key、按来源标识区分运行形态」的机制：`agentendpoint.Runtime`
  为 Codex 分出 `codex-cli`／`codex-desktop`／`codex-vscode`。
- CLI 与桌面端的 User-Agent 不同：CLI 为
  `antigravity/cli/1.5.21 (aidev_client; os_type=windows; arch=amd64; …; auth_method=gateway)`；
  桌面端产品段是 `hub`（OmniProxy 上行 UA 就是按桌面端模仿的 `antigravity/hub/<版本>`）。

## Scope

- 在 `agentendpoint.Runtime` 中按 User-Agent／originator 把 `antigravity` 细化为
  `antigravity-cli`，标记固定为 `antigravity/cli`。
- 让普通 HTTP 转发路径的首条请求记录使用细化后的归属（此前只传原始客户端）。

## Out of Scope

- 不改 CLI 的接入方式、不改写 `agy` 或桌面端配置、不写 `admin_settings.json`。
- 不回填历史记录：历史行没有保存来源标识，无法可靠区分。
- 不改变路由、协议、超时与其他客户端的归属。

## Existing Behavior

`agy` 走网关时，`request_records.client_id` 恒为 `antigravity`，请求明细显示
「Antigravity 桌面端」；`usage_client_totals` 的 CLI 累计只统计从网关页启动的会话。

## Expected Behavior

`agy` 的请求记录为 `antigravity-cli`，请求明细显示「Antigravity CLI」，并计入 CLI 用量；
桌面端（`antigravity/hub`）记录不变。

---

# Analysis

## Related Modules

- `internal/core/agentendpoint`（运行形态映射）
- `internal/core/proxy`（鉴权后的归属与首条记录）
- `internal/application/activity`（用量按 `client_id` 累计）

## Dependencies

N/A

## Risks

- 若桌面端 UA 也含 `antigravity/cli` 会被误判。已核对：桌面端产品段为 `hub`，
  且 CLI 是唯一带 `/cli` 段的形态；只认 `antigravity/cli` 这一个固定标记。
- 归属变化会让 CLI 用量包含「自动接入」的会话，属于本次预期。

---

# Implementation Plan

1. `agentendpoint.Runtime` 增加 `antigravity` → `antigravity-cli` 的固定标记映射。
2. `proxy.handler` 的首条记录改用 `recordedClient`（与 passthrough 一致）。
3. 补测试：运行形态映射、HTTP 路径的首条记录归属。
4. 更新 `docs/product/GOOGLE_SUBSCRIPTION.md` 的 CLI 说明。
5. `task verify`，写回结果。

---

# Progress

- 定位根因：CLI 复用桌面端配置与 Key，网关只按 Key 归属；CLI 的 UA 带 `antigravity/cli`。

---

# Implementation Result

## Changes

实际完成：

- `agentendpoint.Runtime` 增加 Antigravity 运行形态细化：User-Agent／originator 命中固定标记
  `antigravity/cli` 时归属为 `antigravity-cli`，桌面端（`hub`）与未知来源保持 `antigravity`；
  Codex 的既有分支与其它客户端行为不变。
- 普通 HTTP 转发路径的首条请求记录改用 `recordedClient(client, r.Header)`，与 passthrough
  路径一致，使细化后的归属真正落库（`request_records.client_id`、`usage_client_totals`）。
- 补充运行形态映射与 HTTP 归属的回归测试。
- 更新 `docs/product/GOOGLE_SUBSCRIPTION.md`：记录 `agy` 读取 `~/.gemini/config/config.json`
  自动接入的事实，以及两种来源都按 CLI 归属。

## Files Changed

- `internal/core/agentendpoint/agentendpoint.go`
- `internal/core/agentendpoint/agentendpoint_test.go`
- `internal/core/proxy/handler.go`
- `internal/core/proxy/client_identity_test.go`
- `docs/product/GOOGLE_SUBSCRIPTION.md`
- `docs/plans/CURRENT.md`

## Technical Notes

- 归属细化只影响记录与用量，路由、协议判定、超时与请求处理仍使用接入 Key 得到的原始客户端。
- 历史记录无法回填：旧行没有保存来源标识，`antigravity` 无法事后区分 CLI 与桌面端。

---

# Verification

## Tests

- [x] Unit Tests：`go test ./internal/core/agentendpoint/... ./internal/core/proxy/...`

## Quality Checks

- [x] Format
- [x] Lint
- [x] Type Check
- [x] Test
- [x] Build
- [x] Verify

## Verification Result

```text
VITEST_MAX_WORKERS=4 task --force verify DEV=true BIN_DIR=tmp/verify-agy-attrib
EXIT=0
```

- 格式检查（gofmt / Prettier）、`go vet`、`staticcheck`、前端 ESLint（2 条既有警告）、
  类型检查均通过。
- Go 全量测试通过；Vitest 166 文件 / 1012 项通过；Windows amd64 开发版构建完成。
- 未使用真实账号验证：本机 `agy 1.5.21` 的 User-Agent 已实机抓包确认，归属逻辑由单元测试覆盖。

---

# Documentation

- [x] `docs/product/GOOGLE_SUBSCRIPTION.md`
- [x] `docs/plans/CURRENT.md`

---

# Deviations

None.

---

# Git

## Commit

```text
8d1ab642 fix(gateway): 按 User-Agent 区分 Antigravity CLI 与桌面端归属
```

---

# Result

`agy` 通过桌面端配置自动接入网关时，请求明细与 CLI 用量都记为「Antigravity CLI」，
桌面端请求保持原归属；代价仅是记录口径变化，不影响路由与转发。

---

# Completed

2026-12-02 14:40（Asia/Singapore）

