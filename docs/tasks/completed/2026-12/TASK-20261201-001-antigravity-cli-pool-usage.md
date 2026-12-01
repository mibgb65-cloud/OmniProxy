# TASK-20261201-001: Antigravity CLI 多账号池与用量统计

## Status

Completed

## Created

2026-12-01（Asia/Singapore）

## Request

为 Antigravity CLI（`agy`）接入 OmniProxy 的 Google 订阅多账号池，并单独记录和展示 CLI 用量。

## Scope

- 使用独立客户端身份和本地接入 Key，复用已有 Google 订阅路由与额度策略。
- 通过显式启动命令启用 CLI 接入，保留普通 `agy` 的原有行为。
- 在请求明细和用量页区分 CLI 和桌面端，以网关观测到的上游用量为准。
- 不读取会话正文、不补录绕过网关的历史，不修改 Google 登录。

## Analysis

- 本机 `agy 1.5.21` 在 Enterprise Gateway 环境变量模式下需要显式指定 Pro、Flash、
  Flash Lite 档位，才能通过 checkpoint 模型校验。用假网关实测无需改客户端文件，
  CLI 会向指定前缀发送 OpenAI Chat SSE 请求，因此不引入 Gemini 原生协议桥。
- CLI 应使用独立 Key 和固定前缀，并且只使用 Google 订阅账号。发布实际可路由的订阅
  模型；复用网关现有的家族模型／档位解析、选路、额度预判及失败切换。
- 全局统计已有准确的请求差值口径；单独持久化 CLI 汇总，明细淘汰不减少累计。

## Implementation Plan

1. 固定 CLI 入口和订阅路由范围，添加隔离的 Windows 启动入口。
2. 按已鉴权的客户端身份持久化 CLI 请求数和上报的 Token，前端展示汇总和请求归属。
3. 验证鉴权、协议、选路与计数；用临时目录和假上游验证已安装 `agy`。

## Implementation Result

- Windows 网关页新增「选择目录并启动 CLI」，只在新控制台进程注入官方网关参数、本机 Key 和 Google
  订阅模型档位。不改现有配置、Shell 或账号授权，也不需要安装 CA。
- `/agy` 有独立鉴权归属，复用 Chat SSE、原生订阅模型解析、同池候选、额度预判和故障切换。
  不继承其他提供商、Google API Key 和全局别名；换成具体推理档位后按实际型号重新求候选账号。
- 迁移 `056` 增加持久化客户端用量。「用量」显示 CLI 请求、输入、输出、缓存和完整上报比例；
  请求详情区分 CLI 和桌面端。统计只记录经过网关的请求，重复快照和重试不叠加请求次数。

## Verification

- 本机 `agy 1.5.21` 在隔离临时 HOME、假密钥和假上游下完成流式对话。验证覆盖 CLI 用户设置
  原本为自定义 Gemini API 模式、桌面配置存在其他模型目录时仍使用本进程的网关接入。
- Go 集成测试验证无 Key 禁止访问、拒绝桌面 Key、隐藏 API Key 模型、订阅账号 A 收到 429 后
  切换到 B、流式用量只记一次，另验证实际模型档位资格、未知用量和明细清理后的累计。
- 前端专项 3 文件／6 项通过，覆盖用户显式启动／取消、错误反馈、CLI 与桌面端归属、用量和未知缓存展示。
- `VITEST_MAX_WORKERS=4 task --force verify DEV=true BIN_DIR=tmp/verify-agy` 通过：
  格式、Lint（2 条既有 ESLint 警告）、类型检查、Go 全量、Vitest 166 文件／1012 项和
  Windows amd64 开发版编译。首轮发现旧网关测试夹具少了迁移 056，补齐后全量通过。
- 未打开桌面窗口或使用真实 Google 账号；真实账号的交互会话仍需用户验收。

## Git

- `7d14d2b3` — `feat(gateway): 接入 Antigravity CLI 多账号池与用量统计`

## Result

代码与开发版质量门交付完成；未启动应用、未安装、未推送或发布。

本地更新包：[TASK-20261201-002](TASK-20261201-002-build-local-v2.5.2-beta.3.md) 已完成
`v2.5.2-beta.3` 的 Windows amd64 生产构建、完整质量门、NSIS 打包及 SHA256 复验。
模拟迁移 `055 → 056` 保留原有账号和累计用量；真实覆盖安装和订阅请求待用户本机验收。
