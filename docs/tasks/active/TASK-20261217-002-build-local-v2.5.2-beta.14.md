# TASK-20261217-002: 打包 v2.5.2-beta.14 本地 Windows 安装版

## Status

In Progress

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

---

# Implementation Result

待填写。

---

# Verification

待填写。

---

# Documentation

待填写。

---

# Deviations

None.

---

# Git

待填写。

---

# Result

待填写。

---

# Completed

待填写。
