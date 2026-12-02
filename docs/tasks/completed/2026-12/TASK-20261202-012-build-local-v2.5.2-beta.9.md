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

- 已创建任务记录，版本与发布说明提交为 `4b5b366a`。
- `scripts/build-release.ps1` 一次通过：完整质量门、NSIS 打包、Windows 版本资源与发布资产校验。
- `build/windows/info.json` 由脚本重写后带 CRLF，已改回 LF；`generate:icons` 顺带重写了
  `build/darwin/icons.icns` 与 `build/windows/icon.ico`（体积不同、与本次变更无关），已还原。

---

# Implementation Result

- 本地 Windows amd64 生产安装包：
  `release-assets/v2.5.2-beta.9/OmniProxy-Setup-v2.5.2-beta.9-windows-amd64.exe`
  （21,714,824 字节），附同名 `.sha256`。安装器未签名（`NotSigned`）。
- SHA256：`eda8d0715865c9ccb8092d03b3b30e02f4d667079cce3dcb70cf6aa2c7a8e10e`（独立复算一致）。
- 应用与前端版本 `2.5.2-beta.9`，Windows 数字资源 `2.5.2.0`，NSIS 基础版本 `2.5.2`。
- 包含 [TASK-20261202-011](../completed/2026-12/TASK-20261202-011-merge-cli-usage-into-records.md)：
  Antigravity CLI 用量并入常规记录，迁移 `058` 删除 `usage_client_totals`。
- 迁移版本 `058`（相对 Beta.8 的 `057` 新增一条删表迁移）。

## Local Upgrade

1. 托盘完全退出旧版并备份数据目录，覆盖安装到原程序目录并保留数据位置。
2. 「关于」确认 `2.5.2-beta.9`；首次启动会应用迁移 `058`，删除旧的 CLI 专用用量表。
3. 打开「用量」：`Antigravity CLI` 卡片消失，CLI 请求计入常规统计；请求明细的 Agent 列
   仍标注「Antigravity CLI」。

---

# Verification

## Tests

- [x] Unit Tests：Go 全量（`task verify` 内）
- [x] Integration Tests：`TestAntigravityCLIUsesSubscriptionPoolAndAccountsUsage`
- [ ] E2E Tests：N/A（真实 `agy` 会话由用户本机验收）

## Quality Checks

- [x] Format
- [x] Lint
- [x] Type Check
- [x] Test
- [x] Build
- [x] Verify

## Verification Result

```text
pwsh -File scripts/build-release.ps1 -Version v2.5.2-beta.9 -OutputDirectory release-assets/v2.5.2-beta.9
EXIT=0
```

- 日志 `.gotmp/release-v2.5.2-beta.9.log`：格式检查、`go vet`、`staticcheck`、ESLint、类型检查、
  Go 全量、Vitest `165 passed (165)` / `1015 passed (1015)`、Windows 生产编译、NSIS 打包、
  Windows 版本资源校验、发布资产校验。
- 独立复算安装包 SHA256 与 `.sha256` 一致；`Get-AuthenticodeSignature` 为 `NotSigned`；
  安装器 `FileVersion`／`ProductVersion` 为 `2.5.2`。
- 未运行安装器或应用，未打标签、推送或公开发布。

---

# Documentation

- [x] `docs/releases/v2.5.2-beta.9.md`
- [x] `docs/releases/v2.5.2.md`
- [x] `docs/plans/CURRENT.md`

---

# Deviations

- `scripts/set-release-version.ps1` 重写 `build/windows/info.json` 时产生 CRLF，提交前已改回 LF。
- 构建过程顺带重写了两个图标资源（`icons.icns`、`icon.ico`），与本次变更无关，已还原为
  仓库版本。

---

# Git

## Commit

```text
36f02782 refactor(activity): record antigravity cli usage with normal requests
4b5b366a chore(release): prepare v2.5.2-beta.9 local production build
b766a862 chore(release): build v2.5.2-beta.9 local production installer
```

---

# Result

本地 Beta.9 安装包已交付，等待用户覆盖更新后确认用量页不再有独立的 Antigravity CLI 卡片。

---

# Completed

2026-12-02 21:48（Asia/Singapore）
