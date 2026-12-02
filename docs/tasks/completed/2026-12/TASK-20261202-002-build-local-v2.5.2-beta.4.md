# TASK-20261202-002: 构建 v2.5.2-beta.4 本地生产安装包

## Status

Completed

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
- 版本与发布说明已提交（`c00e72bd`）。
- 首轮质量门在 `TestSetProxyPortAvoidsOccupiedPort` 失败（`alternative port 58486 reported unavailable`）；
  该测试与本次改动无关，单独重跑通过，判定为全量并行下的端口占用偶发。重跑完整脚本通过。

---

# Implementation Result

- 本地 Windows amd64 生产安装包：
  `release-assets/v2.5.2-beta.4/OmniProxy-Setup-v2.5.2-beta.4-windows-amd64.exe`
  （21,680,442 字节），附同名 `.sha256`。安装器未签名（`NotSigned`）。
- SHA256：`ab5efca778e21e90513216f707152b08ca42794e4e2f88aa01d922bfa50773c7`。
- 应用与前端版本 `2.5.2-beta.4`，Windows 数字资源 `2.5.2.0`，NSIS 基础版本仍为 `2.5.2`。
- 包含 [TASK-20261202-001](TASK-20261202-001-antigravity-cli-request-attribution.md) 的归属修复；
  无新增数据库迁移，迁移版本保持 `056`。
- 新增 Beta.4 中英说明，并同步更新 `v2.5.2` 正式版草稿。未覆盖旧包、未变更已发布版本。

## Local Upgrade

1. 从托盘完全退出旧版并备份数据目录（本机为 `D:\OmniPProxy-data`）。
   覆盖安装到原程序目录，保留原数据位置。
2. 在「关于」确认 `2.5.2-beta.4`。保持桌面端已连接，在普通终端运行 `agy` 发一轮请求，
   在「请求」确认 Agent 列显示「Antigravity CLI」，在「用量」确认 CLI 计数的增加。
3. 历史请求不会被改写：升级前记录的 `antigravity` 行仍显示桌面端。
4. 若需回退，使用升级前数据备份；本版本无数据库迁移，回退不需要降级数据库。

---

# Verification

## Tests

- [x] Unit Tests：Go 全量（`task verify` 内）
- [x] Integration Tests：N/A（本任务不新增集成测试）
- [x] E2E Tests：N/A（真实安装与订阅请求由用户本机验收）

## Quality Checks

- [x] Format
- [x] Lint
- [x] Type Check
- [x] Test
- [x] Build
- [x] Verify

## Verification Result

```text
pwsh -File scripts/build-release.ps1 -Version v2.5.2-beta.4 -OutputDirectory release-assets/v2.5.2-beta.4
EXIT=0
```

- 第二轮完整脚本通过（日志 `tmp/release-v2.5.2-beta.4-20261202b.log`）：格式检查、`go vet`、
  `staticcheck`、ESLint（2 条既有警告）、类型检查、Go 全量、Vitest 166 文件／1012 项、
  Windows 生产编译、NSIS 打包、Windows 版本资源校验和发布资产校验。
- 首轮失败见 Progress：`TestSetProxyPortAvoidsOccupiedPort` 端口占用偶发，单独重跑通过。
- 独立复算安装包 SHA256 与 `.sha256` 一致；安装器状态为 `NotSigned`。
- 未运行安装器或应用，未使用真实 Google 账号，未打标签、推送或公开发布。

---

# Documentation

- [x] `docs/releases/v2.5.2-beta.4.md`
- [x] `docs/releases/v2.5.2.md`
- [x] `docs/plans/CURRENT.md`

---

# Deviations

None.

---

# Git

## Commit

```text
8d1ab642 fix(gateway): 按 User-Agent 区分 Antigravity CLI 与桌面端归属
c00e72bd chore(release): 准备 v2.5.2-beta.4 本地生产构建
```

---

# Result

本地 Beta.4 安装包与校验文件已交付，等待用户覆盖更新后确认 CLI 归属显示与用量统计。

---

# Completed

2026-12-02 15:05（Asia/Singapore）

