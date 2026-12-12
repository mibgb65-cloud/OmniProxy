# 网关页面

## 小米 MiMo（2026-10-14）

普通 API Key 已接入，复用现有账号、路由、客户端目录与请求／用量统计。支持文本、思考和函数工具调用的原生 Chat Completions、Responses 与 Anthropic Messages JSON／SSE；Messages 使用独立 `/anthropic/v1/messages`。账号添加后提供未验证预设，路由页可同步真实模型目录。接入检查包含 MiMo 元数据；具体模型和兼容边界见 [MIMO.md](MIMO.md)。

网关页集中管理本地代理运行、客户端接口和「本地 Agent 接入」。网关默认停止，由用户手动启动。
「设置与关于 → 通用设置 → 桌面行为」可开启「启动软件时自动启动网关」，下次启动
OmniProxy 时生效，关闭后恢复手动启动。此偏好独立于 Windows 开机自启动，不立即改变
当前网关状态。

监听端口默认取自运行环境（正式 3000／开发 3001／测试 3002），可在「通用设置 → 本地网关端口」
中更改，并持久化到该 profile 的 `app.json`；`OMNIPROXY_PROXY_PORT` 仍可覆盖，覆盖时界面只读。
保存后监听器立即在新端口重启（原本运行中则保持运行），已接入且未被外部改动的受管客户端地址
（`http://127.0.0.1:<端口>/<前缀>`）同步改写；被外部改动过的客户端保留原文件，并在界面提示
需要重新读取／一键配置。

端口被其它程序占用时自动避让：在请求端口之后的同区间内选择第一个可用端口，持久化并改写
受管客户端地址。自动启动遇到端口占用时同样避让，不再只记录错误。端口由
`OMNIPROXY_PROXY_PORT` 固定时不自动避让，冲突错误照常上报，由用户处理占用或修改环境变量。
网关自己正在监听的端口不算占用：保存或「恢复默认端口」得到的正是当前端口时按无变化处理，
不避让、不重启监听器、不取消在途请求，也不改写受管客户端地址。

侧栏软件名称下方、仪表盘导航上方显示网关运行状态、代理端口和已添加账号总数（包含停用账号），提供电源按钮启动／停止网关。侧栏收起后保留按钮与状态点，悬停或键盘聚焦可查看概况。启停操作中会显示进度并同步禁用侧栏和网关页按钮；操作结果、错误及后端状态事件通过共享缓存同步。停止网关会取消在途请求。

## 页面结构

公共顶栏显示运行状态、实际地址摘要、启停与刷新入口，和选项卡导航一起在内容滚动时保持可见。页面分为四个选项卡：

- **运行概览**：默认显示已记录请求总量、成功率、平均首字／完整耗时、当前未结束请求与已报告 Token；提供成功／失败趋势、最近请求、累计上游分布和只读接入信息。
- **客户端接入**：本地 Agent 品牌图标卡片；点击后进入对应客户端配置页，进行一键配置、预览／应用、独立接入 Key 复制、启停和恢复。
  卡片单独展示软件安装状态，详情页支持检测和安装；Codex CLI 与桌面应用分开处理。
- **手动接入**：通用 Base URL、Codex／Claude 端点与配置摘要、复制及官方说明。
- **测试诊断**：DeepSeek／River／Atria／Gemini／MiMo API Key 元数据接入检查，以及请求记录／运行日志入口。

选项卡使用 `/gateway?tab=overview|clients|manual|diagnostics` 定位，缺省或非法值回到运行概览，支持刷新及前进／后退。方向键移动页签焦点，Enter／Space 激活。面板首次访问才加载，访问后保留到离开网关页面；往返切换保留手动配置模式、进行中的操作与结果，隐藏面板不接收键盘焦点。切换后内容回到顶部。刷新同步更新网关、资源元数据及已加载的客户端配置，不调用模型。

运行参数只读；资源概况和接入检查覆盖 DeepSeek／River／Atria／Gemini／MiMo／阶跃星辰／Kimi API Key，ChatGPT / Codex 可使用订阅账号或 OpenAI API Key 账号接入。资源数量仅表示配置，不表示密钥有效或目录已同步。手动配置摘要含占位符，不包含完整密钥；独立 Key 继续通过桌面端复制。

## 请求统计与首字耗时

请求指标、趋势和最近记录共用本地今日／近 7 天／近 30 天边界。统计从 Trace 受理推理请求开始，不包含鉴权／并发拒绝前未受理的请求、模型列表或后台资源查询。成功率为成功／（成功＋失败），平均总耗时也按成功＋失败的完整请求计算；取消单列。当前进行中统计全部未结束记录，不限当前时段。

首字耗时从网关受理到首次成功写出有效流式内容：HTTP 在完整 SSE 事件写出并刷新后记录，Responses WebSocket 在完整消息写出后记录。包含文字、拒绝文本、思考和工具输出，排除心跳、空 delta、创建元数据、单独用量和不支持的事件。使用单调时钟，每次请求只记录首次值；不会把响应头／上游首字节冒充用户可见的内容。缓冲的跨协议转换仍按下游实际写出时刻测量。

旧记录、非流式和没有有效内容的请求保持未知，显示「—」；测得的 0 毫秒是有效值。平均首字只计算成功且实际测得的流式请求，并展示样本数。失败／取消后已测得的首字仍保留在明细，不混入成功均值。

迁移 032 为明细增加可空首字字段，为独立 15 分钟桶增加总和／样本数。结束事务同时记账，幂等完成、保留上限和账号删除不会减少累计；不保存提示词或生成内容（请求正文仅在用户开启「记录请求正文」后按 [ADR-028](../decisions/ADR-028-request-content-capture.md) 保存，默认关闭），日志只追加可选毫秒数字。请求详情也可查看首字和总耗时。详见 [ADR-014](../decisions/ADR-014-first-token-latency.md)。

上游分布从独立提供商／模型累计分组，明确标为累计，保持删除资源及淘汰明细后的历史，不随时段切换；不把最近 8 条记录当作全量分布。最近表显示所选时段最后 8 条保留记录，支持本地模型／提供商与状态筛选，链接进入完整请求记录和指定请求详情。

网关和仪表盘复用统计缓存、范围生成和本地 `activity:updated` 事件。隐藏网关面板不继续读取统计；背景记账刷新不会启动手动刷新按钮动画。读取失败展示错误，未知值不伪装为零，页面不会调用模型或主动检查官方额度。

River 原生转发 Chat／Responses JSON 与 SSE；Messages 文本／工具／图片通过 Chat 转换，完整上游结果返回后才生成下游 SSE。添加 API Key 后提供六款官方预设，可同步实际目录；详细能力与限制见 [RIVER.md](RIVER.md)。

Atria 使用独立原生适配器，将 Chat Completions／Responses／Messages 转发到官方相应端点，保留 JSON、SSE 和工具调用正文。只接受文本内容与整数 1–65536 的输出上限；使用既有受控凭证、错误分类、Retry-After、取消及请求／用量统计。模型预设为 `Atria-Dawn-Preview`，不表示 Key 已验证，不新增隐式重试、自动调度、余额查询或上游 WebSocket。

Gemini 使用 Google 官方 OpenAI 兼容 Chat 端点，受控 Key 仅放在上游认证头；文本 Chat JSON／SSE 原样转发，保留工具签名扩展。流式请求合并 `stream_options.include_usage=true`，复用本机请求及 token 统计；显式输出上限按实际选中账号的官方模型限制校验。模型需先在路由页同步。不进行隐式重试／切换 Key，也不支持 Gemini Responses／Messages、WebSocket 或原生 Gemini REST 路由；限流与支付观察见 `QUOTA.md`。

## 当前能力

- 真实运行状态、启停，停止会取消在途请求。
- Codex CLI／Desktop、Claude Code CLI、Claude Desktop Code 的配置入口；默认模型／路由选择、受控预览、应用、加密备份和恢复。
- 客户端独立接入 Key，支持复制及启停。复制在桌面端完成，完整 Key 不通过 Wails 绑定返回。
- Codex 保留 model_provider、官方 auth.json 登录与会话目录。内置 openai 使用固定前缀 `…/codex/v1`，不重定义内置提供商表，配置中不再写入接入 Key。
- OpenAI 按量 API Key 账号同样从 `…/codex/v1` 接入：网关按账号切换到
  `api.openai.com/v1`，只替换 `Authorization`，不发送 `ChatGPT-Account-ID`；
  内置提供商地址留空时仍使用官方 API 基址，不回退到订阅端点。
  订阅与按量账号分开取号，不跨计费池切换。
  启动、新增／批量新增、启用或更换 Key 后会在后台补齐当前凭据版本的模型目录，
  不要求订阅登录状态；失败可在路由页手动重试。
  同一模型同时支持两类账号时，若要明确使用 API 额度，应创建精确路由并固定 API Key 账号，
  不能以订阅账号调用成功或模型目录认证成功代替按量推理验收。
- Codex 入口按 v1 形态**透明转发**：前缀之后任意路径、客户端头部与正文原样送到
  上游，WebSocket 双向中继，上游基址可配置（默认官方订阅端点）。见
  [ADR 023](../decisions/ADR-023-codex-v1-transparent-passthrough.md)。
- 每个受管客户端有固定入口前缀（`…/codex/v1`、`…/claude`、`…/opencode/v1`、`…/goose/v1/chat/completions` 等），前缀只做路由分组；协议、上限与鉴权口径不变。见 [ADR 021](../decisions/ADR-021-fixed-agent-entry-prefixes.md)。
- Claude Desktop 添加独立 3P 条目，保留官方当前配置。首次使用需在桌面配置选择器选择该条目；不会自动切换官方工作空间。
- Chat Completions、Responses、Messages 和 Codex Responses WebSocket。
- OpenAI 账号设置提供全局 Codex WebSocket 开关，默认开启且持久保存；每次握手及连接内创建响应检查当前开关。关闭时拒绝 WebSocket，HTTP/SSE 保持可用，修改无需重启网关。
- ChatGPT / Codex 与 DeepSeek 模型目录在路由页按账号同步，网关模型选择同步更新。

实际协议及配置范围见 [本地 Agent 接入](LOCAL_AGENTS.md)，会话保护设计见 [ADR 005](../decisions/ADR-005-preserve-agent-session-identity.md)。

## Codex 网关模式

在「网关 → 本地 Agent → Codex」详情页选择模式。CLI 和桌面端共用这项设置，切换时自动保存。

| 模式 | 模型选择 | 账号使用 |
| --- | --- | --- |
| 官方模式 | 仅列出已登录 Codex 账号同步的官方模型，保留原始型号和官方显示名 | 在同一登录方式的可用账号之间按已有额度策略平衡，不使用按量 API Key、第三方或自定义别名 |
| 全部模型（默认） | OpenAI 模型保留原名，其他服务商按 `模型(服务商)` 区分，保留不与官方型号冲突的别名 | 可使用 OpenAI 订阅、按量和第三方账号，沿用原有轮换设置与固定账号规则 |

模式切换对后续请求和新连接生效。网关会刷新未被外部修改的受管配置和目录。已打开的 Codex 可能需要重新启动才能加载新菜单。切换时保留仍可用的默认模型和已勾选的范围。若原来只选了第三方模型，切到官方模式后可用「一键配置」重新选择，也可切回原模式。未同步官方模型时请先在模型目录页同步。

## Codex 透明转发（v1 形态）

`…/codex/v1/…` 与 `…/agent/codex/<接入Key>/v1/…` 前缀之后的内容按 v1 语义处理：
把 `/backend-api/codex`、`/codex`、`/v1` 版本段剥离后拼到可配置的上游基址
（默认 `https://chatgpt.com/backend-api/codex`），调用 `…/responses`、
`…/responses/compact`、`…/models` 等真实端点。

- 客户端头部整体透传：`originator`、`session_id`、`conversation_id`、
  `OpenAI-Beta`（含压缩／WS 协商）、`User-Agent` 都保留；只替换
  `Authorization` 与 `ChatGPT-Account-ID`。按量 API Key 账号不设置后者，
  上游基址改为账号保存的 API 地址（默认 `https://api.openai.com/v1`）。
- 登录由网关拥有（v1 语义，见 [ADR 024](../decisions/ADR-024-gateway-owned-codex-login.md)）：
  池账号的 auth.json 存在受保护凭据存储里，可从本机 `~/.codex/auth.json` 导入；
  一键配置会把它写成客户端登录（先备份原登录，恢复时还原）。
- 正文只改一处：网关不强制 `store`／`stream`，不删除采样参数，唯一改写是把顶层 `model`
  换成路由后的上游型号。客户端可见 ID 是路由身份，模型独立模式发布的「模型(服务商)」
  与自定义别名都不是上游认识的型号，原样发出会被上游以 400 拒绝；型号本来就一致时正文
  逐字节不变，其余字段（工具、`include`、`service_tier` 等）的 JSON 语义也不变。压缩编码
  的正文无法安全改写，仍原样转发。改写只作用于 HTTP；WebSocket 的每一帧仍按原字节中继，
  握手时没有模型名，透明 WebSocket 按连接选择账号。第三方模型和自定义别名需要走 HTTP。
- 只有 OpenAI 通道按字节透明转发。`/v1/responses`（含 `/compact`）解析出 `model` 后，
  若路由目标是其它服务商，该请求改由协议入口处理：把公共模型 ID 换成账号对应的官方 ID、
  把 Codex 档位词汇还原成上游取值，并走该服务商的适配器校验与内容转换；模型目录、
  分析事件等没有可路由模型的路径仍原样转发。第三方凭据不会被发往 `api.openai.com`，
  `…/codex/v1` 里选择 River／DeepSeek 等模型不再整池 401。WebSocket 握手没有正文，
  开启 WebSocket 后这些模型仍只能走 HTTP 回退。
- 改由协议入口时同样适配客户端正文：Codex 按 OpenAI 契约把 MCP 与多智能体工具包成
  `type: "namespace"`，而 River 这类服务商只接受 `type: "function"`。网关在路由完成后
  按目标服务商类型移除这些分组（函数工具与其它字段原样保留），并记录
  `codex namespace tools dropped` 与数量；被移除的是分组本身，用户消息、历史与函数工具
  都不受影响，代价是该模型上无法调用这些 MCP／多智能体工具。
- 同一路径还会移除没有 `call_id` 的 `function_call_output` 输入项：Codex 桌面端把
  Companion Page 快照注入成伪工具结果（rollout 里只有 `name`／`namespace`），没有对应的
  工具调用；River 收到这类条目后会先返回 `200` 与 SSE 开头，随后直接中断连接，客户端只能
  看到 `error decoding response body`。网关在路由完成后移除这些孤儿结果并记录
  `codex orphan tool outputs dropped` 与数量，带 `call_id` 的合法工具结果、工具调用与其它
  历史原样保留；代价是该模型上拿不到 Companion Page 快照。
- `include` 里只保留目标服务商能表达的取值：Codex 0.169 起默认请求
  `output.encrypted_content`（OpenAI 的加密输出能力），River 这类服务商收到同样会在
  SSE 开头之后中断连接。网关移除该取值（全部被移除时删除 `include` 字段）并记录
  `codex unsupported includes dropped`、数量与取值；`reasoning.encrypted_content`
  实测可用，继续保留。只移除已核实的取值，不替客户端猜测其它 `include`。
- Codex 的 `view_image` 工具结果以内联 `data:image` 图片出现在请求正文里。网关按组件
  统一口径放行 16 MiB 字符以内的内联图片（远程图片地址仍受 8 KiB 长度限制），不再把
  合法的工具结果截图误判成 `400 unsupported_content`；超过上限、非图片 data URL 与
  未知图片结构仍明确失败，不静默删图。
- 流式转发的终结事件包含 `response.completed`、`response.incomplete`（命中输出上限或
  内容过滤时的正常收尾）与 `message_stop`；`response.incomplete` 不再被当成流被截断。
  上游流在终结事件之前结束（干净 EOF 或读错误）时仍记 `upstream_stream_failed`，
  但日志带 `upstream_stream_kind=incomplete_stream`，可与「数据行不合语法」
  （`invalid_json`／`unexpected_shape`）和上游主动报错（`upstream_error`）区分。
- 令牌临近过期时由网关自己用 `refresh_token` 续期，并把新 auth.json 写回池记录。
- 明确拒绝（401／429／5xx）才换同池账号，冷却窗口与协议路径共用；
  已提交的响应不重放。
- Antigravity 桌面端只给响应头 60 秒：它的流式请求受理 3 秒后仍未拿到上游响应头时，
  网关先下发 `200` 与 `text/event-stream`，之后每 10 秒发 `: keep-alive`，把上游长时间
  思考与「网关没有响应」区分开。响应头提交后的失败只能中断连接（账号轮换仍在内部按
  真实结果完成）；其它客户端不收提前的响应头，失败仍以真实 HTTP 状态码返回。
- WebSocket 握手没有正文，读不到模型时按全部已授权订阅账号建立候选序列再顺序取号；
  借不出凭据返回 `credential_unavailable`（503），不折叠成 `502 upstream_unavailable`。
  上游明确拒绝握手仍回原状态码与 `upstream_socket_rejected`，并写
  `gateway websocket failed` 日志（只有稳定代码，无 URL／账号）。
- 透明 WebSocket 握手总预算默认 10 秒；全部凭据准备合计最多 5 秒，单候选最多
  3 秒，上游单次拨号最多 5 秒，均不得超过总剩余时间。取消立即停止候选遍历；
  准备超时返回 `credential_prepare_timeout`（504），拨号超时返回
  `upstream_socket_timeout`（504），总预算耗尽返回 `request_timeout`（504），
  不把这些情况记成凭据或配置损坏。握手成功后中继不再受握手期限约束。
- `gateway websocket stage` 按连接关联 ID 记录选路、凭据排队／准备、拨号、
  确认握手及中继耗时；只有固定阶段、尝试序号、稳定代码与可证实的关闭码／方向，
  不记录令牌、原始错误、URL、身份或帧内容。101 仅表示握手成功，不代表模型调用成功。
- 上游未声明 `Content-Type` 时只读一段前缀判定 SSE／JSON，再把前缀与剩余正文接回去
  继续转发；判定结果只影响记账，不改变客户端收到的字节。
- 结束分类按可证实信号决定：已收到协议终结事件（`response.completed`／
  `response.incomplete`／`message_delta`／`[DONE]`）后断开记为成功；客户端连接结束记为
  `request_cancelled`；其余上游读流错误记为 `upstream_stream_failed`；出错侧写进日志
  的 `stream_error_side`。用量观察入库失败标记 `accounting_failed`，无论上游是否声明内容类型，
  都不截断透明响应；尝试收尾失败记录 `accounting_unavailable`，但不覆盖已有取消／流中断原因，
  不改写已经发出的 HTTP 状态或追加错误正文。
- HTTP 透明转发在响应正文消费结束后才结束账号尝试，确保终结事件中的 usage 在尝试仍为
  `pending` 时原子保存到请求、尝试与各级汇总。客户端取消或上游中断按真实结果同步收尾，
  没有上游用量时仍保留未知；换号时明确拒绝的账号不分摊成功账号的 Token。
- 透明 WebSocket 按轮记账：每个客户端 `response.create` 帧（除 `generate:false` 预热）
  在转发前开一条 `transport=websocket` 请求并登记本轮账号尝试，上游终结事件到达时写入
  该轮的 input／output／缓存 Token；未收到终结事件就结束的连接按 `request_cancelled`
  收尾，上游中途断开记 `upstream_disconnected`。帧字节始终原样中继，解析失败只丢统计。
- `chat/completions` 与 `messages` 仍走协议转换（订阅端点只接受 Responses），
  `/v1/codex-models` 仍是本地目录。

## 运行边界

只绑定 IPv4 loopback，检查请求 Host，禁止跨来源浏览器请求和上游重定向。Codex
透明转发的上游主机由配置固定，透传只改变路径、头部与正文。每次请求均校验本地接入 Key，并重新检查路由、账号和提供商启用状态。接入 Key 同时决定请求归属的受管 Agent（`codex`、`claude-desktop`、`harness-web` 等），归属随首条记录写入请求明细，用于按 Agent 查看用量；Key 本身、原始 User-Agent 和请求头都不落库。Codex 的 CLI、桌面应用与 IDE 扩展共用 `codex` 前缀，请求明细按客户端自己声明的来源标识细化成 `codex-cli`／`codex-desktop`／`codex-vscode`（只保存映射后的固定标识，无法识别时保持 `codex`）。

固定入口前缀与接入 Key 必须一致：带 Key 的请求走到别的 Agent 前缀时返回 `403 client_mismatch`。唯一例外是 Codex 前缀 `…/codex/v1`：Codex 在官方登录模式下发送的是 ChatGPT 令牌，网关无法用接入 Key 校验，因此该前缀在 Codex 接入启用时按前缀归属放行（仍受 loopback Host、协议校验与大小限制约束）。Claude CLI 与 Claude Desktop 共用 `…/claude`，归属仍由各自的接入 Key 区分。升级前写入的 `/v1/...` 与 `/agent/codex/<Key>/v1` 继续可用。

Chat Completions 请求体上限 2 MiB、消息最多 512；Messages 请求体上限 16 MiB、消息最多 512。Responses 与 `/responses/compact` 使用独立 16 MiB 请求上限，不套用 Chat 的消息数量限制，只保留与 Messages 相同的 100,000 条输入项安全上限（历史还包含推理、工具调用／结果及压缩项，Codex 长会话很容易超过 512 条）。所有协议仍拒绝重复 JSON 字段、非法 UTF-8 和超过 32 层的嵌套；请求和 WebSocket 连接并发上限各 16。请求期限 120 秒，普通响应上限 8 MiB，SSE 总量 32 MiB，Responses 单行 SSE 上限 2 MiB。Codex 透明转发路径不做协议解析：正文上限 32 MiB，响应按块转发并即时刷新，不设整体期限（只限制响应头到达时间 60 秒）；只有 `/v1/responses` 与 `/v1/responses/compact` 会旁路读出 `model` 以判定能否透明转发，判定为协议处理后才按 16 MiB 与 120 秒的协议上限执行。

WebSocket 空闲读超时 60 秒，连接内缓存上下文，合并后的完整请求仍受 16 MiB 限制；禁止跨连接引用未知 response ID，但允许客户端在重连后显式回放完整历史，不删减、不隐式重试生成。Codex 透明转发路径的 WebSocket 直接拨到上游并双向中继帧，帧大小上限 16 MiB；网关不改写帧内容，只在已转发的帧上旁路识别逐轮请求与用量。「Codex WebSocket」开关在握手时以及每个客户端帧转发前复核：关闭后已建立的连接也不能继续发起新请求，只关闭该连接，不影响普通 HTTP/SSE。协议解析失败保留安全错误码，并只记录协议、传输、状态和固定错误码，不记录请求正文。

透明握手在凭据准备和上游拨号之后再次核对开关与原授权方式；固定前缀登录只复核前缀，
接入 Key 登录只复核原 Key，不因 Key 撤销而降级为前缀放行。已建立连接的每个客户端帧
继续复用这一判定。同步执行的本地 scrypt 无法在计算中强行中断；排队可取消，
实际计算完成后丢弃已取消请求的明文结果，不以脱离管理的后台解密伪装成严格实时返回。

流读取失败返回 `upstream_stream_failed`，单行超限返回 `response_too_large`，客户端写入／刷新失败返回 `client_write_failed`；这些错误不会被误标为凭据不可用。取消及超时仍按既有分类处理。HTTP 已提交 SSE 响应头后保留实际状态码，通过请求失败状态与错误码记录中断；WebSocket 使用错误事件表达失败。开始生成后的中断不触发账号切换或自动重放。

协议路径逐行判定上游 SSE 时区分两种原因：上游在自己交付的事件里明确报错（顶层 `error` 或 `response.error` 非空）记为 `upstream_error_event`，数据行不是合法 JSON 或合法但不是 JSON 对象时仍记为 `upstream_stream_failed`。两类都不回显上游说明文字；日志追加 `upstream_stream_kind`（`upstream_error`／`invalid_json`／`unexpected_shape`）、`upstream_event_type` 与 `upstream_error_code`（只保留可打印短码，最长 40 字符）用于判断是上游故障还是网关中断。Codex 这类客户端因此不再只能看到 `error decoding response body`：它拿到的是明确的上游报错分类。

ChatGPT Responses 原生流式转发；跨协议支持文本和工具关联，收齐结果后返回 JSON 或 SSE。DeepSeek 跨协议关闭思考，多模态及不支持的托管工具显式报错。已支持最多三次的同服务商、同认证／计费／地区账号故障切换，固定账号和成功响应后不重放；完整健康／负载调度仍待实现。开关、触发条件、Google 配额边界和尝试统计见 [账号故障切换](FAILOVER.md)。

River 已按上游官方契约接入图片输入：Messages 的 `image` 块（含
`tool_result.content[].image`）与 Responses 的 `input_image` 都会转换为 Chat `image_url`
块后转发，`detail` 保持不变。DeepSeek 直连通道仍按文本处理，图片显式报错；两者都是各
适配器已核对的能力边界，不能互相推断。

无法验证的图片形式（未知 `source.type`、`Files API` 文件引用、非 base64 数据、
`input_file`／`input_audio`）继续返回 `400 / unsupported_content`，并带上固定的安全
说明；不删除图片、不自动转送其他账号，也不将纯文本的后续提问误当作没有图片历史。
请求详情页对历史 `unsupported_content` 记录也提供兼容性说明。

原上游凭据保留在受保护存储中；客户端原认证头一律丢弃。错误只返回稳定代码和内置安全说明，
不回显上游正文、请求内容、图片地址或身份信息。日志不记录请求内容、账号身份、完整地址或凭据，
统一 Redactor 也屏蔽本地接入 Key。

## 验证

先在账号页添加上游账号，ChatGPT／DeepSeek／Gemini 在路由页同步模型，Atria 与 MiMo 自动提供官方预设，MiMo 也可按账号同步实际目录，再启动网关并配置客户端。通过客户端发起实际请求，并在请求记录和运行日志中查看结果；真实请求会消耗账号额度。网关页面只检查已保存的配置，不提供请求验证功能。

手动客户端可使用卡片上的「复制接入 Key」，无需使用上游 API Key。通用地址为 http://127.0.0.1:3001/v1（开发环境，正式环境默认端口 3000），但每个 Agent 有自己的固定前缀地址，以「客户端接入」与「手动接入」卡片显示为准（例如 Codex `…/codex/v1`、Claude `…/claude`）。Codex 一键配置只写 `openai_base_url`，不写入接入 Key，请保持 model_provider 与官方 auth.json 原值。
