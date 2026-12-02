# TASK-20261202-002: 构建 v2.5.2-beta.4 本地生产安装包

## Status

In Progress

## Created

2026-12-02 14:50（Asia/Singapore）

## Request

提交 Antigravity CLI 归属修复后，构建新的 Beta 生产版本供用户本地覆盖更新，并更新任务记录。

## Goal

交付包含 [TASK-20261202-001](TASK-20261202-001-antigravity-cli-request-attribution.md) 的
Windows amd64 Beta 安装包及 SHA256；不代为安装、启动、打标签、推送或公开发布。

## Scope

- 版本同步为 `2.5.2-beta.4`（应用、前端、Windows 资源）。
- 新增中英发布说明。
- 执行仓库生产构建脚本：完整质量门、NSIS 打包、Windows 版本资源与 SHA256 复验。

## Out of Scope

- 不安装、不启动应用，不使用真实 Google 账号验收。
- 不创建或推送版本标签。

## Analysis

- 归属修复提交 `8d1ab642` 已在 `main`；上游本地更新包为 `v2.5.2-beta.3`。
  仓库没有 `v2.5.2-*` 标签，`release-assets/v2.5.2-beta.4` 未使用。
- 本版本无新增数据库迁移，迁移版本保持 `056`；覆盖安装保留现有数据。
- 沿用生产 profile、Windows 数字版本 `2.5.2.0` 与 NSIS 安装身份。

---

# Implementation Plan

1. 同步应用／前端版本为 `2.5.2-beta.4`，补中英发布说明并提交。
2. 运行 `scripts/build-release.ps1` 完成质量门、打包、版本资源与 SHA256 校验。
3. 回填任务记录与看板，提交归档；覆盖更新由用户本机验收。

---

# Progress

- 已创建任务记录，开始版本同步。

---

# Implementation Result

（完成后填写）

---

# Verification

## Tests

- [ ] Unit Tests

## Quality Checks

- [ ] Format
- [ ] Lint
- [ ] Type Check
- [ ] Test
- [ ] Build
- [ ] Verify

## Verification Result

（完成后填写）

---

# Documentation

- [ ] `docs/releases/v2.5.2-beta.4.md`
- [ ] `docs/releases/v2.5.2.md`
- [ ] `docs/plans/CURRENT.md`

---

# Deviations

None.

---

# Git

## Commit

```text
Not committed by Agent.
```

---

# Result

（完成后填写）
