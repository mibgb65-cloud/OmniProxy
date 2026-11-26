# TASK-20261126-007: 修复 Google 额度刷新后仍显示过期重置时间

## Status

Completed

## Created

2026-11-26 (Asia/Singapore)

## Request

修复 Google / Antigravity 账号刷新额度后，第三方模型的 5 小时窗口仍显示「待刷新」的问题。

## Goal

成功刷新但未提供新重置时间时，不再把已过期的旧重置时间关联到新额度，也不把已跨重置窗口的旧比例当成新额度。

## Analysis

- 上轮只读核对显示，截图中 4 个 Ultra 20x 账号在 20:28–20:30 都有新快照；其中两个第三方 5h 窗口仍保留当天 02:36 的重置时间，与最新的 Gemini 窗口共存。
- 根因在后端合并：补齐缺失的重置时间或比例时，不区分旧窗口在本次读取时是否已经结束。仅修改前端提示会继续保存错误的新旧组合，配额总览仍受影响。
- 用新快照的读取时间判断到期，避免本地读取时间及延迟写入影响合并；保留合法的同窗留存，不新增定时轮询或数据库迁移。

## Implementation Plan

1. 成功获取部分新数据时，已过期窗口不补旧比例与旧重置时间，仍保留缺失窗口和分组的结构；上游明确提供的数据不篡改。整份为空或失败仍保持历史快照与原刷新时间。
2. 覆盖实际现象、过期边界、分组／窗口缺失、重置时间未经确认而后来补充的情形，并核对仍未到期的留存与路由保护。
3. 更新额度文档，执行专项测试及 `task verify`，记录实际验证范围。

## Implementation Result

- 以新快照的采集时间判断旧窗口是否已结束；过期后不再用旧比例或旧重置时间补齐本次数据。缺失的分组／窗口保留其名称，但已过期的数据不带入新快照。
- 如果上游给了新的重置时间，只有确定同一窗口才能继承旧比例。未到期的同窗仍可正常留存；整份空响应或请求失败仍保留历史结果。上游明确提供的重置时间不会被本地改写。
- 修复会在下一次成功获取部分或完整额度快照时刷新持久化结果，不改数据库结构、不增加轮询。

## Verification

- `go test ./internal/application/googlesubscription ./internal/provider/antigravity ./internal/application/gateway -run 'Test(Google|Quota|AccountModelsReject)' -count=1` 通过。模拟上游仅返回新 100% 的场景，确认返回值和 SQLite 快照都不带旧重置时间。
- `VITEST_MAX_WORKERS=4` 下运行 `task --force verify DEV=true BIN_DIR=tmp/verify-google-quota-expired-reset` 退出 0；格式、Lint（两条既有 ESLint 警告）、类型检查、Go 全量、Vitest 164 文件／1009 项、Windows amd64 开发版构建均通过。
- `git diff --check` 通过。未启动应用、未访问真实上游、未重新打包现有 Beta。

## Documentation

- 更新 `docs/product/GOOGLE_SUBSCRIPTION.md` 的历史留存与窗口判断规则。

## Git

- `130f479e` — `fix(quota): 不再保留 Google 已过期的额度窗口`

## Result

修复已本地提交。`v2.5.2-beta.1` 安装包不含此修复；后续 [TASK-20261126-008](TASK-20261126-008-build-local-v2.5.2-beta.2.md) 已交付包含修复的 `v2.5.2-beta.2` 本地生产包，生产质量门、NSIS、版本资源与 SHA256 通过。仍需使用真实账号覆盖更新后复验。

## Completed

2026-11-26 (Asia/Singapore)
