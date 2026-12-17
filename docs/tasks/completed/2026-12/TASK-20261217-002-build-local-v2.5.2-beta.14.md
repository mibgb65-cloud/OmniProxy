# TASK-20261217-002: 打包 v2.5.2-beta.14 本地 Windows 安装版

## Status

Completed

## Created

2026-12-17 20:40（Asia/Singapore）

## Request

> 构建新的beta版本吧，我会进行本地更新

## Goal

交付包含 `agy` 组件体积上限修复（TASK-20261217-001，`e816b728d`）的
Windows amd64 本地安装包及校验文件，记录版本、升级说明和验证结果。

## Background

上一版本为 `v2.5.2-beta.13`（`24bea055`）。本次修复提交 `e816b728d` 与归档
`d884b394a` 已在 main，无新增数据库迁移。新版本使用 `v2.5.2-beta.14`，
Windows 数字版本继续为 `2.5.2.0`，NSIS 基础版本为 `2.5.2`。

## Scope

- 同步 Go、前端与 Windows 产品版本为 `2.5.2-beta.14`。
- 新增双语发布说明 `docs/releases/v2.5.2-beta.14.md`，更新 `docs/releases/v2.5.2.md` 草稿。
- 运行 `scripts/build-release.ps1` 完成质量门、NSIS 打包和资产校验。
- 独立核对安装器版本、SHA256 与产物，更新任务记录和看板。
- 不安装、不启动应用，不创建标签、推送或公开发布。

## Out of Scope

- 不修改功能代码或数据库迁移。
- 不替用户执行本地覆盖安装。

---

# Analysis

## Related Modules

- `internal/version/version.go`
- `frontend/package.json`
- `build/windows/info.json`
- `docs/releases/v2.5.2-beta.14.md`
- `docs/releases/v2.5.2.md`
- `scripts/build-release.ps1`

## Risks

Low。仅版本、说明与打包，无代码行为变更。

---

# Implementation Plan

1. 创建任务记录与 Beta.14 发布说明，更新版本文件和正式版草稿，提交版本准备。
2. 运行 `scripts/build-release.ps1 -Version v2.5.2-beta.14 -OutputDirectory release-assets/v2.5.2-beta.14`。
3. 独立复验 Windows 版本元数据、SHA256、产物摘要与历史安装包保留情况。
4. 填写任务记录、更新 `docs/plans/CURRENT.md`，提交并归档。

---

# Progress

- 2026-12-17 20:40 创建任务记录、Beta.14 发布说明与版本准备提交 `e6d708b2a`。
- 2026-12-17 20:45 运行 `scripts/build-release.ps1`：完整质量门、NSIS 打包、Windows
  版本资源与发布资产校验全部通过，日志 `.gotmp/release-v2.5.2-beta.14.log`。
- 2026-12-17 20:55 独立复验元数据与 SHA256，确认 Beta.13 安装包保留且摘要不变；
  还原打包脚本自动重写的图标与 `info.json` 换行。

---

# Implementation Result

### 版本和发布说明

- `internal/version/version.go`、`frontend/package.json` 与 `build/windows/info.json`
  的产品版本同步为 `2.5.2-beta.14`。Windows 数字版本保持 `2.5.2.0`，NSIS 基础版本保持 `2.5.2`。
- 新增 [Beta.14 双语发布说明](../../../releases/v2.5.2-beta.14.md)，记录 `agy` 组件体积上限修复与
  本地升级步骤；更新 [v2.5.2 正式版草稿](../../../releases/v2.5.2.md)。

### 本地构建产物

- 安装包 `release-assets/v2.5.2-beta.14/OmniProxy-Setup-v2.5.2-beta.14-windows-amd64.exe`，
  21,786,936 字节，未签名（`NotSigned`）。
- 校验文件 `OmniProxy-Setup-v2.5.2-beta.14-windows-amd64.exe.sha256`，SHA256 为
  `a00c2aca7186eaa33b753d8c9f7f7533446968a0e7cb7d37c8c1bad6f38db31f`。
- 历史 Beta.13 安装包保留，SHA256 仍为 `f16d337657168eeb611c15f6059d69009f0cd6a6f10ff0e1793dbc37bead5272`。

### 升级与验收

1. 从托盘完全退出 OmniProxy，备份数据目录，覆盖安装到原程序目录并保留原数据位置。
   本版本无新增数据库迁移。
2. 在「关于」确认版本为 `2.5.2-beta.14`。
3. 在「账号 → Google 账号」点击「登录 Google」重新发起订阅授权，确认不再提示
   「无法识别本机 Antigravity 客户端配置」。

---

# Verification

## Tests

- [x] Unit Tests（随 `task --force verify` 全量执行）
- [ ] Integration Tests
- [ ] E2E Tests

## Quality Checks

- [x] Format
- [x] Lint
- [x] Type Check
- [x] Test
- [x] Build
- [x] Verify

## Verification Result

```powershell
pwsh -NoProfile -File scripts/build-release.ps1 -Version v2.5.2-beta.14 -OutputDirectory release-assets/v2.5.2-beta.14
```

- 退出码 0；日志 `.gotmp/release-v2.5.2-beta.14.log`。脚本执行 `task --force verify` 与
  `task --force package`：前端 165 文件／1017 项测试、Go 全部包、Windows production 构建、
  NSIS 打包均通过。
- 独立复跑 `test-windows-metadata.ps1` 与 `verify-release-assets.ps1` 均通过；
  `go version -m bin/omniproxy.exe` 确认为 `go1.26.2`、`-tags=production`。
- 安装包 SHA256 与 `.sha256` 文件及构建输出一致；Authenticode 状态为 `NotSigned`。
- 未安装或启动应用，未使用真实 Google 账号执行授权，未创建标签、推送或公开发布。

---

# Documentation

已同步 Beta.14 发布说明、v2.5.2 正式版草稿和 [当前状态](../../../plans/CURRENT.md)。

---

# Deviations

打包脚本重写图标与 `info.json` 换行；已还原为提交内容，工作区无残留自动生成差异。

---

# Git

- `e816b728d` agy 组件体积上限修复。
- `d884b394a` 修复任务归档。
- `e6d708b2a` Beta.14 版本、说明和任务准备。

---

# Result

本地 Windows amd64 Beta.14 安装包与 SHA256 文件已生成并复验，待用户本地覆盖更新验收。

---

# Completed

2026-12-17 20:58（Asia/Singapore）
