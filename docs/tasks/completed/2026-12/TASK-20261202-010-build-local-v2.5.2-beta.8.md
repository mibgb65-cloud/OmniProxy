# TASK-20261202-010: 构建 v2.5.2-beta.8 本地生产安装包

## Status

In Progress

## Created

2026-12-02 20:22（Asia/Singapore）

## Request

用户要求：修复完成后提交代码并构建新的 Beta 生产版本，供本地覆盖更新。

## Goal

交付包含 [TASK-20261202-009](TASK-20261202-009-codex-passthrough-model-rewrite.md) 的
Windows amd64 Beta 安装包及 SHA256；不代为安装、启动、打标签、推送或公开发布。

## Scope

- 版本同步为 `2.5.2-beta.8`（应用、前端、Windows 资源）。
- 新增中英发布说明，同步 `v2.5.2` 正式版草稿。
- 运行 `scripts/build-release.ps1`：完整质量门、NSIS 打包、Windows 版本资源与 SHA256 校验。
- 回填任务记录与 `docs/plans/CURRENT.md`。

## Out of Scope

- 不安装、不启动应用；不创建或推送版本标签。
- 不用真实 Codex 客户端复放（由用户本机验收）。
- 不改 WebSocket 帧的模型改写（独立议题，已在 TASK-20261202-009 记录）。

## Analysis

- 实现提交 `e22c3f54` 已在 `main`；上游本地更新包为 `v2.5.2-beta.7`。
- 本版本无新增数据库迁移，迁移版本保持 `057`。

---

# Implementation Plan

1. 同步版本为 `2.5.2-beta.8`，补中英发布说明并提交。
2. 运行 `scripts/build-release.ps1` 完成质量门、打包、版本资源与 SHA256 校验。
3. 回填任务记录与看板，提交归档。

---

# Progress

- 已创建任务记录，版本与发布说明提交为 `a0f070d6`。
- `scripts/build-release.ps1` 一次通过：完整质量门、NSIS 打包、Windows 版本资源与发布资产校验。
- `build/windows/info.json` 由脚本重写后带 CRLF，已按仓库规定改回 LF 再提交。

---

# Implementation Result

- 本地 Windows amd64 生产安装包：
  `release-assets/v2.5.2-beta.8/OmniProxy-Setup-v2.5.2-beta.8-windows-amd64.exe`
  （21,707,756 字节），附同名 `.sha256`。安装器未签名（`NotSigned`）。
- SHA256：`fb40c2375252f1c41a969664e53e7a97c9b360f1c463fab0809c0dbc4c0722d3`（独立复算一致）。
- 应用与前端版本 `2.5.2-beta.8`，Windows 数字资源 `2.5.2.0`，NSIS 基础版本 `2.5.2`。
- 包含 [TASK-20261202-009](TASK-20261202-009-codex-passthrough-model-rewrite.md)：
  透明转发按路由改写正文顶层 `model`，独立路由模式下 Codex 不再被上游 400 拒绝。
- 无新增数据库迁移，迁移版本保持 `057`。

## Local Upgrade

1. 托盘完全退出旧版并备份数据目录，覆盖安装到原程序目录并保留数据位置。
2. 「关于」确认 `2.5.2-beta.8`。
3. 重启 Codex 桌面端（或 CLI）让它重新读取配置；在模型独立模式下重新选择模型，
   请求不再返回「此模型不可用」。Codex 配置里的根级 `trust_level` 已由本任务之前的
   修复删除（备份 `config.toml.bak-20261202-2015`），重启后该告警不再出现。

---

# Verification

## Tests

- [x] Unit Tests：Go 全量（`task verify` 内）
- [x] Integration Tests：`TestPassthroughRewritesDecoratedModelForUpstream`
- [ ] E2E Tests：N/A（真实客户端与上游由用户本机验收）

## Quality Checks

- [x] Format
- [x] Lint
- [x] Type Check
- [x] Test
- [x] Build
- [x] Verify

## Verification Result

```text
pwsh -File scripts/build-release.ps1 -Version v2.5.2-beta.8 -OutputDirectory release-assets/v2.5.2-beta.8
EXIT=0
```

- 日志 `.gotmp/release-v2.5.2-beta.8.log`：格式检查、`go vet`、`staticcheck`、ESLint（2 条既有
  警告）、类型检查、Go 全量、Vitest `166 passed (166)` / `1016 passed (1016)`、Windows 生产编译、
  NSIS 打包、Windows 版本资源校验、发布资产校验。
- 独立复算安装包 SHA256 与 `.sha256` 一致；`Get-AuthenticodeSignature` 为 `NotSigned`；
  安装器 `FileVersion`／`ProductVersion` 为 `2.5.2`。
- 未运行安装器或应用，未打标签、推送或公开发布。

---

# Documentation

- [x] `docs/releases/v2.5.2-beta.8.md`
- [x] `docs/releases/v2.5.2.md`
- [x] `docs/plans/CURRENT.md`

---

# Deviations

- `scripts/set-release-version.ps1` 重写 `build/windows/info.json` 时产生 CRLF，提交前已改回 LF。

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

本地 Beta.8 安装包已交付，等待用户覆盖更新后确认 Codex 在模型独立模式下正常请求。

---

# Completed

2026-12-02 20:32（Asia/Singapore）
