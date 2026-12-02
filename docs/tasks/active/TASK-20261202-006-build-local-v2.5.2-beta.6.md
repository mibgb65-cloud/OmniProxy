# TASK-20261202-006: 构建 v2.5.2-beta.6 本地生产安装包

## Status

Planned

## Created

2026-12-02 19:15（Asia/Singapore）

## Request

用户安装 Beta.5 后反馈：独立路由模式下 Antigravity 客户端无法识别推理强度，并指出 Claude 5.5
型号未接入。修复提交 `887a2622` 后需要新的本地 Beta 覆盖更新包。

## Goal

交付包含 [TASK-20261202-005](../completed/2026-12/TASK-20261202-005-antigravity-effort-and-claude-models.md)
的 Windows amd64 Beta 安装包及 SHA256；不代为安装、启动、打标签、推送或公开发布。

## Scope

- 版本同步为 `2.5.2-beta.6`（应用、前端、Windows 资源）。
- 新增中英发布说明，同步 `v2.5.2` 正式版草稿。
- 运行 `scripts/build-release.ps1`：完整质量门、NSIS 打包、Windows 版本资源与 SHA256 校验。
- 回填任务记录与 `docs/plans/CURRENT.md`。

## Out of Scope

- 不安装、不启动应用；不创建或推送版本标签。
- 未使用真实 Google 账号复放 Claude 5.5 请求（由用户本机验收）。

## Analysis

- 修复提交 `887a2622` 已在 `main`；上游本地更新包为 `v2.5.2-beta.5`。
- 本版本无新增数据库迁移，迁移版本保持 `057`；覆盖安装保留现有数据与路由模式。
- 升级后 Google 订阅目录会在启动时自动重新同步，Claude／GPT-OSS 型号由此进入目录。

---

# Implementation Plan

1. 同步版本为 `2.5.2-beta.6`，补中英发布说明并提交。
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

- [ ] `docs/releases/v2.5.2-beta.6.md`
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
