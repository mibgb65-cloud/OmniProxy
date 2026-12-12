# TASK-20261212-002: 打包 v2.5.2-beta.13 本地 Windows 安装版

## Status

In Progress

## Created

2026-12-12 09:03（Asia/Singapore）

## Request

提交代码，打包新的 Beta 版本，完成 Markdown 文档记录。

## Goal

交付包含 [Codex 网关模式切换](../completed/2026-12/TASK-20261212-001-codex-gateway-modes.md) 的 Windows amd64 本地安装包及校验文件，记录提交、升级变化和验证结果。

## Scope

应用版本、Windows 版本资源、双语发布说明、正式版草稿、生产构建、安装包校验、任务记录和看板。保留既有应用和用户数据，不安装或对外发布。

## Analysis

本地上一版为 `v2.5.2-beta.12`，新版本使用 `v2.5.2-beta.13`。功能提交 `e72ba2cd` 与归档 `b4ff7073` 已在 main。迁移 059 新增独立的 Codex 网关模式，升级默认保留全部模型。Windows 数字版本继续使用 `2.5.2.0`，安装器基础版本为 `2.5.2`。发布目录尚不存在。

沿用仓库本地发布脚本，输出到独立版本目录，保留历史安装包。发布脚本会重写 Windows 资源，打包后检查版本和无关的自动生成差异。

## Implementation Plan

1. 同步 Go、前端和 Windows 产品版本，新增双语发布说明并更新正式版草稿，提交版本准备。
2. 用 `scripts/build-release.ps1` 执行生产质量检查、NSIS 打包与资产检查。
3. 独立核对 Windows 版本、签名、安装包及 SHA256 文件，验证 058 到 059 的升级路径。
4. 更新本记录和 `docs/plans/CURRENT.md`，核查差异，完成提交与归档。

## Implementation Result

待构建。

## Verification

待验证。

## Git

待提交。

## Result

待完成。
