# TASK-20261224-002: 打包 v2.5.2-beta.17 本地 Windows 安装版

## Status

Completed

## Created

2026-12-24 16:34

## Request

用户要求：构建新的 beta 版本，提交代码，随后推送到远端仓库发布新的稳定版本。

## Goal

交付包含跨电脑迁移包（TASK-20261224-001，`d144f3077`）的 Windows amd64 本地安装包
及校验文件，记录版本、升级说明和验证结果。

## Background

上一版本为 `v2.5.2-beta.16`（版本准备 `3fe0284f3`，归档 `9beb80bef`）。本次迁移功能提交
`d144f3077` 与归档 `a85c06cc2` 已在 main，无新增数据库迁移。新版本使用
`v2.5.2-beta.17`，Windows 数字版本继续为 `2.5.2.0`，NSIS 基础版本为 `2.5.2`。

## Scope

- 同步 Go、前端与 Windows 产品版本为 `2.5.2-beta.17`。
- 新增双语发布说明 `docs/releases/v2.5.2-beta.17.md`，更新 `docs/releases/v2.5.2.md` 草稿。
- 运行 `scripts/build-release.ps1` 完成质量门、NSIS 打包和资产校验。
- 独立核对安装器版本、SHA256 与产物，更新任务记录和看板。
- 不安装、不启动应用；不创建标签、推送或公开发布（由正式版任务处理）。

## Out of Scope

- 不修改功能代码或数据库迁移。
- 不替用户执行本地覆盖安装。
- 不在本任务推送远端或发布稳定版。

---

# Analysis

## Related Modules

- `internal/version/version.go`
- `frontend/package.json`
- `build/windows/info.json`
- `docs/releases/v2.5.2-beta.17.md`
- `docs/releases/v2.5.2.md`
- `scripts/build-release.ps1`

## Risks

Low。仅版本、说明与打包，无代码行为变更。

---

# Implementation Plan

1. 创建任务记录与 Beta.17 发布说明，更新版本文件和正式版草稿，提交版本准备。
2. 运行 `scripts/build-release.ps1 -Version v2.5.2-beta.17 -OutputDirectory release-assets/v2.5.2-beta.17`。
3. 独立复验 Windows 版本元数据、SHA256、产物摘要与历史安装包保留情况。
4. 填写任务记录、更新 `docs/plans/CURRENT.md`，提交并归档。

---

# Progress

- 2026-12-24 16:34：建立任务记录与 Beta.17 发布说明，更新版本文件，版本准备提交 `5cb0aab38`。
- 2026-12-24 16:35–16:55：首次打包时系统负载导致前端多个组件测试 5 秒超时失败；中止后单独复跑失败文件通过，重试完整流程。
- 2026-12-24 17:04：`scripts/build-release.ps1` 完整质量门、NSIS 打包、Windows 版本资源与发布资产校验全部通过（EXIT=0），日志 `/tmp/release-beta17b.log`。
- 2026-12-24 17:05：独立复验元数据与 SHA256，确认 Beta.16 安装包保留且摘要不变；还原打包脚本自动重写的图标、`info.json` 换行与脚本 BOM 改动。

---

# Implementation Result

### 版本和发布说明

- `internal/version/version.go`、`frontend/package.json` 与 `build/windows/info.json` 的产品版本同步为 `2.5.2-beta.17`。Windows 数字版本保持 `2.5.2.0`，NSIS 基础版本保持 `2.5.2`。
- 新增 [Beta.17 双语发布说明](../../../releases/v2.5.2-beta.17.md)，记录跨电脑迁移包；更新 [v2.5.2 正式版草稿](../../../releases/v2.5.2.md) 的功能清单与比较范围。

### 本地构建产物

- 安装包 `release-assets/v2.5.2-beta.17/OmniProxy-Setup-v2.5.2-beta.17-windows-amd64.exe`，21,911,651 字节，未签名（`NotSigned`）。
- 校验文件 `OmniProxy-Setup-v2.5.2-beta.17-windows-amd64.exe.sha256`，SHA256 为 `0f08f4898d9b5d3d3b3e26e213c3a1f867db5130bdfb63b343e12f0abb435555`。
- 历史 Beta.16 安装包保留，SHA256 仍为 `c04d6f0d94dbff635bd4290c0db5990e7010d178c8dc23e6f4f631bee6b80dc5`。
- `go version -m bin/omniproxy.exe` 确认为 `go1.26.2`。

### 升级与验收

1. 从托盘完全退出 OmniProxy，备份数据目录，覆盖安装到原程序目录并保留原数据位置。本版本无新增数据库迁移。
2. 在「关于」确认版本为 `2.5.2-beta.17`。
3. 打开「设置 → 数据存储 → 迁移到新电脑」，旧电脑导出迁移包，新电脑预览并导入。

---

# Verification

## Tests

- [x] Unit Tests（随 `task --force verify` 全量执行）
- [x] Integration Tests（迁移包跨 profile DPAPI 测试）
- [ ] E2E Tests

## Quality Checks

- [x] Format
- [x] Lint
- [x] Type Check
- [x] Test
- [x] Build
- [x] Verify

## Verification Result

```powershell
powershell -NoProfile -File scripts/build-release.ps1 -Version v2.5.2-beta.17 -OutputDirectory release-assets/v2.5.2-beta.17
```

- 退出码 0；日志 `/tmp/release-beta17b.log`。脚本执行 `task --force verify` 与 `task --force package`：前端 167 文件／1024 项测试、Go 全部包、Windows production 构建、NSIS 打包均通过。
- 独立复跑 `test-windows-metadata.ps1` 与 `verify-release-assets.ps1` 均通过；安装包 SHA256 与 `.sha256` 文件及构建输出一致；Authenticode 状态为 `NotSigned`。
- 未安装或启动应用；未创建标签、推送或公开发布。

---

# Documentation

已同步 Beta.17 发布说明、v2.5.2 正式版草稿和 [当前状态](../../../plans/CURRENT.md)。

---

# Deviations

首次完整打包因系统负载出现前端组件测试 5 秒超时，未改代码；重试后同一提交完整通过。脚本临时添加 UTF-8 BOM 以兼容 Windows PowerShell 5.1，打包后已还原；脚本自动重写的图标、`info.json` 换行已还原为提交内容，工作区无残留差异。

---

# Git

- `d144f3077` 跨电脑加密迁移包。
- `a85c06cc2` 记录迁移包提交哈希。
- `5cb0aab38` Beta.17 版本、说明和任务准备。

---

# Result

本地 Windows amd64 Beta.17 安装包与 SHA256 文件已生成并复验，待用户本地覆盖更新验收。

---

# Completed

2026-12-24 17:05
