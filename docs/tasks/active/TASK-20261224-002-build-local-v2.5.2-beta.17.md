# TASK-20261224-002: 打包 v2.5.2-beta.17 本地 Windows 安装版

## Status

Planned

## Created

2026-12-24 16:34

## Request

用户要求：构建新的 beta 版本，提交代码，随后推送到远端仓库发布新的稳定版本。

## Goal

交付包含跨电脑迁移包（TASK-20261224-001，`d144f3077`）的 Windows amd64 本地安装包
及校验文件，记录版本、升级说明和验证结果。

## Background

上一版本为 `v2.5.2-beta.16`（版本准备 `3fe0284f3`，归档 `9beb80bef`）。本次迁移功能提交
`d144f3077` 与归档 `a85c06cc2` 已在 main，无新增数据库迁移。新版本使用
`v2.5.2-beta.17`，Windows 数字版本继续为 `2.5.2.0`，NSIS 基础版本为 `2.5.2`。

## Scope

- 同步 Go、前端与 Windows 产品版本为 `2.5.2-beta.17`。
- 新增双语发布说明 `docs/releases/v2.5.2-beta.17.md`，更新 `docs/releases/v2.5.2.md` 草稿。
- 运行 `scripts/build-release.ps1` 完成质量门、NSIS 打包和资产校验。
- 独立核对安装器版本、SHA256 与产物，更新任务记录和看板。
- 不安装、不启动应用；不创建标签、推送或公开发布（由正式版任务处理）。

## Out of Scope

- 不修改功能代码或数据库迁移。
- 不替用户执行本地覆盖安装。
- 不在本任务推送远端或发布稳定版。

---

# Analysis

## Related Modules

- `internal/version/version.go`
- `frontend/package.json`
- `build/windows/info.json`
- `docs/releases/v2.5.2-beta.17.md`
- `docs/releases/v2.5.2.md`
- `scripts/build-release.ps1`

## Risks

Low。仅版本、说明与打包，无代码行为变更。

---

# Implementation Plan

1. 创建任务记录与 Beta.17 发布说明，更新版本文件和正式版草稿，提交版本准备。
2. 运行 `scripts/build-release.ps1 -Version v2.5.2-beta.17 -OutputDirectory release-assets/v2.5.2-beta.17`。
3. 独立复验 Windows 版本元数据、SHA256、产物摘要与历史安装包保留情况。
4. 填写任务记录、更新 `docs/plans/CURRENT.md`，提交并归档。

---

# Progress

- 2026-12-24 16:34：建立任务记录，确认上一版本与版本映射。

---

# Implementation Result

待完成后填写。

---

# Verification

待完成后填写。

---

# Documentation

待完成后填写。

---

# Deviations

None.

---

# Git

待完成后填写。

---

# Result

待完成后填写。

---

# Completed

待完成后填写。
