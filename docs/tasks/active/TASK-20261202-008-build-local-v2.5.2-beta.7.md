# TASK-20261202-008: 构建 v2.5.2-beta.7 本地生产安装包

## Status

Planned

## Created

2026-12-02 19:50（Asia/Singapore）

## Request

用户要求：修复完成后提交代码并构建新的 Beta 生产版本，供本地覆盖更新。

## Goal

交付包含 [TASK-20261202-007](../completed/2026-12/TASK-20261202-007-workbuddy-harness-effort.md)
的 Windows amd64 Beta 安装包及 SHA256；不代为安装、启动、打标签、推送或公开发布。

## Scope

- 版本同步为 `2.5.2-beta.7`（应用、前端、Windows 资源）。
- 新增中英发布说明，同步 `v2.5.2` 正式版草稿。
- 运行 `scripts/build-release.ps1`：完整质量门、NSIS 打包、Windows 版本资源与 SHA256 校验。
- 回填任务记录与 `docs/plans/CURRENT.md`。

## Out of Scope

- 不安装、不启动应用；不创建或推送版本标签。
- 未用真实 WorkBuddy 账号复放带 `reasoning_effort` 的请求。

## Analysis

- 实现提交 `0d6d6f83` 已在 `main`；上游本地更新包为 `v2.5.2-beta.6`。
- 本版本无新增数据库迁移，迁移版本保持 `057`。

---

# Implementation Plan

1. 同步版本为 `2.5.2-beta.7`，补中英发布说明并提交。
2. 运行 `scripts/build-release.ps1` 完成质量门、打包、版本资源与 SHA256 校验。
3. 回填任务记录与看板，提交归档。

---

# Progress

- 已创建任务记录，开始版本同步。

---

# Implementation Result

待填写。

---

# Verification

## Tests

- [ ] Unit Tests
- [ ] Integration Tests
- [ ] E2E Tests

## Quality Checks

- [ ] Format
- [ ] Lint
- [ ] Type Check
- [ ] Test
- [ ] Build
- [ ] Verify

## Verification Result

待填写。

---

# Documentation

- [ ] `docs/releases/v2.5.2-beta.7.md`
- [ ] `docs/releases/v2.5.2.md`
- [ ] `docs/plans/CURRENT.md`

---

# Deviations

待填写。

---

# Git

## Commit

待填写。

---

# Result

待填写。

---

# Completed

待填写。
