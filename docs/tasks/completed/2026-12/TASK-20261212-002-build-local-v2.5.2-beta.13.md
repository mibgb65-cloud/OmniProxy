# TASK-20261212-002: 打包 v2.5.2-beta.13 本地 Windows 安装版

## Status

Completed

## Created

2026-12-12 09:03（Asia/Singapore）

## Request

提交代码，打包新的 Beta 版本，完成 Markdown 文档记录。

## Goal

交付包含 [Codex 网关模式切换](TASK-20261212-001-codex-gateway-modes.md) 的 Windows amd64 本地安装包及校验文件，记录提交、升级变化和验证结果。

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

### 版本和发布说明

- `internal/version/version.go`、`frontend/package.json` 与 `build/windows/info.json` 的产品版本同步为 `2.5.2-beta.13`。保留 Windows 数字版本 `2.5.2.0` 和 NSIS 基础版本 `2.5.2`。
- 补充 [Beta.13 双语发布说明](../../../releases/v2.5.2-beta.13.md) 和 [v2.5.2 正式版草稿](../../../releases/v2.5.2.md)，说明模型命名、同池平衡、升级与兼容性。已在生产前端资源中核对本版说明和两种模式的绑定。

### 本地构建产物

- 安装包 `release-assets/v2.5.2-beta.13/OmniProxy-Setup-v2.5.2-beta.13-windows-amd64.exe`，21,785,465 字节，未签名（`NotSigned`）。
- 校验文件与安装器同目录，文件名为 `OmniProxy-Setup-v2.5.2-beta.13-windows-amd64.exe.sha256`。
- 安装包 SHA256 为 `f16d337657168eeb611c15f6059d69009f0cd6a6f10ff0e1793dbc37bead5272`。
- 产物保存在 Git 忽略的本地目录。已核对历史 Beta.12 的摘要，旧版安装包原样保留。

### 升级与验收

1. 完全退出托盘中的旧版并备份数据目录，覆盖安装到原程序目录，保留原数据位置。首次启动执行迁移 `059`，请勿让旧版写入已升级的数据库。
2. 在「关于」确认版本和更新说明。打开「网关 → 本地 Agent → Codex」，初始应为「全部模型」。OpenAI 使用原名，第三方标注服务商。
3. 切到「官方模式」，只使用已登录的 Codex 账号和官方模型。若原来只勾选第三方，使用「一键配置」重新选择。再切回「全部模型」，确认账号页轮换偏好保留。已打开的 Codex 可能需重启以加载菜单。

## Verification

- 通过临时 Go overlay 用项目迁移器创建 `058` 数据库，分别设置队列与平衡偏好。两组升级到 `059` 均默认 `all`，切换 `all → official → all` 后重复打开数据库。每次均保留轮换偏好、WebSocket 和自动激活开关、上游基址、全局独立路由、关闭的模型、模拟账号及目录。非法模式被数据库约束拒绝，完整性检查均返回 `ok`。测试日志位于 `.gotmp/qa-v2.5.2-beta.13/upgrade.log`。

### Verification Result

```powershell
pwsh -NoProfile -File scripts/build-release.ps1 -Version v2.5.2-beta.13 -OutputDirectory release-assets/v2.5.2-beta.13
```

- 退出码 0，日志位于 `.gotmp/release-v2.5.2-beta.13.log`。脚本执行 `task --force verify` 和 `task --force package`，格式、静态检查、类型检查、Go 全量、前端 165 个文件 1017 项测试、Windows 生产构建和 NSIS 打包均通过。ESLint 有两条原有的 Fast Refresh 警告，Vite 提示主包较大。
- 独立复跑 `test-windows-metadata.ps1` 和 `verify-release-assets.ps1` 均通过。Windows 原生版本 API 确认应用产品字符串为 `2.5.2-beta.13`，安装器为 `2.5.2`，两者数字版本均为 `2.5.2.0`。安装包 SHA256 与校验文件及构建输出一致。
- 只读解压 NSIS 数据块，确认内含的 25,309,696 字节应用与 `bin/omniproxy.exe` 逐字节相同。`go version -m` 确认 `windows/amd64` 和 `production`。核对应用已嵌入最新前端、双语发布说明、Codex 模式开关和迁移 `059`。
- 未安装或启动应用，未使用真实账号测试，未创建标签、推送或公开发布。

## Documentation

已同步 Beta.13 发布说明、正式版草稿和 [当前状态](../../../plans/CURRENT.md)。

## Deviations

打包脚本重写图标和 Windows 版本文件换行。经检查仅还原这些自动生成的变化，两个图标的 SHA256 与构建前一致，Windows 产品版本保持 Beta.13。

## Git

- `e72ba2cd` Codex 网关模式实现。
- `b4ff7073` 功能任务归档。
- `24bea055` Beta.13 版本、说明和任务准备。

## Result

本地 Windows amd64 Beta.13 安装包和 SHA256 文件已生成并复验。真实覆盖安装和客户端加载仍待实机验收。

## Completed

2026-12-12 09:13（Asia/Singapore）
