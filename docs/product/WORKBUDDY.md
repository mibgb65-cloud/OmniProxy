# WorkBuddy 订阅通道（国际版 / 国内版）

WorkBuddy 是腾讯 CodeBuddy 桌面 Agent 的两个构建：国际版（<https://www.workbuddy.ai>）与
国内版（<https://copilot.tencent.com>），一个账号订阅一套模型（GPT、Gemini、GLM、Kimi、
DeepSeek、MiniMax 等；国内版还有 Claude）。两者是**独立站点与账号体系**，OmniProxy 各用
一个内置订阅服务商接入；用浏览器完成登录后，本机网关以 `<kind>/<model>` 转发请求，受管
客户端（Claude Code、Codex、DSH、OpenCode 等）按既有路由投影自动可用。

| 项 | 国际版 | 国内版 |
| --- | --- | --- |
| 服务商 ID | `builtin_workbuddy_ai` | `builtin_workbuddy` |
| kind | `workbuddy_ai` | `workbuddy` |
| 认证方式 | `workbuddy_login`（只有浏览器登录，没有 API Key、没有设备码） | 同上 |
| 上游基址 | `https://www.workbuddy.ai` | `https://copilot.tencent.com` |
| 登录平台标识 | `platform=workbuddy-ai` | `platform=workbuddy` |
| 客户端 UA | `WorkBuddy/5.9.3 workbuddy-ai/5.9.3 CLI/2.165.0` | `WorkBuddy/5.9.3 WorkBuddy/5.9.3 CLI/2.165.0` |
| 原生 Messages | 无（一律走 Chat） | Claude 模型可走 `POST /v1/messages` |
| 每日签到 | 无该接口 | 有（本期未接入） |

## 使用

1. **服务商 → WorkBuddy AI / WorkBuddy（国内版） → 添加账号**，选择对应的登录按钮。
2. 浏览器打开腾讯的登录页（国际版或国内版）；完成登录后 OmniProxy 自动轮询取得令牌
   （最多 5 分钟）。授权页按「桌面客户端来源」处理（带 `version` 与 `loginSessionId`），
   登录完成后可能提示返回 WorkBuddy 客户端、甚至拉起本机已安装的客户端——**属正常**，
   登录结果由 OmniProxy 的后台轮询自动接收，不需要在客户端里再做任何操作。
3. 登录成功后后台自动同步一次 `/v3/config` 模型目录；同步完成前该服务商没有可路由模型。
4. 在**路由**页为需要的模型建规则（或使用同名默认映射），客户端目录随之出现。
5. 账号卡显示 Credits 额度与「刷新 / 重新登录 / 退出」。

> 登录令牌保存在本机受保护凭据存储（DPAPI），SQLite 只存不透明引用与可展示身份；
> 令牌不会返回前端、不写日志。退出会先停用授权再清理密文，清理失败保留引用以便重试。
> 两个构建的账号按 kind 隔离：令牌不能挂到另一版的服务商下，重新登录也只更新同一构建。

## 模型目录

- 来源：`GET /v3/config`（按账号的套餐发放），字段映射：
  `maxInputTokens → ContextWindow`、`maxOutputTokens → OutputTokenLimit`、
  `supportsImages → 图片输入`（国际版的 `glm-*` 一律按文本处理；国内版实测能读图，按目录声明保留）、
  `reasoning.supportedEfforts → 推理档位`。
- 推理档位有两种上游形态：多数模型直接给 `supportedEfforts`（如 `glm-5.3` 为
  `low/high/max`、`gpt-6.1-sol` 为 `low/medium/high/xhigh/max`）；`max-model`、
  `gemini-4-carbon`／`argon`、`kimi-k3` 只给 `reasoning.effort`（`onlyReasoning: true`）。
  后者在真实账号上可用 `low/high/max` 加上自己的档位（与社区插件一致），因此目录补成
  `low/high/max`／`low/medium/high/max`，并把它的 `effort` 作为默认档位。
  `supportsReasoning: false` 或完全没有 `reasoning` 的模型（`default-model`、
  `hy-image-3.5`、`kling-video-v3`）不发布档位。
- **国内版的 Claude 模型**：目录的 `supportedEfforts` 常只到 `xhigh`，但原生 Messages 上
  接受 `max`（社区插件实测 200 且思考更多），因此国内版目录对 `claude-*` 追加 `max`；
  国际版没有该端点，不追加。
- 缺失字段保持**未知**，不补 0、不猜测；`/v3/config` 失败时保留上次成功快照。
- 目录与授权版本绑定：令牌续期会在同一事务内重绑目录，**不会**因为续期而丢模型。
- 目录同步失败不阻塞旧路由；修复网络或重新登录后自动重试。
- **手动同步（路由 → 模型目录 → 同步）与后台自动同步共用同一套已接线服务**
  （`AppService.wireModelCatalog` 统一接入 Google／WorkBuddy）；两处各建一套是曾经的
  回归点：手动同步漏接时只返回 `unavailable`，界面显示「同步失败」而自动同步正常。

## 协议边界

| 项 | 事实 |
| --- | --- |
| Chat Completions | 原生：`POST {base}/v2/chat/completions`，**上游只接受流式** |
| Responses / Messages | 国际版：由网关 `agentprotocol` 转换成 Chat 后再转发，并按调用方原协议回包（不是上游原生）。国内版：**Claude 模型**用 Messages 协议时原样转发到原生 `POST {base}/v1/messages`（不压缩、不改写系统提示词、不做 11128 重试）；其它模型与其它协议仍走 Chat |
| 非流式客户端 | 网关以上游流式拉取、聚合成完整回包后再返回，不把半个工具调用交给客户端 |
| 图片 | 仅当目录声明 `supportsImages`；国际版的 `glm-*` 按文本处理（图片由图片描述模型代读），国内版的 `glm-*` 保留图片输入 |
| 推理档位 | 发布目录档位：上游给 `supportedEfforts` 就照抄；只给 `effort` 的模型补 `low/high/max` 加上它自己的档位（实测口径）。DeepSeek Harness 的 Effort 菜单按这些档位声明，选择后由网关把 `reasoning_effort` 原样透传到 Chat 正文（与社区插件同口径） |
| 请求形态 | 按官方桌面客户端形态发送（UA、`X-Product`、`X-IDE-*`、`X-Agent-*`、OpenAI SDK 指纹、gzip 请求体、会话 id 头）。UA 第二段国际版是 `workbuddy-ai`、国内版是 `WorkBuddy`；上游对不匹配的 UA 返回 `10085`。Messages 请求不 gzip |
| 会话形态 | **Chat 的首条消息必须是 `system`**：缺了返回 `400 code 11128 "first message is not system prompt"`。适配器出站前把 `developer` 归一为 `system`、`max_completion_tokens` 改名 `max_tokens`、首条不是 system 时补默认 `"You are a helpful assistant."`。Messages 端点按调用方原文发送，实测 Claude Code 等系统提示词直接通过 |
| 渠道校验（11128） | 上游只按 system／assistant 消息做整行指纹校验，可能拒绝某些 agent 的系统提示词。被拒时适配器**自动重试一次**：系统提示词下移为首条用户消息（`<instructions>…</instructions>` 包裹），开头换成默认 system；仍被拒才返回 `channel_rejected` |
| 认证失败 | 401 先尝试续期一次，仍失败才换号；登录失效要重新登录 |
| 账号级拒绝 | 业务码拒绝在网关边界翻译成稳定错误（同一码，状态按码归类），记录与日志显示真实原因；`model_not_entitled` 属账号级拒绝，同池有其它账号时换号并冷却该账号的该模型 30 分钟，`sign_in_expired` 等 401 类换号并冷却 5 分钟。渠道／签名／UA 拒绝是服务商级，不换号 |
| 额度不足 | 上游 402/429 按既有错误语义回传，不放大重试 |

## Credits 额度

账号卡与配额页读取 `POST /billing/meter/get-user-resource-summary`（空 JSON 对象正文；
企业账号走 enterprise meter）。**计费接口与对话接口形态不同**：它用短 UA
`WorkBuddy/<桌面版版本>`，只带 `Accept`／`Content-Type`／`Authorization`／`X-User-Id`／
`X-Domain`／`X-Product`／`X-IDE-Type`（企业加 `X-Enterprise-Id`／`X-Tenant-Id`），
**不带**对话用的 Agent／Stainless 头；用 `GET` 会被网关 404。

真实账号（Free 计划）返回示例：`CreditGroups` 里 `plan_base` 有总量、`plan_bonus`／
`addon`／`benefit` 为 0，`TotalCredits: "100"`，`SubscriptionPackageName: "Free"`。
窗口按此展示三种或一种：

- **Credits**：套餐每周期授予的基础积分（`aside`，不单独停止账号）；
- **Extra credits**：bonus、充值、赠送等其余积分（`aside`）；
- **Total credits**：两者合计，**只有它决定账号是否可用**；
- **Prepaid credits**：只有余额、没有总量的预付包。

只有一类额度有总量时只给一个合计窗口（Free 计划即此类）。套餐名取自计费接口的
`SubscriptionPackageName`（登录身份没有该字段），显示在额度卡标题旁；未知时不显示，
不推断等级。

账号卡上方的套餐徽章读的是登录身份 `authPlan`，WorkBuddy 的 `/v2/plugin/login/account`
不返回该字段，所以徽章显示「无套餐」；它与额度卡标题旁由计费接口给出的套餐名（如
「体验版」「Free」）不是同一个来源，也不互相回写。

窗口带周期重置时间与最早到期时间（`runsOutAt`），供「先花快过期的」判断参考；
**首版额度只用于展示，不参与调度**（不按额度跳过账号），避免把上游解读当成确定规则。

免费模型另有每日 token 窗口（厂商不返回、需按本机记账重算），**首版未接入**：
此时页面按无额度接口服务商处理，显示本机 Token 用量。

## 错误码

界面与日志只使用稳定错误码，不回显上游原文。错误可能来自三层
（适配器 `workbuddy_ai:`、登录会话 `subscription:`、核心边界 `gateway:`），
界面按错误码切词识别，不依赖前缀：

| 码 | 含义与下一步 |
| --- | --- |
| `sign_in_expired` | 登录已失效，重新登录 |
| `unauthorized` | 上游拒绝令牌：先自动续期一次，仍失败则重新登录 |
| `channel_rejected` | 渠道校验拒绝了系统提示词（11128，首条非 system 或命中整行指纹）；适配器已按官方形态重试一次，仍失败时换模型或稍后重试 |
| `signature_invalid` | 会话里的思考签名与上游不匹配（11159）；新开对话或换模型 |
| `model_not_entitled` | 账号套餐不含该模型（11158）；同池有其它账号时自动换号并冷却 30 分钟，没有候选时换模型 |
| `user_agent_refused` | 上游拒绝了客户端标识（10085）；升级 OmniProxy |
| `rate_limited` | 上游限流；按 `Retry-After` 等待 |
| `upstream_unavailable` | 上游不可达或 5xx；稍后重试 |
| `invalid_response` | 上游返回了无法识别的结构；保留旧快照 |
| `refresh_rejected` | 续期令牌被拒；重新登录 |
| `credential_unavailable` | 本机受保护令牌不可用；重新登录 |
| `busy` / `cancelled` / `login_expired` | 登录会话状态，重新发起登录 |
| `identity_changed` | 重新登录的账号与已保存账号不一致；换回原账号 |
| `configuration_changed` | 请求期间账号被修改；重试 |
| `save_failed` | 浏览器登录已成功，但本地账号没保存（数据库/受保护存储）；直接重试，失败时查磁盘与权限 |
| `invalid_input` | 登录请求在本机被拒绝（模式或账号不合法）；关掉弹窗重新开始 |
| `browser_failed` | 系统浏览器打开失败；手动打开登录页 |

## 安全与合规

- 令牌只存受保护凭据存储；日志只记录固定错误码，不记录令牌、账号名或上游正文。
- 上游只允许固定 HTTPS 主机；HTTP 仅允许回环地址（测试用），并禁止重定向。
- 请求形态向官方客户端对齐属于绕开上游客户端识别，可能带来账号风险；
  与 Google 订阅通道（ADR-013）同级，见 ADR-026。OmniProxy 不承诺账号不受限制。

## 未验证与未接入

- **真实账号验证进度**（2026-11-16 / 17，用户本人账号，Free 计划）：
  1. 浏览器登录 → `GET /v2/plugin/auth/token` 取到令牌 → `GET /v2/plugin/login/account`
     取到身份：已走通（失败点只在本地保存账号，TASK-20261116-018 修复）。
  2. `/v3/config` 真实目录：已走通，账号同步到 25 条真实模型
     （`default-model`、`gpt-6.1-sol`、`glm-5.3`、`kimi-k3.1-pro`、`deepseek-v4.1-flash-sg` 等），
     每个模型还有 `credits` 倍率（如 `glm-5.3-flash x0.08`、`max-model x1.33`）。
     推理档位：25 条里 21 条声明 `supportedEfforts`，`max-model`／`gemini-4-carbon`／
     `gemini-4-argon`／`kimi-k3` 只有 `effort`（TASK-20261117-004 按实测口径补齐），
     `default-model`／`hy-image-3.5`／`kling-video-v3` 无推理。
  3. Credits：真实令牌按 `POST /billing/meter/get-user-resource-summary` 读到
     `plan_base 100` + `benefit 30`、`TotalCredits "130"`、`SubscriptionPackageName "Free"`、
     `IsPaidUser false`；应用内展示随 TASK-20261116-020 修复（此前用 `GET` 被 404）。
  4. **真实对话**（TASK-20261117-001/002）：`glm-5.3-flash`、`stream:true`、单轮短问题，
     经适配器出站：`200` + SSE，回答正确，`usage` 26/3/29。首条消息不是 `system` 时上游
     返回 `400 code 11128 "first message is not system prompt"`——适配器现在会补齐 system，
     并在 11128 时把系统提示词下移重试（见上表）。
  5. **积分扣减未观测到**：同账号连续 3 次调用（29／43／29 tokens）后 `CycleUsedCapacity`
     仍为 0，`TotalCredits` 保持 130（观察约 15 分钟）。Free 计划很可能按「每日免费额度」
     计费（`modelPromotions` 的文案也如此说明），credits 只在付费套餐中被消耗。
  **仍未验证**：付费套餐的积分扣减与 `plan_bonus`／`addon`／`benefit` 非零窗口、
  企业账号的 enterprise meter、Responses／Messages 客户端经网关的真实回包。
  其余协议事实来自社区插件 `@magpie-community/opencode-workbuddy-auth` 0.2.36；
  首次使用请以小额度模型验证。
- **国内版（`builtin_workbuddy`，2026-11-17 接入）**：登录、续期、`/v3/config` 目录、
  Chat 转发、Claude 模型的 `/v1/messages` 原生路由、Credits 三窗口已实现并按契约测试覆盖；
  真实账号验证待用户执行（先登录＋目录，再授权一次对话）。国内版客户端指纹
  （`WorkBuddy/5.9.3 WorkBuddy/5.9.3 CLI/2.165.0`）、`platform=workbuddy` 与 Messages
  端点为插件记录，未在本仓库用真实国内账号验证。
- 未接入：国内版的每日签到（`/v2/billing/meter/checkin-activity-status` 与
  `/daily-checkin`）、云托管企业域名（`<ent>.sso.copilot.tencent.com` 等，账号 `domain`
  需按白名单切主机）、桌面登录文件导入（5.6+ 加密不可读）、API Key 认证、
  免费模型每日 token 窗口、额度参与调度、队列/平衡轮换。
- 上游版本指纹固定在 WorkBuddy 5.9.3 / CLI 2.165.0（两个构建同版本）；官方发版后可能需要
  更新 `internal/provider/workbuddyai` 中的版本常量。

## 相关

- 任务记录：`docs/tasks/completed/2026-11/TASK-20261116-015-workbuddy-ai-subscription-provider.md`
  （国际版接入）、`TASK-20261116-018`（登录保存修复）、`TASK-20261117-004`（档位补全）、
  `TASK-20261117-006`（国内版规划）、`TASK-20261117-007`（国内版接入）
- ADR：[ADR-026](../decisions/ADR-026-workbuddy-ai-subscription.md)（国际版）、
  [ADR-027](../decisions/ADR-027-workbuddy-china-build.md)（国内版独立服务商）
- 代码：`internal/provider/workbuddyai/`、`internal/application/workbuddy/`、
  `internal/application/account/workbuddy.go`、`internal/application/gateway/workbuddy.go`
