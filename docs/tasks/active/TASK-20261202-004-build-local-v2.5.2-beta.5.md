# TASK-20261202-004: 构建 v2.5.2-beta.5 本地生产安装包

## Status

Planned

## Created

2026-12-02 16:40（Asia/Singapore）

## Request

> 完成后，提交代码，然后构建新的beta生产版本我进行本地更新，记得完成任务md更新

## Goal

交付包含 [TASK-20261202-003](../completed/2026-12/TASK-20261202-003-routing-modes-and-model-exposure.md)
（路由模式与模型开关）的 Windows amd64 Beta 安装包及 SHA256；不代为安装、启动、打标签、推送或公开发布。

## Scope

- 版本同步为 `2.5.2-beta.5`（应用、前端、Windows 资源）。
- 新增中英发布说明，并同步 `v2.5.2` 正式版草稿。
- 执行仓库生产构建脚本：完整质量门、NSIS 打包、Windows 版本资源与 SHA256 复验。
- 回填任务记录与 `docs/plans/CURRENT.md`。

## Out of Scope

- 不安装、不启动应用，不用真实账号验收独立模式的上游调用。
- 不创建或推送版本标签，不公开发布。

## Analysis

- 功能提交 `9e9d2ec3`（实现）与 `34703187`（任务记录）已在 `main`；上游本地更新包为 `v2.5.2-beta.4`。
- 本版本包含迁移 `057`（纯追加：路由模式单例表与被关闭模型 ID 表），首次启动自动执行；
  默认仍是聚合模式、全部模型开启，既有数据与配置不需要迁移。
- 沿用生产 profile、Windows 数字版本 `2.5.2.0` 与 NSIS 安装身份。

---

# Implementation Plan

1. 同步应用／前端版本为 `2.5.2-beta.5`，补中英发布说明并提交。
2. 运行 `scripts/build-release.ps1` 完成质量门、打包、版本资源与 SHA256 校验。
3. 回填任务记录与看板，提交归档；覆盖更新由用户本机验收。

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

- [ ] `docs/releases/v2.5.2-beta.5.md`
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
