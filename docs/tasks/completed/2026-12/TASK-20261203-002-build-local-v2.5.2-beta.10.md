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

- 已创建任务记录，版本与发布说明提交为 `d39f9f59`。
- `scripts/build-release.ps1` 一次通过：完整质量门、NSIS 打包、Windows 版本资源与发布资产校验。
- `build/windows/info.json` 由脚本重写后带 CRLF，已改回 LF；`generate:icons` 顺带重写了两个
  图标资源（与本次变更无关），已还原。

---

# Implementation Result

- 本地 Windows amd64 生产安装包：
  `release-assets/v2.5.2-beta.10/OmniProxy-Setup-v2.5.2-beta.10-windows-amd64.exe`
  （21,716,574 字节），附同名 `.sha256`。安装器未签名（`NotSigned`）。
- SHA256：`407b6041be0dc134d983a9a31a414e3b93ed3946d6f3cb58c7c32b6c43d3877c`（独立复算一致）。
- 应用与前端版本 `2.5.2-beta.10`，Windows 数字资源 `2.5.2.0`，NSIS 基础版本 `2.5.2`。
- 包含 [TASK-20261203-001](TASK-20261203-001-independent-mode-balance-rotation.md)
  与 [TASK-20261202-011](../completed/2026-12/TASK-20261202-011-merge-cli-usage-into-records.md)。
- 迁移版本 `058`（与 Beta.9 相同，无新增迁移）。

## Local Upgrade

1. 托盘完全退出旧版并备份数据目录，覆盖安装到原程序目录并保留数据位置。
2. 「关于」确认 `2.5.2-beta.10`；首发启动会应用迁移 `058`（若此前未装 Beta.9）。
3. 在独立模式下发几次 Codex 请求，观察账号卡片：额度应在多个账号上一起下降；
   请求明细可看到每次实际使用的账号。

---

# Verification

## Tests

- [x] Unit Tests：Go 全量（`task verify` 内）
- [x] Integration Tests：`TestBalancedRotationDistributesDecoratedModelsInIndependentMode`
- [ ] E2E Tests：N/A（真实账号的额度分摊由用户本机观察）

## Quality Checks

- [x] Format
- [x] Lint
- [x] Type Check
- [x] Test
- [x] Build
- [x] Verify

## Verification Result

```text
pwsh -File scripts/build-release.ps1 -Version v2.5.2-beta.10 -OutputDirectory release-assets/v2.5.2-beta.10
EXIT=0
```

- 日志 `.gotmp/release-v2.5.2-beta.10.log`：格式检查、`go vet`、`staticcheck`、ESLint、类型检查、
  Go 全量、Vitest `165 passed (165)` / `1015 passed (1015)`、Windows 生产编译、NSIS 打包、
  Windows 版本资源校验、发布资产校验。
- 独立复算安装包 SHA256 与 `.sha256` 一致；`Get-AuthenticodeSignature` 为 `NotSigned`。
- 未运行安装器或应用，未打标签、推送或公开发布。

---

# Documentation

- [x] `docs/releases/v2.5.2-beta.10.md`
- [x] `docs/releases/v2.5.2.md`
- [x] `docs/plans/CURRENT.md`

---

# Deviations

- `scripts/set-release-version.ps1` 重写 `build/windows/info.json` 时产生 CRLF，提交前已改回 LF。
- 构建过程顺带重写了 `icons.icns`／`icon.ico`，与本次变更无关，已还原为仓库版本。

---

# Git

## Commit

```text
5d91fb51 fix(routing): keep same-pool candidates for decorated model ids
d39f9f59 chore(release): prepare v2.5.2-beta.10 local production build
57d0b04d chore(release): build v2.5.2-beta.10 local production installer
```

---

# Result

本地 Beta.10 安装包已交付，等待用户覆盖更新后确认独立模式下多个账号一起分摊请求。

---

# Completed

2026-12-03 09:10（Asia/Singapore）
