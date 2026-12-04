# TASK-20261204-004: 构建 v2.5.2-beta.12 本地生产安装包

## Status

Completed

## Created

2026-12-04 20:57（Asia/Singapore）

## Request

用户要求：用量页按模型显示成本的改动完成后，提交代码并构建新的 Beta 生产版本供本地覆盖更新，
同时更新任务记录。

承接 [TASK-20261204-003](../completed/2026-12/TASK-20261204-003-usage-cost-by-model.md)
（实现提交 `2cf02e2d`，归档 `9bef2861`）。

## Goal

交付包含「用量页按模型显示成本估算」的 Windows amd64 Beta 生产安装包及 SHA256；
不代为安装、启动、打标签、推送或公开发布。

## Background

- 用户上一版本地安装包是 `v2.5.2-beta.10` 或 `v2.5.2-beta.11`；Beta.11 已包含发布商官方
  API 标价重做（`3175c737`），本版再包含用量页成本列（`2cf02e2d`）。
- 改动只涉及用量页读取与展示，**没有数据库迁移**；迁移版本仍为 `058`。

## Scope

- 版本同步为 `2.5.2-beta.12`（应用、前端）。
- 新增 `docs/releases/v2.5.2-beta.12.md`，同步 `v2.5.2` 正式版草稿。
- 运行 `scripts/build-release.ps1 -Version v2.5.2-beta.12`：完整质量门、NSIS 打包、
  Windows 版本资源与 SHA256 校验。
- 回填任务记录、`docs/plans/CURRENT.md` 并归档。

## Out of Scope

- 不安装、不启动应用；不创建或推送版本标签；不公开分发。
- 不新增或修改数据库迁移。
- 不用真实账号核对金额（由用户本机观察）。

## Expected Behavior

- 应用与前端版本 `2.5.2-beta.12`，Windows 数字资源 `2.5.2.0`，NSIS 基础版本 `2.5.2`。
- 安装包 `release-assets/v2.5.2-beta.12/OmniProxy-Setup-v2.5.2-beta.12-windows-amd64.exe`
  及 `.sha256`；安装器未签名。
- 用量页「按提供商与模型」显示每个模型的累计成本估算，无官方价显示 `—`。

---

# Analysis

- 版本入口与 Windows 资源同 Beta.11；`set-release-version.ps1` 会校验源码版本并重写资源。
- 发布说明是构建前置条件；输出目录必须为空，`release-assets/` 已在 `.gitignore`。
- 已知构建副作用：`build/windows/info.json` 可能被写成 CRLF、图标资源可能被重写，提交前还原。

---

# Implementation Plan

1. 建立任务记录；同步版本、补发布说明并提交版本准备。
2. 运行 `scripts/build-release.ps1` 完成质量门、打包、版本资源与 SHA256 校验。
3. 检查构建副作用；独立复算 SHA256 与签名状态。
4. 回填任务记录、看板，提交并归档。

---

# Progress

- 已创建任务记录。
- 2026-12-04 20:58 应用与前端版本同步为 `2.5.2-beta.12`，新增 Beta.12 发布说明并更新 `v2.5.2` 草稿。
- 2026-12-04 21:08 `scripts/build-release.ps1` 一次通过：完整质量门、NSIS 打包、Windows 版本资源
  与发布资产校验；安装包 21,762,500 字节，SHA256 `8f044a22…`。

---

# Implementation Result

## Changes

- 应用与前端版本同步为 `2.5.2-beta.12`；Windows 数字资源 `2.5.2.0`、NSIS 基础版本 `2.5.2`。
- 新增双语发布说明 `docs/releases/v2.5.2-beta.12.md`，并把用量页模型成本列补进
  `docs/releases/v2.5.2.md` 正式版草稿。
- 运行 `scripts/build-release.ps1` 完成完整质量门、Windows 生产编译、NSIS 打包、
  应用与安装器版本资源校验、发布资产校验。
- 本地 Windows amd64 生产安装包：
  `release-assets/v2.5.2-beta.12/OmniProxy-Setup-v2.5.2-beta.12-windows-amd64.exe`
  （21,762,500 字节），附同名 `.sha256`。安装器未签名（`NotSigned`）。
- SHA256：`8f044a228ffacb3befd420077ed1ac6ba031f179235df7de147fd08b5ea500ee`（独立复算一致）。
- 包含 `2cf02e2d`（用量页按模型显示成本估算）与 `9bef2861`（任务记录归档）；
  Beta.11 的发布商官方价重做（`3175c737`）也包含在本版中。
- 迁移版本 `058`（无新增迁移）。

## Local Upgrade

1. 从托盘完全退出旧版并备份当前数据目录，覆盖安装到原程序目录并保留数据位置。
2. 「关于」确认 `2.5.2-beta.11` → `2.5.2-beta.12`；没有新的数据库迁移。
3. 打开用量页滚动到「按提供商与模型」，确认新增的「成本」列有估算值；
   无官方价型号显示 `—`，标题下方说明解释估算口径。

---

# Verification

## Tests

- [x] Unit Tests：Go 全量（`task verify` 内）
- [x] Integration Tests：用量成本估算、tokenprice、activity 全量
- [x] Frontend Tests：Vitest 165 文件 / 1015 项
- [ ] E2E Tests：N/A（安装与真实数据目视由用户本机进行）

## Quality Checks

- [x] Format
- [x] Lint
- [x] Type Check
- [x] Test
- [x] Build
- [x] Verify

## Verification Result

```text
pwsh -File scripts/build-release.ps1 -Version v2.5.2-beta.12 -OutputDirectory release-assets/v2.5.2-beta.12
BUILD_EXIT=0
```

- 日志 `.gotmp/release-v2.5.2-beta.12.log`：格式检查、`go vet`、`staticcheck`、ESLint（0 error，
  2 个既有 react-refresh warning）、类型检查、Go 全量、Vitest `165 passed (165)` /
  `1015 passed (1015)`、Windows 生产编译、NSIS 打包、Windows 版本资源校验、发布资产校验。
- 独立复算安装包 SHA256 与 `.sha256` 一致；`Get-AuthenticodeSignature` 为 `NotSigned`；
  重新运行版本资源与发布资产校验脚本均通过。
- 未运行安装器或应用，未打标签、推送或公开发布。

---

# Documentation

- [x] `docs/releases/v2.5.2-beta.12.md`
- [x] `docs/releases/v2.5.2.md`
- [x] `docs/plans/CURRENT.md`

---

# Deviations

- `scripts/set-release-version.ps1` 重写 `build/windows/info.json` 时产生 CRLF，提交前已改回 LF。
- 构建过程顺带重写了 `build/darwin/icons.icns` 与 `build/windows/icon.ico`，与本次变更无关，
  已还原为仓库版本。

---

# Git

## Commit

```text
4b8d148b chore(release): prepare v2.5.2-beta.12 local production build
04452809 chore(release): build v2.5.2-beta.12 local production installer
```

---

# Result

本地 Beta.12 安装包已交付，等待用户覆盖更新后查看用量页每个模型的成本估算。

---

# Completed

2026-12-04 21:10（Asia/Singapore）
