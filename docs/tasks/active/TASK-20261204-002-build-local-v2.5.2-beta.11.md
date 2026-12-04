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

---

# Implementation Result

待完成。

---

# Verification

待完成。

---

# Documentation

待完成。

---

# Deviations

待完成。

---

# Git

## Commit

待完成。

---

# Result

待完成。

---

# Completed

待完成。
