# TASK-20261202-012: 构建 v2.5.2-beta.9 本地生产安装包

## Status

In Progress

## Created

2026-12-02 21:38（Asia/Singapore）

## Request

用户要求把 Antigravity CLI 的用量并入常规记录（[TASK-20261202-011](TASK-20261202-011-merge-cli-usage-into-records.md)）；
该修复含迁移 `058`，需新的本地 Beta 安装包才能生效。

## Goal

交付包含 TASK-20261202-011 的 Windows amd64 Beta 安装包及 SHA256；不代为安装、启动、打标签、
推送或公开发布。

## Scope

- 版本同步为 `2.5.2-beta.9`（应用、前端、Windows 资源）。
- 新增中英发布说明，同步 `v2.5.2` 正式版草稿。
- 运行 `scripts/build-release.ps1`：完整质量门、NSIS 打包、Windows 版本资源与 SHA256 校验。
- 回填任务记录与 `docs/plans/CURRENT.md`。

## Out of Scope

- 不安装、不启动应用；不创建或推送版本标签。
- 不回填、不迁移历史 CLI 累计数值（该台账已按用户要求删除）。
- 不用真实 `agy` 会话复放（由用户本机验收）。

## Analysis

- 实现提交 `36f02782` 已在 `main`；上游本地更新包为 `v2.5.2-beta.8`。
- 迁移版本从 `057` 升到 `058`：覆盖安装后首次启动会删除 `usage_client_totals`。

---

# Implementation Plan

1. 同步版本为 `2.5.2-beta.9`，补中英发布说明并提交。
2. 运行 `scripts/build-release.ps1` 完成质量门、打包、版本资源与 SHA256 校验。
3. 回填任务记录与看板，提交归档。

---

# Progress

- 已创建任务记录。

---

# Implementation Result

（待填写）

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

（待填写）

---

# Documentation

- [ ] `docs/releases/v2.5.2-beta.9.md`
- [ ] `docs/releases/v2.5.2.md`
- [ ] `docs/plans/CURRENT.md`

---

# Deviations

（待填写）

---

# Git

## Commit

（待填写）

---

# Result

（待填写）

---

# Completed

（待填写）
