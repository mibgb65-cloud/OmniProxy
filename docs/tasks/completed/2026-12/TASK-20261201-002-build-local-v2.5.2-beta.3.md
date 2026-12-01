# TASK-20261201-002: 构建 v2.5.2-beta.3 本地生产安装包

## Status

Completed

## Created

2026-12-01（Asia/Singapore）

## Request

提交 Antigravity CLI 多账号池与用量统计，构建新版 Beta 供用户本地覆盖更新，并更新任务记录。

## Goal

交付包含该功能的 Windows amd64 Beta 安装包及 SHA256，不代为安装、启动、推送或公开发布。

## Analysis

- 功能提交 `7d14d2b3` 已在 `main`，任务已归档于 `b3855f6f`。现有本地更新包是
  `v2.5.2-beta.2`；本地和远端没有 `v2.5.2-beta.3` 标签，目标目录未使用。
- 延用生产 profile、Windows 数字版本 `2.5.2.0` 与 NSIS 安装身份。升级时新增
  SQLite 迁移 `056`，保留原数据库并添加独立 CLI 用量汇总。

## Implementation Plan

1. 同步源码、前端与 Windows 字符串版本为 `2.5.2-beta.3`，补中英发布说明并提交。
2. 调用仓库生产构建脚本跑完整质量门、NSIS 打包和版本资源／SHA256 验证。
3. 回填构建结果、原功能任务和看板，提交归档；覆盖更新由用户本机验收。

## Implementation Result

- 本地 Windows amd64 生产安装包：
  `release-assets/v2.5.2-beta.3/OmniProxy-Setup-v2.5.2-beta.3-windows-amd64.exe`
  （21,678,153 字节），附同名 `.sha256`。安装器未签名（`NotSigned`）。
- SHA256：`344fa1a30de1bf56357790080d6d860b80f2ad6847c27bf63cad6172e3929180`。
- 应用和前端版本 `2.5.2-beta.3`，Windows 数字资源 `2.5.2.0`，NSIS 基础版本仍为 `2.5.2`。
- 新增 Beta.3 中英说明，并更新 `v2.5.2` 正式版草稿。未覆盖旧包或变更已发布版本。

## Verification

- PowerShell 7 执行 `scripts/build-release.ps1 -Version v2.5.2-beta.3 -OutputDirectory release-assets/v2.5.2-beta.3`
  退出码 0（`VITEST_MAX_WORKERS=4`，日志 `tmp/release-v2.5.2-beta.3-20261201.log`）。
  格式、Lint（2 条既有 ESLint 警告）、类型检查、Go 全量、Vitest 166 文件／1012 项、
  Windows 生产编译和 NSIS 打包均通过。PowerShell 5.1 的首轮尝试因 UTF-8 无 BOM 解析失败，
  在修改或生成发布资产前退出。
- 对分发目录安装包独立复验 Windows 版本资源、产品身份及 SHA256；Beta.2 旧包 SHA256 仍匹配。
- 内存 SQLite 夹具应用迁移 `001`–`055`，填入模拟账号与累计用量，再应用 `056`：
  原账号与总计不变，CLI 汇总为空，`PRAGMA integrity_check` 为 `ok`。
- 未运行实际安装器或应用，未使用真实 Google 账号，未打标签、推送或发布。

## Local Upgrade

1. 从托盘完全退出旧版并备份数据目录。覆盖安装到原程序目录，保留原数据位置。
2. 在「关于」确认 `2.5.2-beta.3`。同步 Google 订阅模型、启动网关，从 Antigravity CLI
   入口打开项目发一轮请求，在「请求」核对账号，在「用量」核对 CLI 的请求数和 Token。
3. 若需回退，使用升级前数据备份，不让旧版程序写入已迁移的数据库。

## Git

- `7d14d2b3` — `feat(gateway): 接入 Antigravity CLI 多账号池与用量统计`
- `22d795ab` — `chore(release): 准备 v2.5.2-beta.3 本地生产构建`

## Result

本地 Beta.3 安装包和校验文件已交付，等待用户覆盖更新及真实账号验收。

## Completed

2026-12-01（Asia/Singapore）
