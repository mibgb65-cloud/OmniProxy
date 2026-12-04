# TASK-20261204-004: 构建 v2.5.2-beta.12 本地生产安装包

## Status

In Progress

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
