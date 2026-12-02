# TASK-20261202-004: 构建 v2.5.2-beta.5 本地生产安装包

## Status

Completed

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

- 已创建任务记录，版本与发布说明提交为 `acc00e06`。
- `scripts/build-release.ps1` 一次通过：完整质量门、NSIS 打包、Windows 版本资源与发布资产校验。
- `build/windows/info.json` 由脚本重写后带 CRLF，已按仓库规定改回 LF 再提交。

---

# Implementation Result

- 本地 Windows amd64 生产安装包：
  `release-assets/v2.5.2-beta.5/OmniProxy-Setup-v2.5.2-beta.5-windows-amd64.exe`
  （21,696,265 字节），附同名 `.sha256`。安装器未签名（`NotSigned`）。
- SHA256：`4ac7ed2768283b3d9fa6ff05f99596ea1317b494c541c1ac90b7e705fcc533be`（独立复算一致）。
- 应用与前端版本 `2.5.2-beta.5`，Windows 数字资源 `2.5.2.0`，NSIS 基础版本仍为 `2.5.2`。
- 包含 [TASK-20261202-003](../completed/2026-12/TASK-20261202-003-routing-modes-and-model-exposure.md)
  的路由模式与模型开关；新增迁移 `057`（纯追加，首次启动执行，迁移版本 `057`）。
- 新增 Beta.5 中英说明，并同步更新 `v2.5.2` 正式版草稿（新功能与迁移说明）。
  未覆盖旧包、未变更已发布版本。

## Local Upgrade

1. 从托盘完全退出旧版并备份数据目录（本机为 `D:\OmniPProxy-data`）。
   覆盖安装到原程序目录，保留原数据位置；首次启动自动执行迁移 `057`。
2. 在「关于」确认 `2.5.2-beta.5`；打开「路由 → 默认映射」，确认列表仍是聚合名称，
   切到「模型独立」一次确认每行带 `(服务商名)`，再切回「模型聚合」。
3. 关闭一个模型：确认它从客户端模型列表（例如 Codex）消失、直接调用返回 `model_disabled`（403），
   然后重新开启；切换模式后请让受管客户端重新读取模型目录。
4. 若需回退：本版本新增迁移 `057` 为纯追加，旧程序可继续读取同一数据库；仍建议保留升级前备份。

---

# Verification

## Tests

- [x] Unit Tests：Go 全量（`task verify` 内）
- [x] Integration Tests：N/A（本任务不新增集成测试）
- [x] E2E Tests：N/A（真实安装与客户端验收由用户本机执行）

## Quality Checks

- [x] Format
- [x] Lint
- [x] Type Check
- [x] Test
- [x] Build
- [x] Verify

## Verification Result

```text
pwsh -File scripts/build-release.ps1 -Version v2.5.2-beta.5 -OutputDirectory release-assets/v2.5.2-beta.5
EXIT=0
```

- 日志 `.gotmp/release-v2.5.2-beta.5.log`：版本一致性校验（Windows 数字版本 `2.5.2.0`）、
  格式检查、`go vet`、`staticcheck`、ESLint（2 条既有警告）、类型检查、Go 全量、
  Vitest `166 passed (166)` / `1016 passed (1016)`、Windows 生产编译、NSIS 打包、
  Windows 应用与安装器版本资源校验、发布资产校验。
- 独立复算安装包 SHA256 与 `.sha256` 一致；安装器状态为 `NotSigned`。
- 未运行安装器或应用，未使用真实账号，未打标签、推送或公开发布。

---

# Documentation

- [x] `docs/releases/v2.5.2-beta.5.md`
- [x] `docs/releases/v2.5.2.md`
- [x] `docs/plans/CURRENT.md`
- [x] `docs/tasks/completed/2026-12/`（本记录归档）

---

# Deviations

- `scripts/set-release-version.ps1` 用 `ConvertTo-Json` 重写 `build/windows/info.json`，
  产生 CRLF，与 `.gitattributes` 的 LF 约定冲突；提交前已改回 LF，内容只有 `ProductVersion` 一行变化。

---

# Git

## Commit

```text
9e9d2ec3 feat(routing): add aggregate/independent modes and global model switches
34703187 docs(tasks): record routing mode and model switch task
acc00e06 chore(release): prepare v2.5.2-beta.5 local production build
29d8fac1 chore(release): build v2.5.2-beta.5 local production installer
```

---

# Result

本地 Beta.5 安装包与校验文件已交付，等待用户覆盖更新后确认版本、两种路由模式与模型开关。

---

# Completed

2026-12-02 17:05（Asia/Singapore）
