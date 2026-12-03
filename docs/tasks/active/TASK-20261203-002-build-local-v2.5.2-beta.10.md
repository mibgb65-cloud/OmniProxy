# TASK-20261203-002: 构建 v2.5.2-beta.10 本地生产安装包

## Status

In Progress

## Created

2026-12-03 08:58（Asia/Singapore）

## Request

用户在核对「平衡切换是不是无效了」后确认该缺陷已修复，需要新的本地 Beta 覆盖更新
（承接 [TASK-20261203-001](TASK-20261203-001-independent-mode-balance-rotation.md)
与 [TASK-20261202-011](../completed/2026-12/TASK-20261202-011-merge-cli-usage-into-records.md)）。

## Goal

交付包含上述修复的 Windows amd64 Beta 安装包及 SHA256；不代为安装、启动、打标签、推送或公开发布。

## Scope

- 版本同步为 `2.5.2-beta.10`（应用、前端、Windows 资源）。
- 新增中英发布说明，同步 `v2.5.2` 正式版草稿。
- 运行 `scripts/build-release.ps1`：完整质量门、NSIS 打包、Windows 版本资源与 SHA256 校验。
- 回填任务记录与 `docs/plans/CURRENT.md`。

## Out of Scope

- 不安装、不启动应用；不创建或推送版本标签。
- 不用真实账号复放额度分摊（由用户本机观察）。
- 不回滚迁移 `058`（Beta.9 已删除 CLI 专用台账）。

## Analysis

- 实现提交 `36f02782`（CLI 用量并入常规记录）与 `5d91fb51`（独立模式同池候选）已在 `main`；
  用户上次覆盖安装的是 `v2.5.2-beta.8`，因此本版同时包含 Beta.9 的迁移 `058`。
- 迁移版本 `058`，无新增迁移。

---

# Implementation Plan

1. 同步版本为 `2.5.2-beta.10`，补中英发布说明并提交。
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

- [ ] `docs/releases/v2.5.2-beta.10.md`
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
