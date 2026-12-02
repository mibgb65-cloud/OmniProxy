# TASK-20261202-009: Codex 报“此模型不可用”与配置里的 trust_level 告警

## Status

In Progress

## Created

2026-12-02 20:10（Asia/Singapore）

## Request

> 图片显示 Codex 报 “此模型不可用／选择其他模型”，并提示 `trust_level` is ignored；
> 还有就是 ChatGPT 怎么无法正常使用了，我之前都可以的。

## Goal

1. 让 Codex／ChatGPT 客户端在**模型独立路由模式**下恢复正常请求：透明转发入口把路由后的
   上游型号写入正文，不再把 “模型(服务商)” 这种客户端可见 ID 原样发给上游。
2. 清掉 Codex 配置里那一条被忽略的根级 `trust_level`，消除启动告警；其余配置一字不动。

## Background

本机只读核对（`D:\OmniPProxy-data\omniproxy.db`）：

- 当前 `routing_settings.mode = independent`，Codex 目录里发布的是装饰 ID。
- 2026-12-02 20:02:37／20:02:34 两次 `/codex/v1/responses` 记录为
  `400 upstream_rejected_request`；`request_contents` 里请求正文是
  `"model": "gpt-6.2-sol(OpenAI)"`，而上游只认识 `gpt-6.2-sol`。
- 更早一次 200 成功的同一入口请求正文是 `"model": "gpt-6.2-sol"`（当时是聚合模式）。
- OpenAI 订阅账号全部启用且已认证，`api_key` 类型那条本来就是停用状态，因此不是账号问题。

透明转发（`/codex/v1/*`）此前按“正文必须原样转发”实现，逐字节转发，没有任何改写点；
模型路由只发生在请求头／记账层，正文里的 `model` 原样上行。独立模式发布装饰 ID 之后，
这条路径必然被上游拒绝。

`C:\Users\mimanchi\.codex\config.toml` 第 4 行有一条根级 `trust_level = "trusted"`，
Codex 只认 `[projects.'…']` 段内的同名键，因此启动时告警 “`trust_level` is ignored”。

## Scope

- `internal/core/proxy/passthrough.go`：新增 `rewritePassthroughModel`，在首次尝试上把正文
  顶层 `model` 改写为路由结果；其余字段与字节保持原样。
- `internal/core/proxy/passthrough_model_test.go`：单元测试（只改顶层、其它字段不变、
  非 JSON／同型号／空型号不改）。
- `internal/application/gateway/passthrough_flow_test.go`：集成测试，独立模式下装饰 ID
  到上游变成原始型号，`service_tier` 等字段不受影响。
- `docs/` 相应说明更新。
- 用户本机 `config.toml`：备份后删除根级 `trust_level` 一行。

## Out of Scope

- 不改发布给客户端的模型目录形状（独立模式的装饰 ID 是既定设计，见 ADR-031）。
- 不改聚合／独立模式的任何行为。
- 不动 `config.toml` 里其它键（包括 `[projects.*]` 的 `trust_level`、MCP、插件、TUI 段）。
- 不改 Codex 的内置模型目录逻辑。

## Existing Behavior

独立模式发布 `模型(服务商)`；Codex 选中的装饰 ID 被逐字节转发给上游，上游 400，
客户端显示“此模型不可用”。

## Expected Behavior

独立模式下 Codex 选中 `gpt-6.2-sol(OpenAI)`，上游收到 `gpt-6.2-sol`，请求成功；
正文其它字段、压缩正文、流式响应、重试与记账行为不变。Codex 配置不再报
`trust_level` 告警。

---

# Analysis

## Related Modules

- `internal/core/proxy/passthrough.go`（透明转发、尝试循环）
- `internal/core/routing/model.go`（`RewriteModel`，顶层 model 替换）
- `internal/application/gateway/passthrough_flow_test.go`
- 用户配置 `C:\Users\mimanchi\.codex\config.toml`

## Risks

- 改写正文与“透明转发原样转发”的既有约定冲突：只在首次尝试、`Content-Encoding` 为空、
  且型号确实不同时才替换顶层 `model`，其它字节不动。
- 压缩正文无法安全改写，保持原样转发（Codex 实际不发压缩正文）。
- 重试尝试沿用首次的正文，不会二次改写。

---

# Implementation Plan

1. `passthrough.go` 增加 `rewritePassthroughModel`，在 `attempt == 0` 调用。
2. 单元测试 + 集成测试。
3. 更新文档，跑 `task verify`。
4. 备份并修正用户 `config.toml`，验证 TOML 可解析。
5. 提交，构建本地 Beta，归档任务记录。

---

# Progress

- 已完成根因核对与代码改动，单元测试与集成测试通过。
- 2026-12-02 20:12 用户 `config.toml` 已备份（`config.toml.bak-20261202-2015`）并删除根级
  `trust_level`；`tomllib` 解析通过（20 个顶层键、31 个 `[projects.*]` 全部保留 `trusted`）。
- 2026-12-02 20:18 文档更新完成，`task verify` EXIT=0（日志 `.gotmp/verify-20261202-009.log`）。
- 待：提交、Beta 构建、归档。

---

# Implementation Result

## Changes

实际完成：

- `internal/core/proxy/passthrough.go`：新增 `rewritePassthroughModel`，在**首次尝试**且
  `Content-Encoding` 为空时，把正文顶层 `model` 替换成路由得到的上游型号；型号一致、
  非 JSON、缺少 `model` 或改写失败时原样返回。只替换 `model`，其余字段按 JSON 语义不变；
  重试沿用首次改写的正文，压缩正文不改写。
- 同一文件把两处注释改成现在的真实语义（正文不再“必须原样转发”，而是“只有顶层 `model`
  会改写，正文副本保存的是客户端原文”）。
- `internal/core/proxy/passthrough_model_test.go`：新增单元测试（只改顶层、其它字段保持、
  非 JSON／同型号／空型号不改写）。
- `internal/application/gateway/passthrough_flow_test.go`：新增
  `TestPassthroughRewritesDecoratedModelForUpstream`，在 `routing_settings.mode='independent'`
  下把 `gpt-test(OpenAI)` 发到 `/codex/v1/responses`，断言上游收到 `model=gpt-test` 且
  `service_tier=priority` 未受影响。
- 用户配置 `C:\Users\mimanchi\.codex\config.toml`：备份后删除根级 `trust_level = "trusted"`
  （1 行），`[projects.*]` 的 31 条 `trust_level` 与其它键一字未动。

## Technical Notes

- 改写在 `session.Next()` 之后发生，用的是这次尝试真实要用的型号；`sendPassthrough` 用
  `bytes.NewReader(request.Body)` 建请求，长度自动跟着改写后的正文，不需要额外维护
  `Content-Length`。
- 判断“是否需要改写”用旁路 `json.Unmarshal` 比对顶层 `model`，不需要改写时正文逐字节不变，
  保持既有“透明转发”的观感。
- WebSocket 帧不在本次范围：握手没有正文，逐帧重新选号需要另一套机制（见 Deviations）。

---

# Verification

## Tests

- [x] Unit Tests
- [x] Integration Tests
- [ ] E2E Tests：N/A（真实 Codex 客户端与上游由用户本机验收）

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

- 日志 `.gotmp/verify-20261202-009.log`：格式检查、`go vet`、`staticcheck`、ESLint、类型检查、
  Go 全量、Vitest `166 passed (166)` / `1016 passed (1016)`、Windows 生产构建全部通过。
- 定向：`go test ./internal/application/gateway/ -run TestPassthrough` 全部通过
  （含新增的 `TestPassthroughRewritesDecoratedModelForUpstream`）；
  `TestPassthroughRewritesDecoratedModelOnlyChangesTopLevelModel` 等核心用例通过。
- 用户配置：`python -c "import tomllib; tomllib.load(...)"` 解析通过；根级 `trust_level`
  已不存在，31 个项目的 `trust_level` 仍为 `trusted`。

---

# Documentation

- [x] `docs/product/GATEWAY.md`
- [x] `docs/product/ROUTING.md`
- [x] `docs/product/ACTIVITY.md`
- [x] `docs/decisions/ADR-023-codex-v1-transparent-passthrough.md`
- [x] `docs/decisions/ADR-031-client-visible-model-identity-and-exposure.md`
- [x] `docs/plans/CURRENT.md`

---

# Deviations

- 原计划严格保持“透明转发的正文必须原样转发”，实际必须改写顶层 `model` 才能让独立模式可用；
  已在 ADR-023 记录这次修订的边界（只改一处、只在型号不一致且未压缩时、只对 HTTP）。
- WebSocket 帧仍原样中继：握手没有正文，逐帧按模型重新选号是独立议题，本次不实现，已在
  `GATEWAY.md`／`ROUTING.md` 标注该限制。
- Codex 报的“此模型不可用”与配置 `trust_level` 告警是同一次用户反馈里的两件事，合并到一个
  任务记录，因为它们共同解释“之前可以用、现在不行”的现场。

---

# Git

## Commit

```text
e22c3f54 fix(proxy): rewrite routed model in transparent passthrough
a0f070d6 chore(release): prepare v2.5.2-beta.8 local production build
db12deb5 chore(release): build v2.5.2-beta.8 local production installer
```

---

# Result

独立路由模式下 Codex／ChatGPT 的请求不再被上游以 400 拒绝：网关在发往上游的副本里把
顶层 `model` 换成路由后的型号，其余正文与响应仍按透明转发处理。用户 Codex 配置里那条被
忽略的根级 `trust_level` 已删除，启动告警消失（需重启 Codex 桌面端才能看到效果）。

---

# Completed

2026-12-02 20:21（Asia/Singapore）
