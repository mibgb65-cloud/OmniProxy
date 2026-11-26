# TASK-20261126-008: 构建 v2.5.2-beta.2 本地生产安装包

## Status

Completed

## Created

2026-11-26 (Asia/Singapore)

## Request

提交额度刷新修复，构建新的 Beta 生产版本供用户本地覆盖更新，更新任务记录并准备正式发布。

## Goal

交付包含 Google 过期额度窗口修复的 Windows amd64 生产安装包与 SHA256，更新后续正式发布说明。

## Analysis

- 只读核对 GitHub：`v2.5.1` 仍是已公开正式版，不能覆盖。同一版本线的下一次本地测试从 `v2.5.2-beta.1` 升级至 `v2.5.2-beta.2`，后续正式发布目标为 `v2.5.2`。
- 修复已在 `130f479e` 提交，任务记录已在 `563df671` 归档。本次不改功能逻辑。相对 Beta.1 无新迁移；从 `v2.5.1` 首次升级仍会应用迁移 `055`。

## Implementation Plan

1. 同步应用、前端及 Windows 产品版本字符串；保持 PE 数字版本与 NSIS 基础版本不变。提交 Beta 说明与正式版草稿。
2. 执行项目生产质量门、NSIS 打包、版本资源及 SHA256 校验；安装包输出到独立目录，不覆盖 Beta.1。
3. 记录结果，回填修复任务与当前看板。本次不签名、不安装、不启动、不打标签、不推送。

## Implementation Result

- 应用／前端版本是 `2.5.2-beta.2`；Windows 固定版本保持 `2.5.2.0`，NSIS 基础版本保持 `2.5.2`。
- 本地 Windows amd64 安装包：`release-assets/v2.5.2-beta.2/OmniProxy-Setup-v2.5.2-beta.2-windows-amd64.exe`（21,640,625 字节），附同名 `.sha256`；签名状态 `NotSigned`。
- SHA256：`bbb2d1318d694f2039c91acc411125c6f7a96eea67a77f3a008992752ac628f2`。
- 新增 Beta.2 中英说明，并在 `docs/releases/v2.5.2.md` 正式版草稿加入额度刷新修复；未更改已公开的 `v2.5.1`。

## Verification

- `VITEST_MAX_WORKERS=4` 下运行 `scripts/build-release.ps1 -Version v2.5.2-beta.2 -OutputDirectory release-assets/v2.5.2-beta.2`，退出码 0。日志：`tmp/release-v2.5.2-beta.2-20261126.log`。
- 格式、Lint（2 条既有 ESLint 警告）、类型检查、Go 全量、Vitest 164 文件／1009 项、Windows amd64 生产编译及 NSIS 打包均通过。
- 对分发目录的安装器独立复验 Windows 版本资源、产品身份和 SHA256；Beta.1 原包的校验也仍通过。
- 没有安装、启动应用或使用真实账号；没有打标签、推送、发布。

## 正式发布前验收

1. 从托盘完全退出旧版并备份数据目录，覆盖安装到原程序目录，保留原数据位置。
2. 确认「关于」显示 `2.5.2-beta.2`。手动刷新受影响的 Google 账号：如果上游返回新比例但没返回重置时间，应显示「时间待确认」，而不是复用过期倒计时。
3. 本地确认后再切换到 `2.5.2` 正式版，更新发布草稿的最终变更范围，按仓库流程进行 GitHub 托管构建、签名与摘要校验。不使用本地未签名包替代公开资产。

## Git

- `130f479e` — `fix(quota): 不再保留 Google 已过期的额度窗口`
- `0d8832ce` — `chore(release): 准备 v2.5.2-beta.2 本地生产构建`

## Result

本地 Beta.2 生产安装包已交付；等待覆盖更新及真实账号验收，正式版仍为草稿。

## Completed

2026-11-26 21:02 (Asia/Singapore)
