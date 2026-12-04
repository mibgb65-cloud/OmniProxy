# TASK-20261204-002: 构建 v2.5.2-beta.11 本地生产安装包

## Status

In Progress

## Created

2026-12-04 20:02（Asia/Singapore）

## Request

用户要求：模型价格估算改为发布商官方 API 标价的改动完成后，提交代码，并构建新的 Beta 生产版本
供本地覆盖更新；同时更新任务记录。

承接 [TASK-20261204-001](../completed/2026-12/TASK-20261204-001-official-model-pricing.md)
（实现提交 `3175c737`，文档归档 `d7359160`）。

## Goal

交付包含模型参考价重做的 Windows amd64 Beta 生产安装包及 SHA256；不代为安装、启动、打标签、
推送或公开发布。

## Background

- 用户上一版本地安装包是 `v2.5.2-beta.10`（`5d91fb51` + Beta.9 修复）。
- 本版新增 `3175c737`：模型参考价改为按模型发布商官方 API 标准按量标价估算，
  补齐 11 家发布商 92 个官方价条目、缓存读取价、官方长上下文分档与 ID 归一。
- 该改动只影响请求成本与额度美元估算的显示，**没有数据库迁移**；迁移版本仍为 `058`。

## Scope

- 版本同步为 `2.5.2-beta.11`（应用、前端）。
- 新增 `docs/releases/v2.5.2-beta.11.md`，同步 `v2.5.2` 正式版草稿。
- 运行 `scripts/build-release.ps1 -Version v2.5.2-beta.11`：完整质量门、NSIS 打包、
  Windows 版本资源和 SHA256 校验。
- 回填任务记录、`docs/plans/CURRENT.md` 并归档。

## Out of Scope

- 不安装、不启动应用；不创建或推送版本标签；不公开分发。
- 不新增或修改数据库迁移。
- 不用真实账号逐项核对成本金额（由用户本机观察）。

## Existing Behavior

- 应用版本 `2.5.2-beta.10`，Windows 数字版本 `2.5.2.0`，NSIS 基础版本 `2.5.2`。
- 模型成本参考价只覆盖少量旧型号，本机多数在用型号显示 `—`。

## Expected Behavior

- 应用与前端版本 `2.5.2-beta.11`，Windows 数字资源仍为 `2.5.2.0`，NSIS 基础版本 `2.5.2`。
- 安装包 `release-assets/v2.5.2-beta.11/OmniProxy-Setup-v2.5.2-beta.11-windows-amd64.exe`
  及 `.sha256`；安装器未签名。
- 请求明细与额度美元估算使用发布商官方价，未知型号仍显示 `—`。

---

# Analysis

- 版本入口：`internal/version/version.go`、`frontend/package.json`；`scripts/set-release-version.ps1`
  校验标签与源码一致，并重写 `build/config.yml`、`build/windows/info.json`、`wails_tools.nsh` 的
  Windows 版本资源。
- 发布说明是构建前置条件：`scripts/build-release.ps1` 要求 `docs/releases/<Version>.md` 存在。
- 输出目录非空会被拒绝，`release-assets/` 已在 `.gitignore`，只提交记录与版本文件。
- 仅本机 `task package`（NSIS）可产出安装器；`makensis` 已安装。

## Risks

- `set-release-version.ps1` 可能把 `build/windows/info.json` 写成 CRLF；提交前需检查并还原 LF。
- `generate:icons` 可能顺带重写图标资源；与本次变更无关时必须还原。
- 完整质量门仍需通过；首次运行可能出现与本改动无关的前端用例超时（TASK-20261204-001 已记录，
  隔离复跑通过），必要时复跑。

---

# Implementation Plan

1. 建立任务记录；同步版本、补发布说明并提交版本准备。
2. 运行 `scripts/build-release.ps1` 完成质量门、打包、版本资源与 SHA256 校验。
3. 检查并清理构建副作用；独立复算 SHA256 与签名状态。
4. 回填任务记录、看板，提交并归档。

---

# Progress

- 已创建任务记录。
- 2026-12-04 20:03 应用与前端版本同步为 `2.5.2-beta.11`，新增 Beta.11 发布说明并更新 `v2.5.2` 草稿。

---

# Implementation Result

## Changes

- 应用与前端版本同步为 `2.5.2-beta.11`；Windows 数字资源 `2.5.2.0`、NSIS 基础版本 `2.5.2`。
- 新增双语发布说明 `docs/releases/v2.5.2-beta.11.md`，并把发布商官方模型价格特性补进
  `docs/releases/v2.5.2.md` 正式版草稿。
- 运行 `scripts/build-release.ps1` 完成完整质量门、Windows 生产编译、NSIS 打包、
  应用与安装器版本资源校验、发布资产校验。
- 本地 Windows amd64 生产安装包：
  `release-assets/v2.5.2-beta.11/OmniProxy-Setup-v2.5.2-beta.11-windows-amd64.exe`
  （21,745,065 字节），附同名 `.sha256`。安装器未签名（`NotSigned`）。
- SHA256：`1ac82dded32364b108d51287e822a89b3b355c3f3b308d89fc8fee25d74576fa`（独立复算一致）。
- 包含 `3175c737`（模型参考价改为发布商官方 API 标价，ADR-032）与 `d7359160`（任务记录归档）。
- 迁移版本 `058`（无新增迁移）。

## Local Upgrade

1. 从托盘完全退出旧版并备份当前数据目录，覆盖安装到原程序目录并保留数据位置。
2. 「关于」确认 `2.5.2-beta.10` → `2.5.2-beta.11`；没有新的数据库迁移。
3. 打开请求页看「成本」列：Gemini 4／GPT-6.2 Sol／Claude Opus 5.5／River DeepSeek 请求
   现在有估算；无官方价的型号仍显示 `—`。账号详情额度美元估算会随之变化。

---

# Verification

## Tests

- [x] Unit Tests：Go 全量（`task verify` 内）
- [x] Integration Tests：`tokenprice` 官方价／归一／覆盖守卫，activity 成本与额度估算
- [ ] E2E Tests：N/A（安装与真实账号观察由用户本机进行）

## Quality Checks

- [x] Format
- [x] Lint
- [x] Type Check
- [x] Test
- [x] Build
- [x] Verify

## Verification Result

```text
pwsh -File scripts/build-release.ps1 -Version v2.5.2-beta.11 -OutputDirectory release-assets/v2.5.2-beta.11
BUILD_EXIT=0
```

- 日志 `.gotmp/release-v2.5.2-beta.11.log`：格式检查、`go vet`、`staticcheck`、ESLint（0 error，
  2 个既有 react-refresh warning）、类型检查、Go 全量、Vitest `165 passed (165)` /
  `1015 passed (1015)`、Windows 生产编译、NSIS 打包、Windows 版本资源校验、发布资产校验。
- 独立复算安装包 SHA256 与 `.sha256` 一致；`Get-AuthenticodeSignature` 为 `NotSigned`。
- 未运行安装器或应用，未打标签、推送或公开发布。

---

# Documentation

- [x] `docs/releases/v2.5.2-beta.11.md`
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
21524461 chore(release): prepare v2.5.2-beta.11 local production build
<build>  chore(release): build v2.5.2-beta.11 local production installer
```

---

# Result

本地 Beta.11 安装包已交付，等待用户覆盖更新后核对请求成本与额度美元估算。

---

# Completed

2026-12-04 20:20（Asia/Singapore）
