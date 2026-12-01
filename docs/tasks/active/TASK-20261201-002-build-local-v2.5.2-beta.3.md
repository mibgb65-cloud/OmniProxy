# TASK-20261201-002: 构建 v2.5.2-beta.3 本地生产安装包

## Status

In Progress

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
