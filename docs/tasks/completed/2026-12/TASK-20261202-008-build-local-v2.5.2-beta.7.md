# TASK-20261202-008: 构建 v2.5.2-beta.7 本地生产安装包

## Status

Completed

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

- 已创建任务记录，版本与发布说明提交为 `c7a5ad4a`。
- `scripts/build-release.ps1` 一次通过：完整质量门、NSIS 打包、Windows 版本资源与发布资产校验。
- `build/windows/info.json` 由脚本重写后带 CRLF，已按仓库规定改回 LF 再提交。

---

# Implementation Result

- 本地 Windows amd64 生产安装包：
  `release-assets/v2.5.2-beta.7/OmniProxy-Setup-v2.5.2-beta.7-windows-amd64.exe`
  （21,704,633 字节），附同名 `.sha256`。安装器未签名（`NotSigned`）。
- SHA256：`989fbb508d958906466c009ff6b9e0b0248fd4b87426bf7a044f731273f1adb9`（独立复算一致）。
- 应用与前端版本 `2.5.2-beta.7`，Windows 数字资源 `2.5.2.0`，NSIS 基础版本 `2.5.2`。
- 包含 [TASK-20261202-007](../completed/2026-12/TASK-20261202-007-workbuddy-harness-effort.md)：
  WorkBuddy 模型在 DeepSeek Harness 中按账号目录声明推理档位（含 `xhigh`）。
- 无新增数据库迁移，迁移版本保持 `057`。

## Local Upgrade

1. 托盘完全退出旧版并备份数据目录，覆盖安装到原程序目录并保留数据位置。
2. 「关于」确认 `2.5.2-beta.7`；打开「网关 → DeepSeek Harness」，应用一次接入
   （或「重新读取并应用」）以重写 profile 里的档位声明。
3. 重启 DeepSeek Harness，选择 WorkBuddy 模型，确认 Effort 菜单出现，
   并在「请求」确认所选档位被记录。

---

# Verification

## Tests

- [x] Unit Tests：Go 全量（`task verify` 内）
- [x] Integration Tests：N/A（本任务不新增集成测试）
- [ ] E2E Tests：N/A（真实客户端与上游由用户本机验收）

## Quality Checks

- [x] Format
- [x] Lint
- [x] Type Check
- [x] Test
- [x] Build
- [x] Verify

## Verification Result

```text
pwsh -File scripts/build-release.ps1 -Version v2.5.2-beta.7 -OutputDirectory release-assets/v2.5.2-beta.7
EXIT=0
```

- 日志 `.gotmp/release-v2.5.2-beta.7.log`：格式检查、`go vet`、`staticcheck`、ESLint（2 条既有警告）、
  类型检查、Go 全量、Vitest `166 passed (166)` / `1016 passed (1016)`、Windows 生产编译、
  NSIS 打包、Windows 版本资源校验、发布资产校验。
- 独立复算安装包 SHA256 与 `.sha256` 一致；安装器状态 `NotSigned`。
- 未运行安装器或应用，未打标签、推送或公开发布。

---

# Documentation

- [x] `docs/releases/v2.5.2-beta.7.md`
- [x] `docs/releases/v2.5.2.md`
- [x] `docs/plans/CURRENT.md`

---

# Deviations

- `scripts/set-release-version.ps1` 重写 `build/windows/info.json` 时产生 CRLF，提交前已改回 LF。

---

# Git

## Commit

```text
0d6d6f83 feat(agentconfig): declare reasoning efforts for workbuddy models in harness
c7a5ad4a chore(release): prepare v2.5.2-beta.7 local production build
```

---

# Result

本地 Beta.7 安装包已交付，等待用户覆盖更新后确认 Harness 中 WorkBuddy 模型的 Effort 菜单。

---

# Completed

2026-12-02 19:58（Asia/Singapore）
