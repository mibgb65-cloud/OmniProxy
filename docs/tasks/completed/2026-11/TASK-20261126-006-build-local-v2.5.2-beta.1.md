# TASK-20261126-006: 构建 v2.5.2-beta.1 本地生产安装包

## Status

Completed

## Created

2026-11-26 (Asia/Singapore)

## Request

提交 Google 账号页改动，构建新 Beta 生产版供用户本地更新，更新任务记录，并准备正式发布。

## Goal

交付包含订阅档位分组、启停修复及档位偏好的 Windows amd64 生产安装包与 SHA256，准备后续正式发布说明，不代用户安装或公开发布。

## Analysis

- `gh api .../releases/latest` 与远端标签均确认 `v2.5.1` 已正式公开，不能覆盖。SemVer 下 `v2.5.1-beta.2` 低于已公开的 `v2.5.1`；改选可从该正式版升级的 `v2.5.2-beta.1`，目标正式版本为 `v2.5.2`。
- 功能实现已提交 `8342c792`，任务记录已提交 `e2719e05`；本次准备版本和安装包，不改功能实现。
- 新增的迁移 `055` 为 Google 优先档位添加默认「不指定档位」的字段，升级前仍需一致性备份；不迁移数据目录。

## Implementation Plan

1. 同步应用、前端和 Windows/NSIS 版本资源，准备本地 Beta 发布说明及 `v2.5.2` 正式版草稿后提交。
2. 运行项目发布脚本，执行生产质量门、NSIS 打包、版本资源及 SHA256 校验。保留原已发布资产和无关未跟踪文件。
3. 更新本任务、Google 功能任务与当前看板，记录包路径、校验值和本地验收步骤。仅本地交付，不签名、不安装、不启动、不打标签、不推送。

## Implementation Result

- 应用与前端版本为 `2.5.2-beta.1`，Windows 固定版本为 `2.5.2.0`，NSIS 基础版本为 `2.5.2`。
- Windows amd64 本地生产安装包：`release-assets/v2.5.2-beta.1/OmniProxy-Setup-v2.5.2-beta.1-windows-amd64.exe`（21,637,150 字节），附同名 `.sha256`。签名状态 `NotSigned`。
- SHA256：`ee15a4fe0b30dfb8a322f7ddac00dae1f30069e3b181f3378c0e949031ae9592`。
- 已准备 `docs/releases/v2.5.2-beta.1.md` 和 `docs/releases/v2.5.2.md` 中英说明；正式版仍为草稿。

## Verification

- 以 `VITEST_MAX_WORKERS=4` 执行 `scripts/build-release.ps1 -Version v2.5.2-beta.1 -OutputDirectory release-assets/v2.5.2-beta.1`，退出码 0。日志：`tmp/release-v2.5.2-beta.1-20261126.log`。
- 完整质量门通过：格式、Lint（两条既有 ESLint 警告）、类型检查、Go 全量、Vitest 164 文件／1009 项、Windows amd64 生产编译。
- NSIS 安装器构建通过；对分发目录中的安装器独立复验 Windows 版本资源、产品身份和 SHA256 均通过。
- 未运行安装器、未启动生产应用、未操作真实账号；未生成 Git 标签、推送或启动公开发布。

## 正式发布前验收

1. 从托盘完全退出旧版，备份数据目录（含 SQLite WAL 的一致性备份），覆盖安装到原程序目录并保留当前数据位置。
2. 「关于」应显示 `2.5.2-beta.1`，原有账号和设置应可读取。验证 Google 两种视图的档位分组、停用后不参与新请求、以及首选档不可用时回退，并在请求记录中核对实际账号。
3. 验收后另行切换到 `2.5.2`，更新草稿的最终变更范围，按仓库发布流程运行托管构建、签名与摘要复验；本地未签名 Beta 不作为公开发布资产。已公开的 `v2.5.1` 保持原样。

## Git

- `8342c792` — `feat(account): 支持 Google 订阅档位分组与优先使用`
- `d5484307` — `chore(release): 准备 v2.5.2-beta.1 本地生产构建`

## Result

本地 Beta 生产安装包已交付；等待用户覆盖更新验收后再准备正式发布操作。

## Completed

2026-11-26 16:56 (Asia/Singapore)
