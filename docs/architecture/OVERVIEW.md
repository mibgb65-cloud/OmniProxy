# Architecture Overview

## 跨电脑迁移包（2026-12-24）

`application/migration` 提供口令加密的跨电脑迁移：`Export` 在旧电脑把账号凭证（按认证类型
经既有账号服务读取；Codex 隔离订阅登录转为完整 `auth.json`）、配置表、受管客户端接入 Key、
用量历史与可选请求正文写成 `age`（scrypt）加密的长度前缀分帧流，不落明文临时文件。
`Preview` 只解密清单与账号元数据并对比目标身份；`Import` 在单事务内按列名交集合并配置、
跳过重复账号、用目标机器 DPAPI 重新保护凭证，并把 `account_models` 版本重绑到新引用；
目标已有用量历史时跳过历史导入。日志、缓存、客户端已应用配置与临时运行状态不迁移。
Wails 绑定负责原生保存／打开对话框，导入成功后触发目录同步。见 ADR-033 与
`docs/product/MIGRATION.md`。

## 路由模式与客户端可见模型（2026-12-02）

迁移 057 增加全局路由模式（`routing_settings`）与模型开关（`model_exposure`，只记录被关闭的
客户端可见模型 ID）。`application/routing` 以「客户端可见模型 ID」为唯一身份：聚合模式仍是
逻辑模型 ID，独立模式是 `模型(服务商名)`；`published.go` 负责生成、清洗与后缀解析，
`evaluate` 在解析后固定服务商并处理 `model_disabled`／`model_provider_required`。
`/v1/models`、受管客户端目录与网关共用同一集合，因此开关同时影响发布与调用。
模型名边界：`core/routing.ValidModel` 放宽到允许空格、半角括号与非 ASCII 字母数字（仍 128 字节）。

Antigravity 通道（桌面端与 CLI）是这条规则的作用域例外：它的目录与解析只覆盖 Google 提供商，
始终使用原始模型 ID（`AntigravityCatalog`／`ResolveAntigravity`），因此客户端仍能识别模型与
推理档位；升级前保存的装饰 ID 会去掉末尾括号后继续解析。第三方型号（`claude-*`、`gpt-oss-*`）
按模型族接入，官方选择器之外的型号仍标为待接入。
见 ADR-031 与 `docs/product/ROUTING.md`。

## Antigravity CLI 多账号池（2026-12-01）

`agentinstall` 为 Windows 的交互 `agy` 子进程注入官方网关环境变量和会话覆盖参数；
不写桌面端／CLI 原配置。`agentendpoint` 的 `/agy` 固定前缀和独立 Key 绑定
`antigravity-cli`；`routing` 的目录与路由共享只含已启用 Google 订阅账号的快照。
复用 Chat SSE 转发、现有订阅账号轮换及上游用量采集。CLI 请求按普通请求记账：归属写在
`request_records.client_id`，用量进既有的全局／服务商／模型聚合；迁移 056 曾单独维护的
`usage_client_totals` 已在迁移 058 删除，不再有第二份只覆盖 CLI 的台账，也不读取 CLI 会话文件。

## 请求正文记录与 XLSX 导出（2026-11-19）

迁移 053／054 在保留设置表增加默认关闭的 `record_content` 开关，并新增与请求 ID 一对一的
`request_contents`（gzip 压缩的完整正文、采集时生成的预览、512 MiB 压缩后总预算）。Core `proxy.Trace`
在 HTTP、Codex 透明 HTTP、Responses WebSocket 与透明 WebSocket 的实际发送边界采集客户端正文，
完整保存并折叠长 Base64 内联数据；采集失败只写稳定错误码日志，不阻断请求。`application/activity`
分表持久化、按需解压读取、随请求明细与总预算淘汰并提供手动清除；Wails 暴露正文读取／开关／清除、
已保存记录分页查询与按当前筛选导出 XLSX 的绑定，`infrastructure/xlsx` 用标准库写单工作表 OOXML
（无新增依赖），单元格按 Excel 32767 字符上限截断。侧边栏「记录」页面集中浏览有正文的请求。
隐私与边界见 ADR-028、`docs/product/ACTIVITY.md` 与 `PRIVACY.md`。

## WorkBuddy AI 订阅（2026-11-16）

迁移 050 追加第十五个内置服务商（`builtin_workbuddy_ai`）。`provider/workbuddyai` 只访问固定
HTTPS 上游 `www.workbuddy.ai`：浏览器登录（`/v2/plugin/auth/state` + 轮询 `/v2/plugin/auth/token`）
取得访问与续期令牌，`application/workbuddy` 负责登录会话与提前 5 分钟的单飞续期，
`account/workbuddy.go` 用 DPAPI 保存令牌并把目录版本重绑在同一事务里（普通续期不丢模型）。
Chat 原生转发（上游只接受流式，网关按需聚合后按客户端协议回包）；目录来自账号自己的
`/v3/config`；额度来自 `/billing/meter/get-user-resource-summary` 的 Credits 三窗口
（计划内／额外／合计，`aside` 标记不单独停止账号），只展示、不参与调度。请求形态向官方
桌面客户端对齐（UA 与指纹头），风险与边界见 ADR-026 与 `docs/product/WORKBUDDY.md`。
国际版（`workbuddy_ai`）与国内版（`workbuddy`，Claude 模型走原生 Messages）各为一个内置订阅服务商，见 ADR-027；签到、云托管企业域名、桌面登录文件、API Key 与免费模型日窗未接入，未用真实账号验证。

## 百度搭子 DuMate 个人版（2026-11-13）

迁移 048 追加第十三个内置服务商。`provider/dumate` 只访问固定 HTTPS 控制台与推理网关：
Cookie 登录态来自只读解析桌面端 `auth.json`（AES-256-GCM，密钥在 `.cookie-key`）或用户粘贴的
请求头；`application/account` 以独立 `dumate_cookie` 类型保存 DPAPI 密文，导入前用
`/api/dumate/user/info` 核对远端身份，身份不同则新建账号而不是覆盖。网关按账号与凭据版本
合并并发换取 gateway token（有界内存、401 只清 token），Chat 原生转发，Responses／Messages
经既有转换链路。`application/dumate` 只读公开积分与签到接口，查询失败回退保留期内的内存快照，
手动签到先读后领再核对到账；自动签到未实现。模型只公布两条回退别名，不发布未验证容量。
边界见 `product/DUMATE.md`，任务见 TASK-20261113-020。

## Codex 订阅目录容量（2026-11-01）

`subscription.Models` 保留隔离官方核心 `model/list` 的公开模型投影，随后经统一受保护凭据入口，
在同一账号版本下读取固定官方原生目录的默认 `context_window`。`provider/chatgpt` 只做有界 HTTP
和公开容量解析，不读取用户缓存、不使用 `max_context_window` 扩大默认窗口；合并按精确模型 ID，
缺失／非法容量使同步失败并保留旧快照。受管客户端目录沿用已有刷新与外部文件保护。
不新增依赖、迁移或 Core 到桌面框架的依赖，见 TASK-20261101-001。

## 正式版安装器数据身份（2026-10-26）

安装器通过明确的原安装程序路径传递历史标记来源，`platform/profile.InstallerLocation`
负责 app.json／旧标记／默认位置的解析和已有数据库保护，不依赖辅助进程自身路径。
Windows 适配层从普通使用者令牌的 KnownFolder 定位配置；已在该身份下时直接执行，提权时在
专属锁定线程上模拟该用户完成目录权限校验与配置读写，不能修改全局环境或回退为管理员写入。
保留历史数据位置时可固化
app.json，静默更新不改数据配置。实现及验收边界见 TASK-20261026-004。

## Codex 透明转发的额度换号（2026-10-24）

执行前额度拒绝的判定上提到 `core/proxy`（`QuotaRejected`／`InspectableQuotaResponse`），
适配器与透明入口共用一份证据；`/codex/v1` 在写给客户端之前有界预读首个事件（最多 4 KiB，
未命中按原字节接回），命中即按真实 `resets_at` 冷却并换号。透明转发改用尝试级记账
（`BeginAttempt`／`EndAttempt`），父记录只在被接受的响应上绑定账号，避免换号时把父记录
写成首个账号而被记账拒绝；`Done` 携带 `PassthroughOutcome`，冷却遵循上游 `Retry-After`。
订阅额度改为按需刷新：真实请求结束后对同一账号＋凭据版本去抖 5 分钟重新观察，不新增定时器
或全量后台探测。见 TASK-20261024-022。

## Codex WebSocket 握手与凭据准备（2026-10-24）

透明中继保留上游先握手，默认 10 秒总预算仅作用于建连；凭据合计 5 秒、
单候选 3 秒、拨号最多 5 秒，取消不再被归为凭据损坏。阶段日志只含连接关联 ID、
固定阶段与稳定结果。`core/syncgate` 为两个真实授权来源提供可取消账号互斥，
登录提交保留全局排他；隔离授权健康读取不启动官方组件，必要续期仍由官方持久化，
网关自管授权回写采用版本／成员／原引用保护。DPAPI 解密缓存和 KDF 内存上限保持，
不新增影子令牌缓存、迁移、依赖或诊断端点。见 TASK-20261024-019。

## Codex 官方授权解密内存（2026-10-21）

`infrastructure/codex` 对官方 age 授权采用最多 16 条、固定 5 分钟的进程内解密快照，
复用 `infrastructure/credential` 的 Windows DPAPI，仅缓存系统保护后的内容。每次仍读取
完整有界密文及当前系统 passphrase，内容／凭据变化、删除或注销使缓存失效；不绕过官方刷新、
账号版本／身份检查。真实大工作因子 KDF 串行，结束后归还临时工作区，不降低官方强度，
不新增明文文件、迁移、依赖或公开端点。冷读取仍有算法必需峰值，详见 ADR-020。

## Claude Messages 长会话（2026-10-20）

Messages 与共享 Chat 校验不再使用 512 条旧阈值，采用 100,000 条及现有字节／深度／字段边界。
River 的可信 Messages 转换通过仅由网关设置的内部标记沿用 16 MiB 容量；普通外部 Chat
仍为 2 MiB／单条 1 MiB，客户端 JSON 不能扩大权限。转换保留完整工具链，不截断或重放真实请求。
这是既有协议边界修复，无依赖、迁移或桌面／Core 依赖方向变化；详见 TASK-20261020-016。

## Google 额度显示与 River 轮换（2026-10-20）

迁移 038／039 分别增加 Google 公开额度快照和 River 非敏感使用方式。Google 本地恢复采用
身份／授权版本联查，不争用联网刷新锁，普通令牌轮换在事务内重绑定快照；保留数据只服务显示。
River 复用同池候选、平滑轮询和有界健康状态，连续失败冷却不引入不确定请求重放。
无新依赖、凭据格式或 Core 到 Wails／React 的依赖，见 ADR-018／019。

## Google 模型自动接入（2026-10-20）

`application/modelcatalog.GoogleAutoSync` 合并启动／Google 授权变更／模型读取完成的通知，
串行、有超时地同步已启用的 Google 订阅账号，复用已有目录版本校验事务与受管客户端刷新。
单账号失败不阻断其他账号，应用退出取消后台请求；不启动网关，不接管未知客户端。
`modelcatalog:updated` 只携带变更信号，前端更新网关及实际客户端目录缓存，不反向失效 Google
发现查询，避免同步循环。保留显式模型选择、仍可用的默认模型与外部文件修订保护，无新增依赖或迁移。

## 额度显示快照持久化（2026-10-20）

迁移 036 在 profile 自有 SQLite 中保存每账号一条有界公开额度显示快照，按成员／工作区与隔离授权配置摘要隔离，随账号删除级联清理。
`application/subscription` 将实时读取与界面合并分离；本地恢复不启动官方组件，暂缺窗口／时间保留旧显示，过期不推算恢复。
前端共用查询选项先恢复后查询，缓存失效或进程退出不清除数据库快照；留存标记不进入调度权重和自动激活的新鲜观察。见 ADR-019。

## Codex 网关模式（2026-12-12）

迁移 059 在 `codex_settings.gateway_mode` 保存 `all` 或 `official`。路由服务的 `CodexCatalog` 与 `ResolveCodex` 共享客户端范围，按全局路由模式检查对应的模型开关。受管目录与 `/v1/codex-models` 读取相同的 Responses 模型，HTTP 透明转发与协议转换共用选择结果。官方模式先限制到已授权的 OpenAI 登录账号，再使用既有同池平衡。无模型的握手也禁止回退到按量账号。其他客户端和账号轮换偏好保持独立。

## OpenAI 账号轮换（2026-10-20）

迁移 035 在已有 Codex 设置表保存 queue／balanced，默认 queue 保留兼容。
`application/gateway` 在既有同池计划上做有界、并发安全的平滑加权首次选号，实际转发仍走原有状态／版本核验和不可重放边界；
额度权重只从 `application/subscription` 已验证的同版本、一分钟内完整观察读取，无新探测请求。
缺少可比快照时等权分配，固定账号与其他提供商不变；Core 无新增依赖或调度接口。见 ADR-018。

## OpenAI 目录自动同步与兜底轮换（2026-11-09）

`application/modelcatalog.OpenAIAutoSync` 泛化既有订阅目录自动同步：启动、订阅授权状态变化和账号更新时扫描当前凭据版本没有任何模型行的 OpenAI 订阅账号，单 worker 串行、每账号 30 秒上限、每次运行每账号每版本最多一次；空目录按该版本终态处理，失败保留旧快照并只记录固定错误码。成功后刷新受管客户端目录并发出 `modelcatalog:updated`，模型目录页只读展示同步中／失败状态。

`application/gateway` 的 `/codex/v1` 透明入口兜底路径复用同池轮换，目录不可用时仍按 `queue`／`balanced` 选号；设置读取或候选复核异常退回原顺序，仅全部候选不可用时返回既有冷却错误。无数据库迁移、新依赖或目录版本语义变化；Google 自动同步继续复用同一后台组件。

## Codex 自动激活的滑动目标观测（2026-10-19）

`quotaactivation` 将“未来日期”与“已开始”分开：以同身份的独立时间观测确认完整周期目标是否滑动，
在事务中保存原始观测与已确认周期，发送前仍复核原账号并按周期至多一次。迁移 034 只增加两个
非敏感观测字段；保留原登记与不确定结果保护，不改默认客户端登录／配置。观察未知与请求已完成
但窗口未确认都保持待复查；统一日志仅包含计数和固定错误码。详见 ADR-009、`product/SUBSCRIPTION.md`。

## Codex 自动激活的后台常驻与结果推送（2026-10-25）

后台循环不依赖界面：开启自动激活时桌面壳把窗口关闭行为落到托盘，启动时对已开启的用户同样校正，
托盘「退出」仍是真正退出。出现滑动候选时循环用短间隔（35 秒）补一次独立观测，连续最多 3 次后回到
5 分钟周期，启动／唤醒后不必等满一个周期。每轮结束通过 `subscription:activation-updated` 推送脱敏
状态，前端在根布局监听并提示，不依赖设置面板挂载。发送判定、持久去重与事件里的身份边界不变。

## 应用内更新与安装（2026-10-18）

`infrastructure/update` 增加平台资产精确配对、有界下载和受限重定向；`application/updater` 冻结候选、共享检查／下载／安装快照、持久缓存及安装前远端摘要复验。Wails 绑定只接收预期版本，正式运行环境可自动检查，下载默认由用户发起；用户可独立开启正式安装环境检查后的自动下载，安装仍必须手动确认。前端侧栏、浮窗和设置页共用 Query 本地快照，无正文 HTML 渲染。当前版本日志通过 Vite 静态收录 `docs/releases/v*.md` 并按 RuntimeInfo.version 匹配，不新增联网读取接口；开发服务仅额外开放该发行说明目录。

`infrastructure/appinstall` 在 main 初始化 profile 前分流受限辅助模式，按完整程序路径请求正常退出或超时终止；NSIS 沿用旧登记目录并保留数据。独立更新辅助进程等待提权安装结果，再以原用户令牌重新启动。Release 先 build／verify／package，再在 draft 上传完整资产并最终发布。无需新依赖或迁移，见 ADR-017、`product/UPDATE.md`、`development/RELEASE.md`。

## v1 导入与更新渠道（2026-10-18）

`infrastructure/legacy` 只读、有界解析固定旧文件并兼容 Windows v1 DPAPI entropy；`application/legacyimport` 预览脱敏结果、复核文件快照并逐账号调用既有创建事务。`account.ImportLegacyKey` 复用校验／密文保存／事务失败清理，确定性旧身份及目标 Key 检查提供幂等性。Wails 串行化导入操作，不自动扫描、不迁移订阅登录或改写客户端；无需数据库迁移。

`version.Compare` 保留预发布优先级；`infrastructure/update` 对 Beta 使用有界分页，稳定渠道使用正式端点，校验标签并构造可信发布链接。渠道配置复用 profile 原子文件和设置锁，未明确选择时跟随应用版本；前端仅按需联网并在渠道切换后清除旧结果。边界见 ADR-016、`product/UPGRADE.md`。

## 同通道账号故障切换（2026-10-18）

`application/routing.ResolvePlan` 复用既有 evaluate，并区分手工固定和兼容别名；`application/gateway` 在冻结服务商／认证／计费／地区及逐次版本检查后执行最多三次顺序尝试。明确拒绝在前一个响应关闭及凭据回调退出后才换账号，开始生成后不重放，固定 Codex 端点首事件明确额度拒绝的例外见 ADR-015。短期健康状态使用有界内存、失败代次及单恢复资格；单请求内存凭据摘要排除重复 Key，无后台探测或新增依赖。

迁移 033 保存开关与请求子尝试；`proxy.Trace` 延迟父账号绑定到最终消费／原上游 usage，`application/activity` 保留原 subject 保护、一次逻辑计数及累计，并提供可选详情／幂等恢复／级联清理。订阅读取在等待锁后复核配置版本。Wails 只提供设置／运行快照，UI 沿用现有查询和详情。范围及取舍见 ADR-015、`product/FAILOVER.md`。

## Kimi Code、Pi、Factory Droid 与 Goose（2026-10-18）

`application/agentconfig` 增加四个精确客户端 ID，沿用 Chat 目录、独立接入 Key、模型选择持久化及加密备份；Kimi 根据当前／旧 Python 配置选择协议。Pi／Goose 使用固定关联路径的有界双文件快照，逐文件版本校验和失败回滚，不引入 SDK、运行时或数据库迁移。`infrastructure/agentinstall` 增加固定官方入口、CLI 版本与 Goose 桌面检测；前端复用产品分组及详情。实现边界见 `product/KIMI_PI_DROID_GOOSE.md`。

## Kilo／Qwen／MiMo Code 客户端（2026-10-17）

`application/agentconfig` 新增三个独立接入 ID，复用既有加密备份、版本校验、Key 鉴权
与目录刷新。Kilo／MiMo 复用 JSONC 提供商合并器；Qwen 使用用户设置的模型列表、专用
环境引用和 OpenAI Chat 认证选择，保留其他协议与 OAuth 文件。配置路径遵循各引擎
当前环境和文件优先级；桌面宿主的独立目录／内联覆盖不凭空推测。安装检测与打开使用
固定产品 ID，未经核实的安装包只提供官方入口。无新增依赖、迁移或跨层依赖。
MiMo 的国内／国际桌面目标各自检测和打开，使用已验证的 `Xiaomi MiMo`／`Xiaomi MiMo AI`
产品名与主程序名；兼容缺失 Publisher／InstallLocation 的 NSIS 项，保持两版状态独立。

Kilo 实际发送纯文本内容数组，`core/proxy` 在既有校验前将有界 `text` 部分合为字符串，
保留工具和扩展字段；图片／未知部分、超量或超长内容仍拒绝。字符串请求保持原字节。
详见 `product/KILO_QWEN_MIMO_CODE.md`。

## Harness／OpenCode 客户端（2026-10-17）

`application/agentconfig` 扩展 OpenCode 共用配置和 Harness 两个 profile，不修改核心代理
协议。OpenCode 使用 HuJSON 增量修改 JSONC；Harness 使用 YAML 节点保留设置，通过受控
文件快照将 profile 与单个凭据引用一起校验／备份／回滚，恢复不会覆盖共享凭据文件中的
其他项。沿用现有 DPAPI 备份表和精确鉴权白名单，无迁移；仅传递本地接入 Key。
安装器返回明确的可安装标记；未核实渠道的新目标只提供官方说明和固定本机打开入口，
不能由前端传递任意路径或命令。见 `product/HARNESS_OPENCODE.md`、ADR-005。

## Google 账号资源与 Agent 模型（2026-10-17）

API Key 项目资源内嵌对应账号卡片／列表，共享查询保持项目维度，配额总览仍按项目归组。
Antigravity 第三方文本型号只按官方选择器与精确适配白名单发布；订阅路由目录开放
Responses／Messages，普通 API Key 保持 Chat。网关复用 `core/agentprotocol` 的文本与
工具转换，Chat 保留增量 SSE，其他协议缓冲完整结果；256 条／1 小时的授权与内容摘要
隔离内存缓存恢复工具签名，不保存对话正文。账号“同步到 AI Agent”沿用 ModelSync
和受管菜单刷新，不新增接口、数据表或依赖。

## River 内置推理（2026-10-17）

迁移 029 追加第十一家内置服务商。`provider/river` 使用标准库原生 Chat／Responses HTTP／SSE，Messages 复用现有文本工具转换并缓冲完整结果。账号、DPAPI、目录凭据版本校验、路由和原上游 usage 沿用现有边界。模型预设与实时发现区分，仅开放已核对的六款文本模型（含独立的 DeepSeek V4.1 Flash 1017 版本、262k 窗口的 Qwen3.8-27B-FP8 与 Kimi-K3）；详情见 `docs/product/RIVER.md`。

迁移 030 将 River 旧优先级合并到逻辑型号；`provider/river` 集中维护公共 ID／短名称与上游 ID 的精确映射。路由先按逻辑型号选账号，再还原所选提供商的实际 ID；网关对默认映射和显式别名均改写正文。公共目录去重，兼容目录保留旧原始 ID 及 Claude Desktop 摘要；账号快照仍保存官方原始 ID。Claude 的 DeepSeek 普通／1M 双选与已实测订阅目标的独立规则分别维护。

## Google Antigravity 订阅（2026-10-16）

订阅额度通过独立 `GoogleSubscriptionQuota` → `application/googlesubscription.ReadQuota`
→ `provider/antigravity.ReadQuota` 读取 `retrieveUserQuotaSummary`，保留官方分组与窗口。
DTO 仅包含额度、标签与时间，比例／重置严格验证；读取前后核对授权版本，网络不占用
整个刷新互斥锁。前端与其他订阅共用实际 RPC 串行队列，详情／总览共享 60 秒缓存，
仪表盘默认不触发上游。没有新依赖、迁移、推理请求或额度历史持久化。

`GoogleSubscriptionModels` 复用相同授权版本保护，独立读取官方模型选择器引用，
过滤内部条目并标记现有网关适配状态；前端模型缓存与额度缓存分离，详情／总览共用。
不改变路由既有 Gemini 模型及历史别名兼容行为。

`provider/antigravity` 使用标准库实现独立 Google OAuth、账号项目／模型查询与
Gemini Chat JSON／增量 SSE 转换；只接受固定官方 HTTPS 主机并保留工具签名。
`application/googlesubscription` 管理一次性回调、超时、取消及刷新互斥，
`application/account` 复用 DPAPI 保护 token bundle；模型目录的授权版本检查
拒绝旧登录响应，普通 token 轮换则在同一事务内保留原目录。Wails 既有订阅绑定
按 Google／Codex 分发，共享前端会话组件和变更事件，Core 不依赖两者。
无新依赖／迁移，不跨计费通道重试。见 ADR-013 与 `product/GOOGLE_SUBSCRIPTION.md`。

## Kimi Code 与默认使用顺序（2026-10-16）

迁移 028 追加账号计费字段及 Kimi 首选计费／地区表，旧账号按量身份和目录版本保持。`provider/kimi` 按账号固定解析普通／coding 两地区入口及原生模型映射，沿用保护凭据回调与原生三协议／SSE。路由共用计费筛选后应用地区顺序，目录使用实际账号能力，旧通道／Claude ID 仅兼容解析。Core 有界保留真实客户端 User-Agent，订阅上游原样使用，不依赖 Wails 或 React；订阅余额／发现不调用未核实接口。前端账号、设置、未知资源及受管目录复用既有组件。见 ADR-012、`product/KIMI.md`。

## StepFun 默认计费顺序（2026-10-16）

迁移 027 独立保存 StepFun 首选计费方式，初始 Step Plan 优先；与 MiMo 共用应用层合格候选筛选及前端设置保存组件，保留服务商优先级、账号稳定顺序与各自缓存／持久值。公开目录移除 StepFun 自动通道副本，旧通道及 Claude ID 沿用兼容目录解析；Router 能力、账号版本和原生协议边界不变。见 ADR-011、`product/STEPFUN.md`。

## MiMo 默认计费顺序（2026-10-16）

迁移 026 保存 MiMo 的应用级首选计费方式，初始 Token Plan 优先；路由快照读取持久设置，在每个服务商内过滤合格计费通道后复用核心账号选择，保留固定账号与服务商优先级。公共目录停止生成 MiMo 通道副本，兼容目录仅供旧 Claude 上下文／桌面编码 ID 解析。Wails 设置绑定复用受管目录刷新，前端沿用 TanStack Query 的读取、即时保存及互斥；无新的依赖、凭据处理或失败重试。见 ADR-010、`product/MIMO.md`。

## 小米 MiMo Token Plan 多集群（2026-10-15）

迁移 025 在账号元数据加入计费方式、集群及通道版本，并扩展统一目录版本视图。`provider/mimo` 在原生客户端允许 cn／sgp／ams 三个精确官方套餐主机，按通道校验 Key 和模型，复用原有协议与安全边界；普通按量入口保持兼容。应用层目录、路由、客户端菜单共用结构化别名与账号版本，转发在 `UseAPIKeyAt` 中执行，历史保存当次地区／计费方式。前端新增／批量／编辑及资源显示沿用既有模式，官方套餐额度保持未知、只打开固定平台页，无自动 Cookie 获取和新增依赖。见 `product/MIMO.md`。

## Kimi 普通 API 余额（2026-10-15）

`provider/kimi.ReadBalance` 复用固定地区及禁止重定向的原生 HTTP 客户端，严格校验成功状态和有界十进制响应。`application/balance` 在受保护账号版本回调内查询并复核地区／版本，以独立 Kimi DTO 返回可用、代金券及现金金额，保留负现金与精度；可用状态采用精确十进制比较。账号详情／配额和仪表盘沿用共享缓存与有界队列，无新增接口方法、迁移或依赖。见 `product/KIMI.md`、`product/BALANCE.md`。

## MiniMax 双平台／两类 Key（2026-10-15）

迁移 024 保存 MiniMax 账号地区、计费类型和版本；旧 URL 只能确定地区，计费类型待用户确认。`provider/minimax` 使用固定现行 `.cn`／`.io` 主机和受保护 Key 回调处理原生三协议与模型发现，不跨通道回退。目录版本、别名路由、在途快照和历史计费身份沿用 Step／Kimi 模式。`application/minimaxquota` 查询固定 `www` 官方订阅入口并在返回前复查账号，前端共享有界缓存；不把次数零值当满额，不将本机 Tokens 当官方剩余。普通余额与高级 Responses 工具保持未开放，详见 `product/MINIMAX.md`。

## 小米 MiMo 原生提供商（2026-10-14）

`provider/mimo` 使用普通按量 HTTPS 域名和 `api-key`，在已有 `UseAPIKey` 回调内转发 Chat、Responses 与独立 `/anthropic/v1/messages`，不引入 SDK。原生 SSE 与思考／工具上下文保持，复用 `proxy.ObserveResponse`。模型发现有界并筛选已核对对话模型；未同步账号提供标记为 preset 的目录，成功快照优先，凭据版本变化后失效。路由、客户端菜单和网关接入检查同步扩展，不新增数据库迁移。首版只公布文本能力与官方 1M 上下文；Token Plan 和多模态尚未接入，见 `product/MIMO.md`。

## Atria 原生提供商（2026-10-13）

迁移 019 追加默认启用的 Atria，018 预留给并行 GPT 长上下文任务。`provider/atria` 通过既有 `proxy.Upstream` 协议转发三种原生 HTTP／SSE，并在受保护 API Key 回调内管理资源和认证。路由与客户端目录共享精确模型 ID 和 256000／文本元数据；`application/modelcatalog` 派生账号预设，来源为 preset、不伪造发现时间。统计仍观察原上游 usage；未确认的发现／余额接口不调用。

## 代理统计（2026-10-09）

2026-10-17：`core/proxy.Trace` 使用单调时钟记录首次有效下游流式内容；HTTP 等完整 SSE 事件刷新，WebSocket 等消息写出，跳过元数据与空事件。迁移 032 保存可空明细及独立桶总和／成功样本，结束事务原子提交并保留幂等与溢出保护。`DashboardRead` 增加可选首字、全部未结束请求和累计提供商分布；网关与首页共用查询缓存／本地更新信号，界面不调用模型，无新增依赖。定义与取舍见 ADR-014。

迁移 009 增加独立 provider_id＋model 累计，与原用量差值事务同步。用量查询新增可选 providerModels 字段，按具体提供商配置展示模型表，保留原全局模型汇总。资源删除和请求淘汰不影响该累计；历史回填不能确定归属时保留历史名称分组。

`core/proxy.Trace` 统一 HTTP／WebSocket 请求 ID 与生命周期，原上游 usageReader 采集官方快照，避免跨协议默认零值污染统计。`application/activity` 实现 RequestObserver，迁移 008 事务更新请求明细及独立累计／每日汇总，记录身份快照，无资源删除外键。Wails 提供薄查询／保留设置绑定，用量与请求页通过 TanStack Query 读取；日志按 request_id 双向关联。见 ADR-006 与 `docs/product/ACTIVITY.md`。

## 本地 Agent 与模型目录（2026-10-09）

2026-10-12：`application/agentinstall` 管理只读检测缓存、单个后台安装任务与结果核对；`infrastructure/agentinstall` 只允许固定的 Windows WinGet 包，检测 CLI／注册表／当前用户 MSIX。Wails 提供快照、重新检测、安装和固定官方说明入口，前端仅在任务运行时轮询。安装不读取客户端认证或会话，不自动升级既有版本，不新增数据库迁移。Codex 安装成功后同步本机版本到配置目录适配逻辑。详见 `docs/product/LOCAL_AGENTS.md`。

2026-10-17：Claude Desktop 增加显式只读更新检查，应用层复核已安装版本并与安装互斥，基础设施只读取固定架构的官方 MSIX 发布重定向，不跟随下载；域名／路径／数字版本无法验证时返回未知，网络错误仅暴露稳定码。界面独立显示加载与结果，不自动检查或升级其他客户端。

发现更新后，同一按钮提供显式后台升级，通过固定 WinGet 商店包执行；复用单任务互斥、ConPTY 进度、轮询和退出取消。安装快照增加可选操作类型与目标版本，只有实际 MSIX 版本达到目标才完成，重新检测不会把旧安装误当升级成功；普通安装仍禁止升级。无需新依赖或迁移。

更新前复用五分钟内服务端验证的发布目标并重新核对本机状态，显式检查仍强制查新。ConPTY 保留脱敏退出码，将无适用更新识别为渠道不可用，提供固定官方下载页入口；前端错误白名单与组件回归共用实际解析，避免网络预检失败落入通用提示。

安装进度通过后台 ConPTY 的 WinGet 输出读取，转换成有界的阶段／百分比／字节数，原文不进入 UI 或日志。安装快照带起止时间，支持无数值时的动态进度反馈。配置重装恢复通过显式重新读取、文件版本校验和迁移 013 的旧备份引用归档完成；新恢复基准与应用版本同事务提交，失败回滚当前文件。

2026-10-10：`core/modelcatalog` 增加中立目录、边界校验与 Codex 格式适配。迁移 011 保存官方元数据和受管目录备份引用；路由按实际选中账号关联目标能力。配置服务自动生成完整目录、保留可用原默认，预览修订绑定目录方式／默认／端口；本地目录与配置双文件版本提交失败时回滚。Codex 内置身份采用本地兼容目录，适用自定义 Provider 可用远程目录；Claude Desktop 使用完整显式列表。见 ADR 008。

`application/agentconfig` 管理固定客户端配置位置、字段合并、版本冲突、DPAPI 备份及独立接入 Key；`application/modelcatalog` 将账号官方目录存入迁移 007 的 `account_models`，路由按凭据／工作区和启用状态校验。Wails 只提供薄绑定。

2026-10-10：`application/routing` 从目录派生默认同名映射，迁移 012 独立保存模型服务商偏好，读取默认列表不创建手工规则。精确规则保持强制目标语义；未命中时由独立核心账号选择函数将优先服务商排在原创建时间／ID 顺序之前。无可用优先候选时回落到其他同名模型候选，网关、预览和客户端目录共享此决策，不引入请求失败重试。

`core/agentprotocol` 负责文本和工具的协议转换；`core/proxy` 负责鉴权、HTTP/SSE 与 WebSocket 生命周期，不读取凭据。`application/gateway` 协调 DeepSeek API Key 和隔离 ChatGPT 订阅回调。`infrastructure/codex` 在内存兼容官方 keyring／age 授权；`provider/chatgpt` 只转发到固定官方端点。原始 Responses 保留流式能力，跨协议有界收集完整结果后输出目标格式。 Codex Compaction V2 通过普通 Responses 保留经校验的功能标记和回合元数据；legacy 独立 Compaction 使用受信请求标志，经固定原生订阅端点返回 JSON。两者均不进入跨协议转换、不修改加密上下文。受管原生 Codex 目录显式声明 freeform 补丁能力，文件变更事件由客户端核心产生。

2026-10-13：迁移 015 在既有模型偏好记录增加有界服务商顺序，将旧首选迁移为单项列表，保留旧字段和首选接口。核心账号选择先按服务商顺序，再按创建时间／ID；不可用的服务商跳过，未排序候选沿用自动选择。Wails 增加顺序保存接口，默认映射返回可用性与完整顺序，预览返回实际优先级；网关与客户端目录继续复用同一解析，无请求失败重试。

客户端会话身份保护及官方加密存储兼容见 ADR 005，第一版能力边界见 `docs/product/LOCAL_AGENTS.md`。

## 阶跃星辰账号级通道（2026-10-14）

迁移 021 保存 Step 专用区域／计费方式和配置版本，`account_catalog_versions` 将凭据与配置共同绑定模型快照。`provider/stepfun` 只解析四类固定官方 HTTPS 入口，复用受保护 Key 回调与原生三协议 HTTP／SSE。路由从账号选项生成通道别名，混合池的裸模型拒绝歧义，已解析请求和取 Key 时均检查账号快照；不跨平台或计费模式重试。迁移 022 保存当次地区／计费方式，账号用量身份按通道分离。

普通余额采用独立 DTO 保留 prepaid／postpaid、十进制金额及累计分项，不伪造币种或订阅 Credit。Step Plan 目录为官方预设，剩余资源未知；详情和总览共用缓存及固定官方入口。见 `docs/product/STEPFUN.md`。

## Kimi 普通开放平台（2026-10-14）

迁移 023 保存账号级国内／海外选项，并扩展统一目录版本视图；旧空地址保留原海外语义，未知自定义地址不猜平台。`provider/kimi` 使用固定官方主机及原生协议，Messages 为 `/anthropic/v1/messages`；K3 Responses 无状态并保留命名空间／自定义工具及推理历史，K2 Responses 不声明支持。地区别名与裸名歧义共享真实路由决策，在途请求／目录同步校验版本；复用 DPAPI、SSE、缓存 Token 口径及当次地区记录，未新增 SDK。见 `product/KIMI.md`。

## System Overview

2026-10-13：迁移 017 和 `application/quotaactivation` 管理默认关闭的自动额度激活授权、周期登记和单后台检测循环。复用订阅身份校验／隔离令牌和固定 ChatGPT Responses 适配器，绕过模型路由固定原账号。发送前事务登记，未知结果只复查，独立额度信号更新前端共享缓存。生命周期由 Wails 启动／取消／有界关闭；决策见 ADR-009。

2026-10-13：迁移 016 保存应用级 Codex WebSocket 开关，默认开启。`application/gateway` 设置服务通过 Core 的只读策略回调，在鉴权后控制新握手及连接内后续创建响应；读取失败拒绝访问并返回稳定错误码。Wails 提供薄读写接口，OpenAI 账号设置共用 Query 缓存，不改写客户端身份／认证或配置。

仪表盘统计由 `application/activity` 的迁移 010 时间桶承担。开始、用量差值、结果及恢复同事务更新，读取根据客户端本地日历的 UTC 边界聚合。桌面适配层合并只含变更信号的 `activity:updated` 事件；首页资源只订阅现有缓存，主动操作才请求官方接口。决策见 ADR-007，页面边界见 `docs/product/DASHBOARD.md`。

OmniProxy is a local desktop application built as three layers:

```text
┌────────────────────────────────────────────┐
│ Desktop Shell (Wails 3 + React frontend)   │  internal/transport/wails + frontend/
├────────────────────────────────────────────┤
│ Application Services (use cases)           │  internal/application/<feature>
├────────────────────────────────────────────┤
│ Core (gateway, routing, scheduler, …)      │  internal/core/…
├────────────────────────────────────────────┤
│ Infrastructure (db, credentials, logger)   │  internal/infrastructure/…
└────────────────────────────────────────────┘
```

The Core must stay independent of Wails and React: if both were deleted, the
Core would still compile and run behind the local HTTP Control API.

## Major Components

| Component            | Location                              | Responsibility                                            |
| -------------------- | ------------------------------------- | --------------------------------------------------------- |
| Desktop shell        | `internal/transport/wails`            | Wails app, window, typed bindings, lifecycle              |
| Control API          | `internal/transport/httpapi`          | Local loopback HTTP API (chi) for CLI/agents/MCP          |
| Application services | `internal/application/<feature>`      | Use-case orchestration shared by both transports          |
| Core                 | `internal/core/…`                     | Gateway, router, scheduler, quota, usage, model registry  |
| Provider adapters    | `internal/provider/<name>`            | Per-provider capability behind one adapter interface      |
| Client integrations  | `internal/integration/<client>`       | Detect/read/backup/apply/restore/validate client configs  |
| Infrastructure       | `internal/infrastructure/…`           | SQLite database + migrations, credential store, logger    |
| Runtime profile      | `internal/platform/profile`           | Production/development/test isolation (ports, data dirs)  |
| Frontend             | `frontend/src/…`                      | React SPA: pages, features, components, hooks, services; all user-facing copy goes through `frontend/src/i18n` (zh/en) |

## Component Responsibilities

DeepSeek 余额查询通过 Wails `AccountBalance` → `internal/application/balance` → `internal/provider/deepseek` 实现。应用层核对账号归属，在 account.UseAPIKey 回调内请求固定官方地址；返回金额文本与币种，不暴露凭据。无需启动网关，无余额历史落库，前端按账号版本单独缓存。见 `docs/product/BALANCE.md`。

订阅额度查询通过 Wails `SubscriptionQuota` → `internal/application/subscription` → `internal/infrastructure/codex` 读取，返回窗口剩余百分比、重置时间，以及界面读取时的公开重置卡汇总。默认路径是官方 HTTP 额度接口（`/backend-api/wham/usage`，只使用本地隔离授权材料，不启动子进程）；接口拒绝授权时直接返回未授权，传输或协议失败、以及需要续期时才回退同一官方组件的 stdio 协议。界面读取并行请求同一前缀下的重置卡汇总（`/backend-api/wham/rate-limit-reset-credits`），失败只让该部分保持未知，不影响窗口；后台观察与调度不请求该接口。账号元数据列表不触发网络查询；前端单独按需缓存额度，既有操作互斥限制子进程数量，失败不改变授权；瞬时失败在留存窗口内继续显示上次结果，确定性失败立即透出。具体边界见 `docs/product/SUBSCRIPTION.md`。

手动重置卡使用通过同一官方组件完成，账号应用服务维护迁移 006 的操作记录。调用前持久化幂等键和身份归属，兑换结果不确定时保留 pending，核对复用同一键；完成回执和刷新失败独立处理，不由前端推算额度恢复。见 ADR-004。

### Desktop shell (`internal/transport/wails`)

Creates the Wails application and the main window, registers bound services
(the `AppService`), and manages startup/shutdown. It contains no business
logic. It is the only package allowed to import the Wails runtime.

On Windows, the shell also owns the system tray and the window-close hook.
Closing the main window exits by default; a persisted setting can hide it to
the tray instead. The tray menu restores the window or quits through the normal
shutdown path. Login autostart uses Wails' per-user Windows registration and
is exposed only in the production profile.

Single instance is enforced before any shared state is touched.
`internal/platform/singleinstance` takes a named mutex per profile application
ID from `main.go`, ahead of the configuration, the database, the migrations and
the logger; a later launch signals the holder's named activation event and
exits with code 0 without opening the database or rewriting the configuration.
The holder then shows and focuses its main window, including from the tray or a
minimised state. Because the identity is the profile application ID, the
production, development and test profiles still run side by side.

### Control API (`internal/transport/httpapi`)

A chi router bound to `127.0.0.1:<control port>`. External clients use it to
query health and (later) drive the gateway. The desktop UI does **not** call
it; the UI uses Wails typed bindings.

### Application services (`internal/application/<feature>`)

One package per feature area (account, gateway, provider, quota, routing,
settings). Both transports call into these services; neither transport
duplicates business logic.

> Current state: `internal/application/provider` manages fourteen default-enabled
> built-in providers and custom OpenAI-compatible endpoints in SQLite and is
> exposed through Wails bindings. It also provides a bounded, unauthenticated
> endpoint reachability check. `internal/application/account` manages API Key
> account metadata and protected credentials through Wails bindings. The Control
> API still exposes only `/healthz`. The gateway forwards DeepSeek,
> ChatGPT / Codex subscription, River, Atria, MiMo, StepFun, Kimi, MiniMax, Google Chat, HowToFix Chat, and DuMate Chat requests; other provider adapters are pending.

账号单个创建接受空名称并生成 Key 前最多 8 个 Unicode 字符的名称；批量创建只接受提供商 ID 和 1–100 个 Keys，先完整校验，再通过 SQLite 事务统一保存元数据。任一写入失败时回滚本批元数据并清理已写入的凭证；清理失败会向调用方返回错误。自动名称包含用户明确要求的 Key 前缀，不得将名称写入日志。

前端新增账号弹窗提供单个／批量方式，批量每行一个 Key、不提供名称输入；总览和详情共享 Radix AlertDialog 删除确认，只有确认后才调用删除服务。

账号详情的卡片与列表复用时间显示、启停、删除和密钥预览组件，展示偏好保存在 Zustand。查询缓存仅存新的密钥接口返回的脱敏字符串。复制由 Wails 适配层在受控凭证回调内直接写入系统剪贴板，复制方法不返回密钥内容；解密字节在回调结束后清理。较短密钥的预览全部遮掩，凭证读取失败时提供重试，余额未接入时继续显示待接入。

账号编辑复用统一弹窗，只提交名称和可选的新 Key。替换时先写新凭证，再通过事务与原引用／更新时间条件切换数据库引用；提交失败清理新凭证，原凭证不受影响。提交成功后清理旧凭证，清理失败由 UpdateResult 的警告标志报告，避免将已更新误报为未保存。前端提交结束清理 mutation 输入状态，并刷新元数据和脱敏预览。

`internal/application/subscription` 管理 OpenAI 的 ChatGPT 订阅授权生命周期；`internal/infrastructure/codex` 通过本机官方 app-server 的 stdio 协议实现浏览器／设备码登录、取消、刷新和退出。每个账号使用固定缓存根目录下的随机 CODEX_HOME，强制 keyring，实际令牌由官方组件管理；DPAPI 引用只保存隔离配置定位。迁移 004 保留 API Key 默认值并增加安全身份元数据。重新授权先暂存新配置，成功切换后清理旧配置，失败清理保留引用／标记以便重试。Wails 事件只携带变更信号，前端订阅后补读会话状态；不会读取用户默认 Codex 登录。详见 `docs/product/SUBSCRIPTION.md` 和 ADR-003。

普通状态刷新使用托管身份只读路径，不强制 OAuth；只有缺少工作区标识时补读附加元数据。RPC 保留截止时间／取消的类型原因，状态刷新失败不改写已保存授权。前端临时反馈沿用 5 秒 StatusToast，错误关联提交时账号版本，真实身份／存储故障仍内联展示。实际额度与模型请求的身份校验、登录完成同步和凭据消费边界不变，无新增迁移或依赖。

### Core (`internal/core/…`)

Pure Go business logic: the proxy server, request parsing, model routing,
account scheduling, quota tracking and usage collection. No HTTP framework
types, no Wails types, no database types in its public API.

当前 `internal/core/proxy` 使用标准库 `net/http` 实现 loopback 监听、启停串行化、请求校验、资源边界和普通／SSE 响应。`Upstream` 只使用 context、字节和 io.Reader 等 Go 类型，不携带凭证。`internal/application/gateway` 每次重新检查提供商与账号启用状态，在已有 UseAPIKey 回调内调用 `internal/provider/deepseek`。精确路由、同池故障切换与 OpenAI 订阅队列／平衡轮换已接入；更广泛的负载调度尚未实现。

`internal/core/routing` 提供模型名校验、精确规则匹配、顶层 model 改写和纯元数据账号选择；`internal/application/routing` 通过迁移 003 的 model_routes 表保存规则，校验具体提供商与固定账号归属，并生成同源的列表诊断和只读匹配预览。网关使用可选 RequestRouter／ModelCatalog 接口解析后检查实际模型，并在 /v1/models 动态公布可解析别名。规则保存后即时生效，异常规则不静默回退。目标标识有意保留而不设置删除外键，资源删除后显示异常，保持既有删除 API 行为。详见 `docs/product/ROUTING.md`。

DeepSeek 适配器在回调结束前关闭响应，禁止上游重定向，仅接受 HTTPS 或明确配置的本机 HTTP 端点。客户端 Header 不透传；上游错误只向客户端返回稳定代码。代理日志只记录模型、流式标记、分类和耗时，不保存提示词、回复或密钥。

`internal/core/netproxy` 负责出站代理：端点解析（`mixed:10808`、`socks5h://…`、纯端口形式）、mixed 端口的协议探测（SOCKS5 greeting 与 HTTP CONNECT 状态行，不产生真实出网流量）、本机端口发现，以及按请求上下文里的提供商身份分流的上游 `RoundTripper`。各提供商适配器只在自建 Transport 时调用 `netproxy.Wrap`，本地超时与 TLS 配置保持不变；未安装 Resolver 时原样返回，测试与旧行为一致。网关推理、透明转发与连通性探针写入提供商作用域；账号额度／余额／积分、模型目录、登录轮询与令牌续期通过 `account.Item.OutboundContext` 写入同一身份，只有既无账号也无提供商身份的调用才回退到目标主机名匹配。代理层故障换算成 `proxy_unavailable`／`proxy_protocol_mismatch`／`proxy_not_configured`，不参与账号换号与冷却。设置读取由 `internal/application/proxysettings` 实现（迁移 044 的 `proxy_settings` 单例与 `providers.proxy_mode`）。详见 `docs/product/NETWORK_PROXY.md` 与 ADR-025。

桌面绑定提供 GatewayInfo／GatewayStart／GatewayStop／GatewayTest。状态变化通过类型化 `gateway:status` 事件通知前端重新读取快照，避免事件乱序覆盖真实状态；无轮询。关闭网关和退出应用都会取消在途请求。HTTP Control API 仍只提供健康检查，与代理端口、桌面绑定分离。

### Infrastructure

- `infrastructure/database`: opens SQLite via `database/sql` (pure-Go
  `modernc.org/sqlite` driver) and applies embedded SQL migrations from
  `migrations/`. The schema only changes through migrations; `schema_version`
  records what has been applied.
  启动编排在写入前调用只读历史布局识别：已知不兼容统计库隔离到原目录的 `v2` 子目录，持久目录配置不触发搬迁；已有有效 v2 库沿用，混有账号／后期迁移或未知布局时明确失败。Windows 在桌面框架初始化前也能显示失败提示，并先关闭日志文件确保诊断落盘；见 `product/UPGRADE.md`。
- `infrastructure/logger`: structured `log/slog` setup with a central
  Redactor; sinks are console, rotating file and an in-memory UI buffer.
  The UI buffer exposes bounded structured snapshots with sequence cursors.
  The Wails adapter coalesces `logs:updated` notifications; the logs page reads
  deltas through bindings and handles pause, filtering and cache eviction.
  See `docs/product/LOGS.md` for export and redaction boundaries.
- Credential storage: per-user DPAPI-protected files under each Windows
  profile's data directory (ADR-002). The database stores only a
  `credential_ref`, never a plaintext secret.

### Runtime profile (`internal/platform/profile`)

Production, development and test profiles resolve their own app ID, data
directory, proxy port, control port and log directory. Dev and production
never share a data directory. The active profile comes from the build tag
(`production` for `wails3 build`) and can be overridden with
`OMNIPROXY_PROFILE`.

The proxy port resolves in this order: `OMNIPROXY_PROXY_PORT` →
`app.json` `proxyPort` → the profile default (3000/3001/3002). The persisted
value is the port the gateway actually listens on; when it is already taken the
desktop layer moves to the next free port in the same range, persists it and
rewrites the loopback addresses it had written into managed client configs
(`agent_backups.applied_hash` still matching the file). Configs edited outside
the app are left untouched and reported to the UI. A port pinned by
`OMNIPROXY_PROXY_PORT` is never avoided automatically.

The data directory resolves in this order: `OMNIPROXY_DATA_DIR` →
`app.json` `dataDir` → the installer's `data-dir.txt` next to the executable →
the profile default (`%APPDATA%\<app>`). The installer file only carries the
setup-time suggestion for users who have not chosen a location themselves, so
a relocation made in the app is never undone by a reinstall or a silent update.
A chosen directory that cannot be created falls back to the profile default
with a warning instead of blocking startup. The Windows installer reads and
writes this preference through the app binary's `--omniproxy-installer-*`
helper modes, so an upgrade shows the folder actually in use and refuses to
switch while that folder still holds a database; relocating existing data stays
an in-app action that moves and can revert it. The legacy `data-dir.txt`
written by Beta.33 installers is still honoured as the lowest-priority default.

## Data Flow

Request path (target architecture):

```text
AI client
  → HTTP Gateway (core/proxy)
  → Request parser
  → Model router (core/routing)
  → Account scheduler (core/scheduler)
  → Provider adapter (provider/<name>)
  → HTTP transport
  → AI provider
```

Response path:

```text
AI provider
  → Provider adapter
  → Response transformer
  → Usage collector (core/usage)
  → client
```

UI path:

```text
React
  → Wails typed binding (frontend/bindings, generated)
  → Application service
  → Core / Infrastructure
```

External client path:

```text
CLI / agent / MCP
  → HTTP Control API (loopback)
  → Application service (same services as the bindings)
  → Core / Infrastructure
```

Real-time updates reach the UI through Wails events (e.g. `proxy:started`,
`request:completed`, `quota:updated`), not through polling.

## External Dependencies

- AI providers: OpenAI, Anthropic, Google, DeepSeek, Zhipu AI, Moonshot AI/Kimi,
  MiniMax, Xiaomi MiMo, StepFun, Atria, River, Oxion AI, HowToFix, Baidu DuMate, WorkBuddy AI, and OpenAI-compatible endpoints. Fifteen named
  provider kinds are persisted and enabled by default, with user-controlled
  switches. Custom OpenAI-compatible endpoints can be added separately;
  request adapters other than DeepSeek, ChatGPT / Codex, River, Atria, MiMo, StepFun, Kimi, MiniMax, Google Chat, HowToFix Chat, WorkBuddy AI Chat, and DuMate Chat are pending.
- Local AI clients whose configs are managed: Codex, Claude Code, Gemini CLI,
  OpenCode.
- GitHub Releases + Wails updater for application updates.
- Windows DPAPI for local credential protection; Keychain / Secret Service
  adapters may be added when those platforms are supported.

## Architecture Boundaries

1. Core does not depend on Wails.
2. Core does not depend on React.
3. The UI never touches SQLite directly.
4. The UI never touches the credential store.
5. Providers never render UI.
6. The HTTP API and the Wails bindings share the same application services.
7. Business logic never lives inside React components.
8. Credentials never reach logs (central Redactor).
9. Real-time state uses events, not polling.
10. New providers are added as adapters, not by modifying the gateway core.

These boundaries are enforced by review; several are additionally enforced by
package layout (`internal/…` import rules).
