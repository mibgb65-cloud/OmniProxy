# Current Development Status

当前状态看板。完整任务信息见 `docs/tasks/`（Source of Truth）。

已发布：[TASK-20261224-003](../tasks/completed/2026-12/TASK-20261224-003-release-v2.5.2.md) 已发布 [v2.5.2](https://github.com/mibgb65-cloud/OmniProxy/releases/tag/v2.5.2) 正式 Latest（2026-12-24 20:39:45 Asia/Singapore）。托管 CI、`publish=false` 预检、托管构建／自签／发布全部成功；公开安装器 21,977,696 字节，SHA256 `c82830ea09ab8b7cbc9c92342dd0cb845a91c5227e5128fabf1c97b46b276a68`，与 GitHub 资产摘要一致。发布提交 `cf3396b0a`。

本地构建：[TASK-20261224-002](../tasks/completed/2026-12/TASK-20261224-002-build-local-v2.5.2-beta.17.md) 已交付 [v2.5.2-beta.17](../releases/v2.5.2-beta.17.md) Windows amd64 本地安装包，包含跨电脑加密迁移包（`d144f3077`）。完整质量门、NSIS 打包、Windows 版本资源与 SHA256 复验通过；安装包未签名、未安装、未公开。SHA256 为 `0f08f4898d9b5d3d3b3e26e213c3a1f867db5130bdfb63b343e12f0abb435555`。版本准备提交 `5cb0aab38`。

已完成：[TASK-20261224-001](../tasks/completed/2026-12/TASK-20261224-001-migration-package.md) 新增跨电脑迁移包：设置 → 数据存储支持口令加密导出／预览后合并导入，迁移账号凭证、配置、客户端接入 Key、用量与请求历史（请求正文可选）；Codex 隔离订阅登录转为网关自管，重复账号跳过，失败回滚。`task verify` EXIT=0（Go 全包、前端 167 文件／1024 项、Windows 构建）。实现提交 `d144f3077`。

本地构建：[TASK-20261223-002](../tasks/completed/2026-12/TASK-20261223-002-build-local-v2.5.2-beta.16.md) 已交付 [v2.5.2-beta.16](../releases/v2.5.2-beta.16.md) Windows amd64 本地安装包，包含 Gemini 新模型名适配（`63589693f`）。完整质量门、NSIS 打包、Windows 版本资源与 SHA256 复验通过；安装包未签名、未安装、未公开，待用户本地覆盖更新。SHA256 为 `c04d6f0d94dbff635bd4290c0db5990e7010d178c8dc23e6f4f631bee6b80dc5`。版本准备提交 `3fe0284f3`。

已完成：[TASK-20261223-001](../tasks/completed/2026-12/TASK-20261223-001-gemini-helium-model-catalog.md) 适配 Gemini 新模型名（`gemini-helium` 家族、`-tiered-` 变体、`gemini-nano-banana-3`）：家族名 + `xhigh` 只匹配直接变体，`gemini-helium`／`gemini-4-hydrogen` 不再误选 `…-tiered-xhigh`；`gemini-nano-banana-3` 作为图片生成模型不再进入 Google 聊天目录。`gemini-helium-*` 用量按现有家族规则归并，未核对官方价格前保持无价（`—`）。`task verify` EXIT=0（Go 全包、前端 166 文件／1021 项、Windows 构建）。实现提交 `63589693f`。当日 `access_denied`／`invalid_request` 失败集中在 `@netava.net` Workspace 账号，与模型改名无关。

本地构建：[TASK-20261219-002](../tasks/completed/2026-12/TASK-20261219-002-build-local-v2.5.2-beta.15.md) 已交付 [v2.5.2-beta.15](../releases/v2.5.2-beta.15.md) Windows amd64 本地安装包，包含 Google Workspace 商业套餐账号信息与额度分组说明适配（`3b73b9af9`）。完整质量门、NSIS 打包、Windows 版本资源与 SHA256 复验通过；安装包未签名、未安装、未公开，待用户本地覆盖更新。SHA256 为 `75827d4f9b6899949541f3ceb02c12582f7b53d5a43ff5ed60ec4f55ac631a51`。版本准备提交 `8eecdd2ca`。

已适配：[TASK-20261219-001](../tasks/completed/2026-12/TASK-20261219-001-google-workspace-subscription-adaptation.md) Google Workspace 商业套餐 `ws-gemini-teams-standard-tier`：套餐徽章／账号分区显示官方名称「Gemini Teams Standard」；`retrieveUserQuotaSummary` 返回的官方分组 `description` 已解析并展示，`Third-Party Models` 使用统一展示名。实测确认 Google 不向该套餐返回数值额度窗口（额度由组织管理员管理／按量计费），界面展示官方说明而不伪造窗口。`task verify` EXIT=0（Go 全部包、前端 166 文件／1021 项、Windows 构建）。实现提交 `3b73b9af9`。

本地构建：[TASK-20261217-002](../tasks/completed/2026-12/TASK-20261217-002-build-local-v2.5.2-beta.14.md) 已交付 [v2.5.2-beta.14](../releases/v2.5.2-beta.14.md) Windows amd64 本地安装包，包含 `agy` 组件体积上限修复（`e816b728d`）。完整质量门、NSIS 打包、Windows 版本资源与 SHA256 复验通过；安装包未签名、未安装、未公开，待用户本地覆盖更新。SHA256 为 `a00c2aca7186eaa33b753d8c9f7f7533446968a0e7cb7d37c8c1bad6f38db31f`。版本准备提交 `e6d708b2a`。

已修复：[TASK-20261217-001](../tasks/completed/2026-12/TASK-20261217-001-agy-oauth-config-size-limit.md) Google AI 订阅登录报「无法识别本机 Antigravity 客户端配置」：官方 `agy 1.5.31` 体积约 294 MiB，超过 `InstalledOAuthConfig()` 旧的 256 MiB 上限；组件读取上限调整为 1 GiB，客户端 ID 与配置指纹校验不变。本机 `OMNIPROXY_TEST_AGY_CONFIG=1` 组件识别与 `task verify`（前端 165 文件／1017 项、Go 全部包、Windows 构建）通过。实现提交 `e816b728d`。

本地构建 [TASK-20261212-002](../tasks/completed/2026-12/TASK-20261212-002-build-local-v2.5.2-beta.13.md) 已交付 [v2.5.2-beta.13](../releases/v2.5.2-beta.13.md) Windows amd64 安装包，包含 Codex 网关模式切换（`e72ba2cd`），版本提交 `24bea055`。迁移 `059` 默认启用全部模型。生产质量检查、NSIS 打包、版本资源、内含程序及摘要复验通过。安装包未签名、未安装、未公开。SHA256 为 `f16d337657168eeb611c15f6059d69009f0cd6a6f10ff0e1793dbc37bead5272`。

已完成 [TASK-20261212-001](../tasks/completed/2026-12/TASK-20261212-001-codex-gateway-modes.md)。Codex 网关支持官方模式与全部模型切换。官方模式只在同池 Codex 登录账号间平衡，全部模型模式默认保留多服务商。两种模式均保留 OpenAI 原名。迁移 `059`，实现提交 `e72ba2cd`。开发模式质量门通过，前端 1017 项测试通过。

本地构建：[TASK-20261204-004](../tasks/completed/2026-12/TASK-20261204-004-build-local-v2.5.2-beta.12.md) 已交付 `v2.5.2-beta.12` Windows amd64 生产安装包，内容为用量页按模型显示成本估算（实现 `2cf02e2d`），同时包含 Beta.11 的发布商官方 API 标价重做（`3175c737`）。完整质量门、NSIS 打包、Windows 版本资源与 SHA256 校验通过（SHA256 `8f044a228ffacb3befd420077ed1ac6ba031f179235df7de147fd08b5ea500ee`）；安装包未签名、未安装、未公开，待用户本地覆盖更新。版本准备提交 `4b8d148b`。

已完成：[TASK-20261204-003](../tasks/completed/2026-12/TASK-20261204-003-usage-cost-by-model.md)：用量页「按提供商与模型」新增每个模型的累计成本估算，实现提交 `2cf02e2d`。累计表没有缓存读取量与逐请求长上下文分档，因此按留存明细的实际折算费率外推；没有留存样本的模型按同提供商缓存命中比例与同阈值长上下文占比回退。无官方价显示 `—`，金额是估算不是账单。`task verify` EXIT=0（Go 全部包、前端 165 文件／1015 项、Windows 构建）；本机数据副本核对累计已知成本约 `$7,746`。

本地构建：[TASK-20261204-002](../tasks/completed/2026-12/TASK-20261204-002-build-local-v2.5.2-beta.11.md) 已交付 `v2.5.2-beta.11` Windows amd64 生产安装包，内容为模型参考价改为发布商官方 API 标价（实现 `3175c737`）。完整质量门、NSIS 打包、Windows 版本资源与 SHA256 校验通过（SHA256 `1ac82dded32364b108d51287e822a89b3b355c3f3b308d89fc8fee25d74576fa`）；安装包未签名、未安装、未公开，待用户本地覆盖更新。版本准备提交 `21524461`。

已完成：[TASK-20261204-001](../tasks/completed/2026-12/TASK-20261204-001-official-model-pricing.md)：模型参考价改为**发布商官方 API 标价**（ADR-032），实现提交 `3175c737`。原静态表只核对过少数 OpenAI 型号，本机实际使用的 `gemini-4-carbon-high`、`gpt-6.2-sol`、`deepseek-ai/DeepSeek-V4.1-Flash-1017`、`claude-opus-5-5-high` 等均无价，且 Anthropic／Gemini／DeepSeek 的缓存读取价口径与官方不符；现按发布商官方价格页覆盖 OpenAI／Anthropic／Google／DeepSeek／Kimi／MiniMax／小米／Z.AI／xAI／StepFun／Qwen 共 92 个价格条目，加入档位、仓库前缀、装饰 ID、日期版本归一与官方长上下文分档，无官方价仍显示 `—`。`task verify` EXIT=0（Go 全部包、前端 165 文件／1015 项、Windows production 构建）。

本地构建：[TASK-20261203-002](../tasks/completed/2026-12/TASK-20261203-002-build-local-v2.5.2-beta.10.md) 已交付 `v2.5.2-beta.10` Windows amd64 生产安装包，内容为独立路由模式平衡切换修复与 Antigravity CLI 用量并入常规记录（迁移 `058`）。完整质量门、NSIS、Windows 版本资源与 SHA256 复验通过（SHA256 `407b6041be0dc134d983a9a31a414e3b93ed3946d6f3cb58c7c32b6c43d3877c`）；安装包未签名、未安装、未公开，待用户本地覆盖更新。版本准备提交 `d39f9f59`。

已完成：[TASK-20261203-001](../tasks/completed/2026-12/TASK-20261203-001-independent-mode-balance-rotation.md) 修复模型独立路由模式下「平衡切换」失效：`resolvePlan` 把带服务商名的装饰 ID 当成逻辑型号去判同池资格，导致候选只剩首选账号，平衡退化成永远用第一个账号。真库副本复现为独立模式 `candidates=1`、聚合模式 `3`；修复后两种模式都是 `3`。实现提交 `5d91fb51`。

本地构建：[TASK-20261202-012](../tasks/completed/2026-12/TASK-20261202-012-build-local-v2.5.2-beta.9.md) 已交付 `v2.5.2-beta.9` Windows amd64 生产安装包，内容为 Antigravity CLI 用量并入常规记录（迁移 `058` 删除 `usage_client_totals`）。完整质量门、NSIS、Windows 版本资源与 SHA256 复验通过（SHA256 `eda8d0715865c9ccb8092d03b3b30e02f4d667079cce3dcb70cf6aa2c7a8e10e`）；安装包未签名、未安装、未公开，待用户本地覆盖更新。版本准备提交 `4b5b366a`。

已完成：[TASK-20261202-011](../tasks/completed/2026-12/TASK-20261202-011-merge-cli-usage-into-records.md) 用量页不再有「Antigravity CLI」独立累计：CLI 请求按普通请求记账并计入既有聚合，迁移 `058` 删除迁移 `056` 引入的 `usage_client_totals`；请求明细仍按 User-Agent 标注「Antigravity CLI」。实现提交 `36f02782`。

本地构建：[TASK-20261202-010](../tasks/completed/2026-12/TASK-20261202-010-build-local-v2.5.2-beta.8.md) 已交付 `v2.5.2-beta.8` Windows amd64 生产安装包，内容为 Codex 在模型独立路由模式下透明转发按路由改写顶层 `model`（无新增迁移，仍为 `057`）。完整质量门、NSIS、Windows 版本资源与 SHA256 复验通过（SHA256 `fb40c2375252f1c41a969664e53e7a97c9b360f1c463fab0809c0dbc4c0722d3`）；安装包未签名、未安装、未公开，待用户本地覆盖更新。版本准备提交 `a0f070d6`。

已完成：[TASK-20261202-009](../tasks/completed/2026-12/TASK-20261202-009-codex-passthrough-model-rewrite.md) Codex 在模型独立路由模式下报「此模型不可用」的根因修复——`/codex/v1` 透明转发此前把装饰 ID `模型(服务商)` 逐字节发给上游，上游以 400 拒绝；现在首次尝试时只把正文顶层 `model` 换成路由后的型号，其余字段与响应仍原样。同时删除用户 Codex 配置里被忽略的根级 `trust_level`（备份后仅删 1 行）。实现提交 `e22c3f54`，`task verify` EXIT=0。

本地构建：[TASK-20261202-008](../tasks/completed/2026-12/TASK-20261202-008-build-local-v2.5.2-beta.7.md) 已交付 `v2.5.2-beta.7` Windows amd64 生产安装包，内容为 WorkBuddy 模型在 DeepSeek Harness 中声明推理档位（无新增迁移，仍为 `057`）。完整质量门、NSIS、Windows 版本资源与 SHA256 复验通过（SHA256 `989fbb508d958906466c009ff6b9e0b0248fd4b87426bf7a044f731273f1adb9`）；安装包未签名、未安装、未公开，待用户本地覆盖更新。版本准备提交 `c7a5ad4a`。

已完成：[TASK-20261202-007](../tasks/completed/2026-12/TASK-20261202-007-workbuddy-harness-effort.md) WorkBuddy 模型在 Harness 中按账号目录的已确认档位出现 Effort 菜单（含 `xhigh`），实现 `0d6d6f83`。

本地构建：[TASK-20261202-006](../tasks/completed/2026-12/TASK-20261202-006-build-local-v2.5.2-beta.6.md) 已交付 `v2.5.2-beta.6` Windows amd64 生产安装包，内容为 Antigravity 原始模型 ID 与推理档位修复、Claude／GPT-OSS 模型族接入（无新增迁移，仍为 `057`）。完整质量门、NSIS、Windows 版本资源与 SHA256 复验通过（SHA256 `ca1c405d92f73997632b38f38ed1267d7b52c9d15176b9b3b785b9b59d756a20`）；安装包未签名、未安装、未公开，待用户本地覆盖更新。版本准备提交 `c9268cc4`。

已完成：[TASK-20261202-005](../tasks/completed/2026-12/TASK-20261202-005-antigravity-effort-and-claude-models.md) Antigravity 通道在两种路由模式下都使用原始模型 ID，型号表达的档位优先于正文默认档位；Claude／GPT-OSS 按模型族接入（实现 `887a2622`）。

本地构建：[TASK-20261202-004](../tasks/completed/2026-12/TASK-20261202-004-build-local-v2.5.2-beta.5.md) 已交付 `v2.5.2-beta.5` Windows amd64 生产安装包，包含路由模式（聚合／独立）与逐模型全局开关（迁移 `057`）。完整质量门、NSIS、Windows 版本资源与 SHA256 复验通过（SHA256 `4ac7ed2768283b3d9fa6ff05f99596ea1317b494c541c1ac90b7e705fcc533be`）；安装包未签名、未安装、未公开，待用户本地覆盖更新。版本准备提交 `acc00e06`。

已完成：[TASK-20261202-003](../tasks/completed/2026-12/TASK-20261202-003-routing-modes-and-model-exposure.md) 路由页新增全局「模型聚合／模型独立」两种模式（独立模式的客户端可见 ID 为 `模型(服务商名)`），并可为每个模型关闭客户端接入（不发布 + 网关返回 `model_disabled`）；迁移 057（纯追加，默认仍聚合、全部开启），见 ADR-031。`task verify` EXIT=0（Vitest 166 文件 / 1016 项、全部 Go 包、Windows production 构建）。实现提交 `9e9d2ec3`。

本地构建：[TASK-20261202-002](../tasks/completed/2026-12/TASK-20261202-002-build-local-v2.5.2-beta.4.md) 已交付 `v2.5.2-beta.4` Windows amd64 生产安装包，包含 Antigravity CLI 归属修复。质量门、NSIS、Windows 版本资源与 SHA256 复验通过（SHA256 `ab5efca778e21e90513216f707152b08ca42794e4e2f88aa01d922bfa50773c7`）；安装包未签名、未安装、未公开，待用户本地覆盖更新。

已修复：[TASK-20261202-001](../tasks/completed/2026-12/TASK-20261202-001-antigravity-cli-request-attribution.md) `agy` 读取桌面端 `~/.gemini/config/config.json` 自动接入网关后，请求明细与 CLI 用量不再记成桌面端：按 User-Agent 的 `antigravity/cli` 固定标记归属为「Antigravity CLI」，桌面端（`hub`）保持原归属。`task verify` EXIT=0（Vitest 166 文件 / 1012 项、全部 Go 包、Windows 开发版构建）。

本地构建：[TASK-20261201-002](../tasks/completed/2026-12/TASK-20261201-002-build-local-v2.5.2-beta.3.md) 已交付 `v2.5.2-beta.3` Windows amd64 生产安装包，包含 Antigravity CLI 多账号池和独立用量统计。完整质量门、NSIS、Windows 版本资源、SHA256 和模拟迁移 `055 → 056` 均通过。安装包未签名、未安装、未公开；待用户本地覆盖更新。版本准备提交 `22d795ab`。

已完成：[TASK-20261201-001](../tasks/completed/2026-12/TASK-20261201-001-antigravity-cli-pool-usage.md) Windows Antigravity CLI 可从网关页使用 Google 订阅多账号池；迁移 `056` 按独立客户端身份长期保存请求数与 Token。完整质量门及 `agy 1.5.21` 假上游会话通过，未使用真实订阅账号。实现提交 `7d14d2b3`。

本地构建：[TASK-20261126-008](../tasks/completed/2026-11/TASK-20261126-008-build-local-v2.5.2-beta.2.md) 已交付 `v2.5.2-beta.2` Windows amd64 生产安装包，新增 Google 额度刷新修复。完整质量门、NSIS、版本资源及 SHA256 校验通过。从 Beta.1 更新无新增数据库迁移；安装包未签名、未安装、未公开，`v2.5.2` 正式版草稿待本地更新验收。版本准备提交 `0d8832ce`。

已修复：[TASK-20261126-007](../tasks/completed/2026-11/TASK-20261126-007-google-quota-expired-reset-retention.md) Google 额度成功刷新后不再继承已过期的重置时间或旧比例，避免第三方模型的 5h 窗口长期显示「待刷新」。专项测试及完整质量门（含 Windows 开发版构建）通过。实现提交 `130f479e`，已纳入本地 Beta.2。

本地构建：[TASK-20261126-006](../tasks/completed/2026-11/TASK-20261126-006-build-local-v2.5.2-beta.1.md) 已交付 `v2.5.2-beta.1` Windows amd64 生产安装包（Google 档位分组、账号启停和优先档位；迁移 `055`）。完整质量门、NSIS、版本资源和 SHA256 校验通过。安装包未签名、未代用户安装、未公开；`v2.5.2` 发布说明已准备，待本地更新验收。版本准备提交 `d5484307`。

已完成：[TASK-20261126-005](../tasks/completed/2026-11/TASK-20261126-005-google-subscription-tier-preference.md) Google 账号页按订阅档位分组，保留同档额度子分组，修复启停并新增网关优先档位设置；首选不可用时回退其他档位。`task --force verify DEV=true` 在 4 个前端测试 worker 下通过（164 文件、1009 项，含 Windows 开发版编译）；未使用真实账号做桌面验收。实现提交 `8342c792`。

正式发布：[v2.5.1](https://github.com/mibgb65-cloud/OmniProxy/releases/tag/v2.5.1) 已于 2026-11-26 14:00（Asia/Singapore）公开为 GitHub Latest，包含 Windows 安装器 AppData 查询权限与诊断修复，无新增数据库迁移。托管质量门、项目自签与公开下载复验均通过，未执行 Win10 实机首装。详见 [TASK-20261126-004](../tasks/completed/2026-11/TASK-20261126-004-release-v2.5.1.md)。

本地构建：[TASK-20261126-003](../tasks/completed/2026-11/TASK-20261126-003-build-local-v2.5.1-beta.1.md) 已产出 `v2.5.1-beta.1` Windows amd64 生产安装包，包含数据目录查询权限和诊断改进（`7e81b8f6`）。完整质量门、NSIS 打包、版本资源和 SHA256 校验通过。该 Beta 仅本地构建，未签名、未替用户安装、未公开发布。

已修复：[TASK-20261126-002](../tasks/completed/2026-11/TASK-20261126-002-installer-data-directory-compatibility.md) 补齐安装器查询实际使用者 AppData 所需的 Windows 令牌权限，并新增不含用户路径的 `OMNI-DATA-*` 诊断码。Win11 专项回归和隔离的原生 NSIS 夹具通过；未在 Win10 实机复测。实现提交 `7e81b8f6`，已随 v2.5.1 发布。

正式发布：[v2.5.0](https://github.com/mibgb65-cloud/OmniProxy/releases/tag/v2.5.0) 已于 2026-11-26 11:33（Asia/Singapore）公开为 GitHub Latest，汇总 `v2.4.0` 以来的七轮本地 Beta，并修复透明 WebSocket 逐轮记账竞态。托管质量门、项目自签、篡改拒绝及公开下载的版本和 SHA256 检查通过，未执行实机覆盖安装。详见 [TASK-20261126-001](../tasks/completed/2026-11/TASK-20261126-001-release-v2.5.0.md)。

本地构建：[TASK-20261124-002](../tasks/completed/2026-11/TASK-20261124-002-build-local-v2.4.1-beta.7.md) 已产出 `v2.4.1-beta.7` Windows amd64 生产安装包，内容为提供商代理覆盖额度、目录与授权续期等全部出站调用（TASK-20261124-001，`71fc1664`）：安装器 21,614,227 bytes，SHA256 `3d55833d3877f26cab33475a625d3f07039a270acd15560202816e0b73a6bd0f`，Windows 数字版本 `2.4.1.0`、NSIS 基础版本 `2.4.1`；未签名、未自动安装、未启动、未打标签、未推送。本版本无数据库迁移。

已修复：[TASK-20261124-001](../tasks/completed/2026-11/TASK-20261124-001-provider-proxy-covers-resource-calls.md) 按提供商配置的代理此前只覆盖网关推理、透明转发与探针；额度、余额、模型目录、登录轮询与令牌续期只靠目标主机名回退，而 Google 订阅与 Codex 订阅的官方主机（`daily-cloudcode-pa.googleapis.com`、`chatgpt.com`、`auth.openai.com` 等）不在 `providers.base_url` 匹配表内，于是显式「走代理」被绕过、静默直连（用户截图里额度有旧快照、可选模型报「暂时不可读」）。现在账号服务提供 `OutboundContext`，上述资源类调用在凭据版本复核后写入 `ProviderID`，与推理共用同一代理策略；登录完成前的授权码交换、WorkBuddy 登录轮询、透明转发借令牌时的续期与激活请求也一并覆盖。回归测试断言假客户端在 `ctx` 中读到提供商作用域。实现提交 `71fc1664`。详见任务记录与 `docs/product/NETWORK_PROXY.md`。

本地构建：[TASK-20261121-001](../tasks/completed/2026-11/TASK-20261121-001-build-local-v2.4.1-beta.6.md) 已产出 `v2.4.1-beta.6` Windows amd64 生产安装包，内容为 Antigravity 流式请求在等待上游响应头期间提前下发响应头并保活（TASK-20261120-010，`ac4b6c06`）：安装器 21,604,916 bytes，SHA256 `0555bcf42ad2581c6510005c49744c5d485bee0857a1e29290ab7c431e43cc26`，Windows 数字版本 `2.4.1.0`、NSIS 基础版本 `2.4.1`；未签名、未自动安装、未启动、未打标签、未推送。本版本无数据库迁移。

已修复：[TASK-20261120-010](../tasks/completed/2026-11/TASK-20261120-010-antigravity-early-stream-headers.md) Antigravity 桌面端又出现「已取消／未报告」的一串记录：这次不是 TASK-20261114-002 那类「上游已回头、body 静默」，而是网关连上游响应头都没拿到——`request_attempts.status_code` 是 499（不是 200），取消全部卡在 60 秒，生成端日志同一时刻是 `net/http: timeout awaiting response headers`，4 秒后重发的同一请求（正文 SHA256 相同）51 秒成功。`copyStream` 的 3 秒宽限只在 provider 拿到上游响应头后才会启动，而订阅思考型模型可能先想几分钟才回第一个分片（`client.go` 的 `ResponseHeaderTimeout` 因此是 5 分钟）；桌面端只给响应头 60 秒，于是它先撤。现在 Antigravity 的流式请求在受理 3 秒后仍未拿到上游响应头时，先下发 `200` 与 SSE 响应头并每 10 秒 `: keep-alive`，上游响应头到达后由 `copyStream` 接管（不重复写状态码）；其它客户端不收提前响应头，错误仍以真实 HTTP 状态码返回。代价是 Antigravity 响应头提交后的失败只能中断连接，账号轮换仍在网关内部按真实结果完成。


本地构建：[TASK-20261120-009](../tasks/completed/2026-11/TASK-20261120-009-build-local-v2.4.1-beta.5.md) 已产出 `v2.4.1-beta.5` Windows amd64 生产安装包，内容为显式代理协议的握手确认与自愈（TASK-20261120-008，`ab16e41c`）：安装器 21,598,293 bytes，SHA256 `a9abe118ca031d3b9cd733b54374fc70cc301e0a8936c6176cd41d6500cb1593`，Windows 数字版本 `2.4.1.0`、NSIS 基础版本 `2.4.1`；未签名、未自动安装、未启动、未打标签、未推送。本版本无数据库迁移。

已修复：[TASK-20261120-008](../tasks/completed/2026-11/TASK-20261120-008-proxy-scheme-confirmation.md) 远端代理填成 HTTP 后所有请求挂起：用户给的 `http://user:pass@9.142.31.120:5278` 实际只监听 SOCKS5（`curl -x socks5h://` 200、`-x http://` 25 秒 0 字节），而 `netproxy` 对显式协议不做任何验证，`http.Transport` 的 `CONNECT` 一直等到调用方超时，错误码为空、运行期纠偏（只认协议类错误）也不触发。现在显式 `http`／`socks5` 在首次使用时做一次有界握手确认，成立才用；不成立而另一种协议成立时自动切换并回写 `detected_scheme`；单次握手预算由 2 秒提到 4 秒（远端带认证的 SOCKS5 握手实测 1.9–2.6 秒）。改协议时清除旧识别结果。实测同一代理 `auto`／`http`／`socks5` 三种配置均 200（出口 `9.142.31.120`）。`task verify` EXIT=0（前端 164 文件／1006 项测试、全部 Go 包、Windows production 构建）。

本地构建：[TASK-20261120-007](../tasks/completed/2026-11/TASK-20261120-007-build-local-v2.4.1-beta.4.md) 已产出 `v2.4.1-beta.4` Windows amd64 生产安装包，内容为用量统计按模型家族合并推理档位变体（TASK-20261120-006，`c1a79484`）：安装器 21,592,674 bytes，SHA256 `b4738184894be37825aff16fe0d261b64c408e85aab66519681c1fc6239e558e`，Windows 数字版本 `2.4.1.0`、NSIS 基础版本 `2.4.1`；未签名、未自动安装、未启动、未打标签、未推送。本版本无数据库迁移。

已修复：[TASK-20261120-006](../tasks/completed/2026-11/TASK-20261120-006-merge-effort-variants-in-usage.md) 用量页把同一个 Gemini 模型的推理档位变体当成不同模型（`gemini-4-neon-high` 672 请求、`-xhigh` 612 请求各一行）：统计以「实际模型 ID」分组，而上游用独立 ID 表达思考程度。现在模型维度按模型家族归并——「按提供商与模型」、模型占比、模型每日用量与仪表盘模型 Token 占比都算同一个模型，请求数与 Token 相加，合并行悬浮可看被合并的原始型号；只合并有证据的家族（同基础名 ≥2 个档位后缀，或基础名本身是已知模型），`-thinking`／`-tiered`／`-lite` 等不合并。归并在读取时完成，无迁移、不改写入路径，请求明细／记录页／导出仍保留每次实际使用的型号。本机库只读核对：`builtin_google` 由 11 行降到 8 行，neon 两档合并为 1,284 请求。见 [ADR-030](../decisions/ADR-030-merge-reasoning-level-variants-in-usage.md)。`task verify` EXIT=0（前端 164 文件／1006 项测试、全部 Go 包、Windows production 构建）。实现提交 `c1a79484`。

本地构建：[TASK-20261120-005](../tasks/completed/2026-11/TASK-20261120-005-build-local-v2.4.1-beta.3.md) 已产出 `v2.4.1-beta.3` Windows amd64 生产安装包，内容为同一订阅身份重新登录复用原账号（TASK-20261120-004，`eca6346c`）：安装器 21,562,763 bytes，SHA256 `72fa62e0bce5845ec74db60becb906be92c1986d6a7ae5d4e4f5f099c584e08f`，Windows 数字版本 `2.4.1.0`、NSIS 基础版本 `2.4.1`；未签名、未自动安装、未启动、未打标签、未推送。本版本无数据库迁移。

已修复：[TASK-20261120-004](../tasks/completed/2026-11/TASK-20261120-004-subscription-identity-reuse.md) 同一 Google 账号在账号页同时出现两条记录（一条「已退出登录」、一条有额度）：账号页「添加账号」不携带本地账号 ID，保存授权时只看有没有 ID，于是同一账号再次授权必然 `INSERT` 出第二条记录；两条记录 `auth_email`／`auth_account_id` 相同却各自持有目录与额度快照，网关还会把同一个上游账号当成两个轮换候选。现在保存授权前按订阅身份（提供商 + 规范化邮箱 + 官方 `account_id`）查已有记录并更新它（保留 ID、名称、创建时间与启停状态），Google 与 ChatGPT／Codex 两条订阅登录路径一致；旧记录缺少 `account_id` 时由重新登录补全，双方 `account_id` 不同（同工作区不同成员）仍各自新增。不改动历史数据：已有重复卡片由用户手动删除，用量累计按身份保存在 `usage_accounts.subject`，删除卡片不减少累计。见 [ADR-029](../decisions/ADR-029-subscription-identity-uniqueness.md)。`task verify` EXIT=0（前端 164 文件／1005 项测试、全部 Go 包、Windows production 构建）。实现提交 `eca6346c`。

本地构建：[TASK-20261120-003](../tasks/completed/2026-11/TASK-20261120-003-build-local-v2.4.1-beta.2.md) 已产出 `v2.4.1-beta.2` Windows amd64 生产安装包，内容为「记录」页面与完整正文的 gzip 存储（TASK-20261120-001／002，`99da7c5`）：安装器 21,555,718 bytes，SHA256 `e4d690d0a933bbe9fd08a22103cff3d37d1ab1e1b4551bf38d73fb885508eb77`，Windows 数字版本 `2.4.1.0`、NSIS 基础版本 `2.4.1`；未签名、未自动安装、未启动、未打标签、未推送。首次启动执行迁移 054（重建正文表并迁移旧明文行，正文记录默认关闭）。

已实现：[TASK-20261120-001](../tasks/completed/2026-11/TASK-20261120-001-recorded-requests-page.md) 侧边栏新增「记录」页面：集中列出已保存正文的请求，显示时间、结果、模型、客户端、账号、原始／压缩后大小、历史截断标记与对话预览，支持搜索、分页与跳转请求详情；记录关闭／等待／历史状态有明确说明。`task verify` EXIT=0（前端 164 文件／1005 项测试）。

已实现：[TASK-20261120-002](../tasks/completed/2026-11/TASK-20261120-002-full-request-content-storage.md) 取消 256 KiB 正文截断：迁移 054 将正文改为 gzip 压缩的完整 BLOB 并保存预览，压缩后总占用超过 512 MiB 时删除最旧正文；旧明文行原地迁移并保留历史截断标记，设置页显示占用与预算。两项共用实现提交 `99da7c5`。

本地构建：[TASK-20261119-007](../tasks/completed/2026-11/TASK-20261119-007-build-local-v2.4.1-beta.1.md) 已产出 `v2.4.1-beta.1` Windows amd64 生产安装包，内容为请求正文可选记录与请求记录 XLSX 导出（TASK-20261119-006，`3b412e7`）：安装器 21,533,202 bytes，SHA256 `ea8fa2ce31511864075b49ef611e519fd316b46b8c088d5953ee1d6617388c82`，Windows 数字版本 `2.4.1.0`、NSIS 基础版本 `2.4.1`；未签名、未自动安装、未启动、未打标签、未推送。首次启动执行迁移 053（纯追加，正文记录默认关闭）。

已实现：[TASK-20261119-006](../tasks/completed/2026-11/TASK-20261119-006-request-content-capture-and-xlsx-export.md) 请求正文可选记录（默认关闭，ADR-028）与请求记录 XLSX 导出：设置开关、详情回看、保留淘汰与清除、导出上限与表格兼容性验证；实现提交 `3b412e7`。`task verify` EXIT=0（前端 163 文件／1002 项测试、全部 Go 包、Windows production 构建）。桌面端实机目视检查未执行。

已发布：[TASK-20261119-005](../tasks/completed/2026-11/TASK-20261119-005-release-v2.4.0.md) [v2.4.0](https://github.com/mibgb65-cloud/OmniProxy/releases/tag/v2.4.0) 于 2026-11-19 15:31:14（Asia/Singapore）公开为最新正式版。新增 HowToFix、WorkBuddy AI、WorkBuddy 国内版三家内置服务商与迁移 049–052（纯追加），并含 Google 订阅额度选号、Codex／River 兼容修复及用量分析改进。经用户授权，仅将未发行的 `v2.4.0` 标签迁至补齐 WorkBuddy AI 源码的 `cf6cc102`；GitHub 托管打包、签名、发布及公开资产下载复验通过。未运行安装器或进行实机升级。

本地构建：[TASK-20261119-004](../tasks/completed/2026-11/TASK-20261119-004-build-local-v2.3.1-beta.29.md) 已产出 `v2.3.1-beta.29` Windows amd64 生产安装包，内容为 Google 订阅账号按额度窗口参与选号（TASK-20261119-003，`dca88996`）：安装器 21,435,843 bytes，SHA256 `2d6ae07d33fb1e9bd6b7f6b23a1551f7bd25b40ea49755753ae625e311b79fd5`，Windows 数字版本 `2.3.1.0`、NSIS 基础版本 `2.3.1`；未签名、未自动安装、未启动、未打标签、未推送。本版本无数据库迁移。

已修复：[TASK-20261119-003](../tasks/completed/2026-11/TASK-20261119-003-google-quota-aware-routing.md) Google 订阅账号的 5h／周额度耗尽后仍被反复选中：上游 429 没有 `quota will reset after` 正文时只归成 `rate_limited`，而 `rejectedAccount` 对 `kind == "google"` 的 429 明确不分类（原意是普通 API Key 共享项目额度），于是既不换号也不写冷却，`balanced` 轮换下每 9 个请求就撞一次。现在订阅账号的 429 是账号级拒绝：同一请求内换下一个同池账号，并把该（账号，模型）冷却到快照里的真实重置时间（未知时 60 秒）；选号前还按额度快照预筛——该模型所属分组（Gemini／第三方／Gemini 4 Argon）任一窗口 0% 且未到重置就直接不发送，429 后异步刷新一次快照让同组其它模型也被跳过。API Key 账号与 Codex 路径不变，无法归类或快照不可信时 fail-open。`task verify` EXIT=0（新增 13 项测试）。实现提交 `dca88996`。

本地构建：[TASK-20261119-002](../tasks/completed/2026-11/TASK-20261119-002-build-local-v2.3.1-beta.28.md) 已产出 `v2.3.1-beta.28` Windows amd64 生产安装包，内容为 Google 账号页按额度分组分区（TASK-20261119-001，`da458b60`）：安装器 21,415,807 bytes，SHA256 `acc3f0986328496be0d8688c238fd6cfdbaf4d3602543270e2ab5a222f1fc97c`，Windows 数字版本 `2.3.1.0`、NSIS 基础版本 `2.3.1`；未签名、未自动安装、未启动、未打标签、未推送。本版本无数据库迁移。

已实现：[TASK-20261119-001](../tasks/completed/2026-11/TASK-20261119-001-google-quota-group-sections.md) Google 账号页按官方额度分组集合分区：含 `Gemini 4 Argon` 等额外分组的账号自成一区并排在前面，分组相同的账号相邻，API Key 账号与额度未知的账号排在最后；分区标题显示分组名与账号数，只有一个分区时不显示标题，卡片视图与列表视图都生效。分区复用卡片已有的额度查询与本地快照，不额外请求上游，也不读套餐档位（因此与「自费 Pro／学生 Pro」无关）。`task verify` EXIT=0（前端 163 文件／1000 项测试）。实现提交 `da458b60`。

本地构建：[TASK-20261118-011](../tasks/completed/2026-11/TASK-20261118-011-build-local-v2.3.1-beta.27.md) 已产出 `v2.3.1-beta.27` Windows amd64 生产安装包，内容为仪表盘「模型 Token 占比」与用量页「年度活跃度」热图（TASK-20261118-010，`0c6bbe8c`）：安装器 21,410,046 bytes，SHA256 `864c35516877d32a80163b308aef125d41dd185e7fc1f393d811796e42f95327`，Windows 数字版本 `2.3.1.0`、NSIS 基础版本 `2.3.1`；未签名、未自动安装、未启动、未打标签、未推送。本版本无数据库迁移。

已实现：[TASK-20261118-010](../tasks/completed/2026-11/TASK-20261118-010-dashboard-model-share-and-usage-calendar.md) 仪表盘新增「模型 Token 占比」卡片（跟随今日／7 天／30 天所选时段，前六名之外按同一批数据合并成精确的「其他」），用量页新增「年度活跃度」热图（近 365 个本地日期，可切换 Token／请求数）；两者只读 `usage_buckets` 日汇总，无迁移、无新依赖。`task verify` EXIT=0（前端 162 文件／990 项测试）。实现提交 `0c6bbe8c`。桌面窗口内的实机目视检查未执行。

本地构建：[TASK-20261118-009](../tasks/completed/2026-11/TASK-20261118-009-build-local-v2.3.1-beta.26.md) 已产出 `v2.3.1-beta.26` Windows amd64 生产安装包，内容为 Google 订阅缓存命中（TASK-20261118-005）、账号级拒绝保留真实错误码并换号（TASK-20261118-007）、家族名 + 档位在选服务商前解析到官方变体（TASK-20261118-008）：安装器 21,398,583 bytes，SHA256 `db8818b6d80bf242ad88a56acb436f0335726ecd68ad0f8839f176d6f005c5eb`，Windows 数字版本 `2.3.1.0`、NSIS 基础版本 `2.3.1`；未签名、未自动安装、未启动、未打标签、未推送。本版本无数据库迁移。

已修复：[TASK-20261118-008](../tasks/completed/2026-11/TASK-20261118-008-family-effort-routing-before-provider.md) WorkBuddy 中转站截获 Gemini 家族的“家族名 + 档位”请求：桌面端发 `gemini-4-carbon` 加 `reasoning_effort=high`，而裸型号只有中转站发布、官方订阅只发布 `…-high/-low/-medium`，路由按精确 ID 先命中了中转站，档位变体永远进不了候选。现在家族名 + 明确档位在**选服务商之前**就解析到真实变体（同族需 ≥2 个档位确认、只做精确档位匹配、无档位不猜），这类请求改由 Google 订阅承接；中转站只在客户端未指定档位时才会被选中。影响面限定在 `gemini-3.8-flash`／`gemini-4-argon`／`gemini-4-carbon` 三组。跨服务商自动切换未做（候选池按 ADR-015 冻结在服务商内）。`task verify` EXIT=0。

已修复：[TASK-20261118-007](../tasks/completed/2026-11/TASK-20261118-007-account-rejection-failover.md) `gemini-4-carbon` 请求打到没有该模型权益的 WorkBuddy 账号，同池另一个账号从未被尝试：适配器的业务码拒绝（11158 等）只是 `workbuddyai.Failure`，网关失败分类只认 `*proxy.Error`，于是记录被兜底成 `503 credential_unavailable`，也不参与换号、不写冷却，三条请求各只尝试一次。现在业务码在网关边界翻译成稳定错误（同一码、状态按码归类），`model_not_entitled` 与 401 类按账号级拒绝换号（分别冷却 30／5 分钟），没有候选时返回真实 403 而不是伪装成 429 账号池冷却；渠道／签名／UA 拒绝与本地凭据故障仍不换号。路由口径（裸家族名是否优先走 Google 订阅的 `-high` 变体）未改，待单独决定。`task verify` EXIT=0（前端 159 文件／977 项测试）。

本地构建：[TASK-20261118-006](../tasks/completed/2026-11/TASK-20261118-006-build-local-v2.3.1-beta.25.md) 已产出 `v2.3.1-beta.25` Windows amd64 生产安装包，内容为 Google 订阅（Antigravity）缓存命中 Token 修复（TASK-20261118-005，`9bdd5d42`）：安装器 21,390,388 bytes，SHA256 `ff6ff50210cc25ca085b0bd68477f199817cf88178b566d0d7dd2ab312ee9f76`，Windows 数字版本 `2.3.1.0`、NSIS 基础版本 `2.3.1`；未签名、未自动安装、未启动、未打标签、未推送。本版本无数据库迁移。

已修复：[TASK-20261118-005](../tasks/completed/2026-11/TASK-20261118-005-antigravity-cached-tokens.md) Google 订阅（Antigravity）的请求记录一直不显示缓存命中：Chat 转换只拼了 `prompt_tokens`／`completion_tokens`／`total_tokens`，把上游 `usageMetadata.cachedContentTokenCount` 丢在转换层，本机近 7 天 4,473 条 Google 订阅请求的 `cached_input_tokens` 全为 `NULL`（同期 River／OpenAI 正常）。现在该字段映射为 `usage.prompt_tokens_details.cached_tokens`（Gemini 的 `promptTokenCount` 已包含该子集），请求页会显示真实命中率与成本折扣；字段缺失或大于提示词总数时保持未知，历史记录仍显示 `—`。质量门结果见任务记录。

本地构建：[TASK-20261118-004](../tasks/completed/2026-11/TASK-20261118-004-build-local-v2.3.1-beta.24.md) 已产出 `v2.3.1-beta.24` Windows amd64 生产安装包，内容为 Antigravity「Ultra 5x／Ultra 20x」套餐徽章区分（TASK-20261118-003，`c8edf0ea`）：安装器 21,385,746 bytes，SHA256 `942e5bad8aa3208bf03fbcc8713ad007c7b13497e73f6ca90ae0a9b2836b8f97`，Windows 数字版本 `2.3.1.0`、NSIS 基础版本 `2.3.1`；未签名、未自动安装、未启动、未打标签、未推送。本版本无数据库迁移。

已调整：[TASK-20261118-003](../tasks/completed/2026-11/TASK-20261118-003-plan-badge-ultra-5x-20x.md) Antigravity 账号卡把两个 Ultra 档位分开显示：`g1-ultra-tier` → 「Ultra 20x」（rose 实底）、`g1-ultra-lite-tier` → 「Ultra 5x」（rose 描边）。两档官方 `paidTier.name` 都写「Google AI Ultra」，只能按 `paidTier.id` 区分。`task verify` EXIT=0（前端 159 文件／977 项测试）。

本地构建：[TASK-20261118-002](../tasks/completed/2026-11/TASK-20261118-002-build-local-v2.3.1-beta.23.md) 已产出 `v2.3.1-beta.23` Windows amd64 生产安装包，内容为套餐徽章「无套餐」与 Antigravity 档位名／配色映射（TASK-20261118-001，`2b995410`）：安装器 21,383,326 bytes，SHA256 `9f75ca1a81e9f72ce96593967867b7c09d3917a3c53c7c5c86555589eef6ce99`，Windows 数字版本 `2.3.1.0`、NSIS 基础版本 `2.3.1`；未签名、未自动安装、未启动、未打标签、未推送。本版本无数据库迁移。

已调整：[TASK-20261118-001](../tasks/completed/2026-11/TASK-20261118-001-plan-badge-google-tier-mapping.md) 账号卡套餐徽章：没有返回套餐字段时由「套餐未知」改为「无套餐」；Antigravity 的 `g1-ultra-tier`／`g1-pro-tier`／`g1-free-tier`／`free-tier` 显示为 Ultra／Pro／Free 并分别配色，其它标识仍原样显示。WorkBuddy 账号卡因此显示「无套餐」，额度卡标题旁仍显示计费接口的套餐名（`体验版`／`Free`）——两者是不同来源，本次未合并。

已修复：[TASK-20261117-004](../tasks/completed/2026-11/TASK-20261117-004-workbuddy-reasoning-effort-fallback.md) WorkBuddy AI 目录里 4 个模型没有推理档位：真实 `/v3/config`（25 个模型）里 `max-model`、`gemini-4-carbon`、`gemini-4-argon`、`kimi-k3` 只给 `reasoning.effort`（`onlyReasoning: true`），不给 `supportedEfforts`，而 `normalizeModel` 只读后者，于是这些模型被存成「无档位」，连 `high`／`medium` 的默认值也丢了。它们在上游接受 `low/high/max` 加自身档位（社区插件 `effortsOf()` 的实测口径）；目录现在按这个规则补齐并保留自身档位为默认，`supportsReasoning: false` 或没有 `reasoning` 的模型（`default-model`、`hy-image-3.5`、`kling-video-v3`）仍不发布档位。升级后需在「路由 → 模型目录」同步一次才有新档位。

已修复：[TASK-20261117-009](../tasks/completed/2026-11/TASK-20261117-009-agent-catalog-refresh-visibility.md) 受管客户端目录停止自动更新时界面不说原因：客户端或其它工具改写配置后，后台刷新按安全策略停止覆盖，但只在日志记 `refresh_failed`，卡片上「一键配置」还是禁用状态，用户不知道模型为什么不更新（DSH 里看不到 WorkBuddy 国内版新模型就是这个原因）。现在每个客户端的刷新失败码进入 `Item.ErrorCode` 显示在卡片上，列表页汇总「N 个客户端的配置文件已被其他工具修改，模型目录暂停自动更新」，`config_changed` 时主按钮改为「重新读取并应用」，一次点击读回当前文件、预览并带 `acceptCurrentConfig` 应用，成功后清除记录并恢复自动刷新。`task verify` exit 0（前端 158 文件／969 项测试）。目标版本 `v2.3.1-beta.22`。

本地构建：[TASK-20261117-010](../tasks/completed/2026-11/TASK-20261117-010-build-local-v2.3.1-beta.22.md) 已产出 `v2.3.1-beta.22` Windows amd64 生产安装包，内容为受管客户端目录停更可见与「重新读取并应用」恢复路径（`e2e53b7d`）：安装器 21,380,531 bytes，SHA256 `4481fffdb95277a7b3c3f64930882ccfa950f39ef9323fe35b124db720b05cf4`，Windows 数字版本 `2.3.1.0`、NSIS 基础版本 `2.3.1`；未签名、未自动安装、未启动、未打标签、未推送。本版本无数据库迁移。

本地构建：[TASK-20261117-008](../tasks/completed/2026-11/TASK-20261117-008-build-local-v2.3.1-beta.21.md) 已产出 `v2.3.1-beta.21` Windows amd64 生产安装包，内容为 WorkBuddy 国内版接入（`eb7e82f8`）：安装器 21,372,038 bytes，SHA256 `e790b40042c39c4ff1c45a8383768a53a9dcfd5c80fa50202b6ff43f00c5a4e4`，Windows 数字版本 `2.3.1.0`、NSIS 基础版本 `2.3.1`；未签名、未自动安装、未启动、未打标签、未推送。首次启动执行迁移 052（只追加 `builtin_workbuddy` 提供商行）。

已实现（待真机验证）：[TASK-20261117-007](../tasks/completed/2026-11/TASK-20261117-007-workbuddy-cn-provider.md) WorkBuddy **国内版**（`copilot.tencent.com`）作为独立内置服务商接入（kind `workbuddy`、id `builtin_workbuddy`、迁移 052）：适配器改为按 `Build` 参数化（站点／`platform=workbuddy`／UA `WorkBuddy/5.9.3 WorkBuddy/5.9.3 CLI/2.165.0`／Messages 能力／`glm-*` 图片行为），国内版 Claude 模型用 Messages 协议时原样转发到原生 `POST /v1/messages`（不 gzip、不改写系统提示词），目录为 `claude-*` 追加 `max` 档位；Credits 三窗口复用、卡片标题区分构建；后台目录同步一次覆盖两个 kind。国际版行为不变。契约测试覆盖指纹、目录、Messages 转发、网关分派、迁移幂等；`task verify` exit 0（前端 158 文件／967 项测试）。真实账号登录＋目录＋一次对话待用户执行；签到与云托管企业域名（P2）未接入。ADR-027。

待实施（规划已确认）：[TASK-20261117-006](../tasks/completed/2026-11/TASK-20261117-006-workbuddy-cn-provider-plan.md) WorkBuddy 国内版接入方案与阶段划分（P0/P1 已由 TASK-20261117-007 实现；P2 签到与云托管企业域名待评估）。

本地构建：[TASK-20261117-005](../tasks/completed/2026-11/TASK-20261117-005-build-local-v2.3.1-beta.20.md) 已产出 `v2.3.1-beta.20` Windows amd64 生产安装包，内容为上述推理档位补全（`d0cde578`）：安装器 21,346,879 bytes，SHA256 `48cd41fa2364b469360cc784cb58471ab9c1e6d15e4d75d49c87b151558c0a23`，Windows 数字版本 `2.3.1.0`、NSIS 基础版本 `2.3.1`；未签名、未自动安装、未启动、未打标签、未推送。本版本无新增数据库迁移。

已修复：[TASK-20261117-002](../tasks/completed/2026-11/TASK-20261117-002-workbuddy-chat-system-prompt-fix.md) WorkBuddy AI 对话被上游 `11128` 拒绝：真实账号验证（Free 计划）发现 messages 只有 user 时返回 `400 code 11128 "first message is not system prompt"`，首条补 system 后 `200` + SSE（`usage` 26/3/29）。社区插件同样在出站前补齐系统提示词，并在 11128 时把系统提示词下移为用户消息重试一次（渠道校验只读 system／assistant 消息）。适配器现已归一 `developer→system`、`max_completion_tokens→max_tokens`、首条非 system 补默认提示词，并在 11128 后按上述形态重试一次。真实链路（`Client.Forward`，入参无 system）实测 `200` + SSE，回答 `OK`；Free 计划 3 次调用后 credits 仍 0 使用（按每日免费额度计费，付费扣减未验证）。目标版本 `v2.3.1-beta.19`。

本地构建：[TASK-20261117-003](../tasks/completed/2026-11/TASK-20261117-003-build-local-v2.3.1-beta.19.md) 已产出 `v2.3.1-beta.19` Windows amd64 生产安装包，内容为上述对话形态修复：安装器 21,342,637 bytes，SHA256 `1b131a8081f849cb3ab9bcdc82225f6cdd29d0df645ff2cd0d839cfffa711495`，Windows 数字版本 `2.3.1.0`、NSIS 基础版本 `2.3.1`；未签名、未自动安装、未启动、未打标签、未推送。本版本无新增数据库迁移。

已修复：[TASK-20261116-022](../tasks/completed/2026-11/TASK-20261116-022-workbuddy-manual-model-sync-fix.md) 手动同步模型失败：路由 → 模型目录选中 WorkBuddy AI 账号点「同步官方模型」永远报「同步失败」，但自动同步其实已写入 25 条模型（令牌 `GET /v3/config` 也是 200）。根因是 `AppService.modelCatalog()` 只调用了 `SetGoogleSubscription`，`modelcatalog.Sync` 的 WorkBuddy 分支因 `workbuddyAuth == nil` 直接返回 `unavailable`；自动同步用的是另一套已接线服务，于是「模型在库里、按钮一直失败」。现在统一走 `wireModelCatalog` 接线，失败时底层稳定码写日志（界面仍是一句通用提示）。目标版本 `v2.3.1-beta.18`。

本地构建：[TASK-20261116-023](../tasks/completed/2026-11/TASK-20261116-023-build-local-v2.3.1-beta.18.md) 已产出 `v2.3.1-beta.18` Windows amd64 生产安装包，内容为上述手动同步修复：安装器 21,328,474 bytes，SHA256 `d0e18021c40be3dcf8810f412c8845cb1311efaa6e942064332a0b4f2660880a`，Windows 数字版本 `2.3.1.0`、NSIS 基础版本 `2.3.1`；未签名、未自动安装、未启动、未打标签、未推送。本版本无新增数据库迁移。

已修复：[TASK-20261116-020](../tasks/completed/2026-11/TASK-20261116-020-workbuddy-credits-request-fix.md) WorkBuddy AI Credits 读不出来（账号卡显示 `—` 并报通用失败）：计费接口是 `POST /billing/meter/get-user-resource-summary` + 空 JSON 正文 + 短 UA，我们发了 `GET`，被网关 404；而 `proxy.Error` 的文本是 `gateway: <code>`，前端只认 `workbuddy_ai:`／`subscription:` 前缀，于是塌成「操作未完成」。真实账号核对（Free 计划）：`GET` → 404、`POST {}` → 200（`plan_base 100`、`TotalCredits "100"`、`SubscriptionPackageName "Free"`）；目录侧 `/v3/config` 已同步 25 条真实模型。现已按官方客户端形态请求、套餐名取自计费接口并显示在额度卡、三层错误码都能识别。目标版本 `v2.3.1-beta.17`。

本地构建：[TASK-20261116-021](../tasks/completed/2026-11/TASK-20261116-021-build-local-v2.3.1-beta.17.md) 已产出 `v2.3.1-beta.17` Windows amd64 生产安装包，内容为 WorkBuddy AI Credits 修复（TASK-20261116-020，`bf809c3e`）：计费接口改为官方客户端形态（`POST {}` + 计费头集）、套餐名取自 `SubscriptionPackageName`、前端识别 `gateway:` 前缀错误码、额度卡显示套餐名。安装器 21,323,209 bytes，SHA256 `b2e63233fb5e0ce8581963e500b68c8838ac87d734ac981d155e7d2a200068f0`，Windows 数字版本 `2.3.1.0`、NSIS 基础版本 `2.3.1`；未签名、未自动安装、未启动、未打标签、未推送。本版本无新增数据库迁移。

本地构建：[TASK-20261116-019](../tasks/completed/2026-11/TASK-20261116-019-build-local-v2.3.1-beta.16.md) 已产出 `v2.3.1-beta.16` Windows amd64 生产安装包，内容为 WorkBuddy AI 登录保存修复（TASK-20261116-018，`98484997`）：新建账号的 INSERT 列数与值数不匹配导致浏览器登录成功后建不出账号，现已修正；同时补 `save_failed`／`invalid_input` 错误码、登录失败日志（阶段 + 稳定码）与浏览器授权说明。安装器大小与 SHA256 见任务记录，Windows 数字版本 `2.3.1.0`、NSIS 基础版本 `2.3.1`；未签名、未自动安装、未启动、未打标签、未推送。本版本无新增数据库迁移（050／051 已在 beta.15 执行）。

已修复：[TASK-20261116-018](../tasks/completed/2026-11/TASK-20261116-018-workbuddy-login-account-save-fix.md) WorkBuddy AI 浏览器登录成功后账号无法保存：新建账号的 `INSERT INTO accounts` 声明 11 列却给了 12 个值（照 Google 版抄写时删掉 `auth_email` 列但没删对应值），SQLite 以 `12 values for 11 columns` 拒绝；账号层错误没有稳定码，最终塌成 `operation_failed`，界面显示「操作未完成，请检查网络和登录状态后重试」。真实账号已验证 `auth/state → auth/token → login/account` 三步走通，失败只在保存；现已修复并新增保存失败码、登录失败日志与登录弹窗说明。目标版本 `v2.3.1-beta.16`。

本地构建：[TASK-20261116-017](../tasks/completed/2026-11/TASK-20261116-017-build-local-v2.3.1-beta.15.md) 已产出 `v2.3.1-beta.15` Windows amd64 生产安装包，内容为第十五个内置服务商 WorkBuddy AI（TASK-20261116-015，`f7ddb0fa`）：安装器 21,304,208 bytes，SHA256 `ab3846b608fe9d844062c9e0cfa9729d550b4def40a0fe56120217e2cf3b1e5e`，Windows 数字版本 `2.3.1.0`、NSIS 基础版本 `2.3.1`；生产编译、NSIS 打包、原生版本资源与发布资产校验通过；未签名、未自动安装、未启动、未打标签、未推送。本版本含数据库迁移 050／051（启动时自动执行，只追加数据：一条内置服务商记录与额度快照表），覆盖安装后首次启动自动升级，既有账号、路由与统计保留。

已实现：[TASK-20261116-015](../tasks/completed/2026-11/TASK-20261116-015-workbuddy-ai-subscription-provider.md) 新增第十五个内置服务商 WorkBuddy AI（腾讯 CodeBuddy 计划国际版，迁移 050／051）：浏览器登录的订阅账号（`workbuddy_login`）、DPAPI 令牌与单飞续期（续期在同一事务重绑目录版本，不会再让模型静默消失）、按账号 `/v3/config` 的后台目录同步、Chat 原生流式透传与非流式／Responses／Messages 网关聚合、Credits 三窗口加预付余额额度（只展示不调度）、账号页登录入口与配额页分区；`task verify` 全绿（后端 `go test . ./internal/...`，前端 156 files／961 tests）。真机登录与真实调用未做（消耗积分，需用户授权），协议事实未经真实账号验证，标注见 ADR-026 与 `docs/product/WORKBUDDY.md`。

本地构建：[TASK-20261116-016](../tasks/completed/2026-11/TASK-20261116-016-build-local-v2.3.1-beta.14.md) 已产出 `v2.3.1-beta.14` Windows amd64 生产安装包，内容为 Responses 输入条数上限与 custom 工具历史修复（TASK-20261116-014，`8f70d45c`，并继承 beta.13 的内联图片修复）：安装器 21,100,525 bytes，SHA256 `9468a3351b07df3c5341ec60040f3b7dde0e4417cb09fe5d7ca9e41dc91262dd`，Windows 数字版本 `2.3.1.0`、NSIS 基础版本 `2.3.1`；生产编译、NSIS 打包、原生版本资源与发布资产校验通过；未签名、未自动安装、未启动、未打标签、未推送。本版本无数据库迁移，覆盖安装后重启 Codex 即可继续长会话。

已修复：[TASK-20261116-014](../tasks/completed/2026-11/TASK-20261116-014-responses-input-item-limit.md) 长会话 Codex 报 `400 unsupported_content`（请求 `e862bb6d…` 1479 ms 本地失败）：Responses 校验仍把输入数组限制在 512 条，而该线程 rollout 已有 514 条、加上每回合注入的动态项超过 512。River／Atria／MiMo 三个适配器改用与 Messages 相同的 100,000 条安全上限（真实边界仍是 16 MiB 请求体）；同时按真实 Key 验证放行 `custom_tool_call`／`custom_tool_call_output`（Codex apply_patch 历史）。517 条／13.9 MB 真实正文在新构建上 `200` + `response.completed`。目标版本 `v2.3.1-beta.14`。

本地构建：[TASK-20261116-013](../tasks/completed/2026-11/TASK-20261116-013-build-local-v2.3.1-beta.13.md) 已产出 `v2.3.1-beta.13` Windows amd64 生产安装包，内容为 River Responses 内联图片校验修复（TASK-20261116-012，`fd6859d7`，并继承 beta.12 的 `include` 修复）：安装器 21,098,055 bytes，SHA256 `3064e84930a0f63ea8c7658045a09d9c34766849b75b524df01dba3ecdac3b23`，Windows 数字版本 `2.3.1.0`、NSIS 基础版本 `2.3.1`；生产编译、NSIS 打包、原生版本资源与发布资产校验通过；未签名、未自动安装、未启动、未打标签、未推送。本版本无数据库迁移，覆盖安装后重启 Codex 即可重试发图。

已修复：[TASK-20261116-012](../tasks/completed/2026-11/TASK-20261116-012-inline-image-limit.md) Codex 把 `view_image` 工具结果交给 River 模型时报 `400 unsupported_content`（请求 `d91090a0…` 161 ms 内本地失败）：工具结果是约 1 MB 的 `data:image/png;base64,…` 内联图片，而 River 适配器把所有图片地址都套上 8 KiB 远程 URL 上限。现在按形式校验——内联 `data:image` 放宽到组件统一的 16 MiB，远程地址保持 8 KiB；空地址、非图片 data URL、超限与未知结构仍明确 400。合成 1 MB PNG 复放：旧构建 400，新构建两次 `200` + `response.completed`，模型答出图片颜色。目标版本 `v2.3.1-beta.13`。

本地构建：[TASK-20261116-011](../tasks/completed/2026-11/TASK-20261116-011-build-local-v2.3.1-beta.12.md) 已产出 `v2.3.1-beta.12` Windows amd64 生产安装包，内容为 Codex 0.169 `include` 取值修复（TASK-20261116-010，`3979c383`，并继承 beta.11 的孤儿工具结果与 beta.12 的 `response.incomplete` 处理）：安装器 21,097,161 bytes，SHA256 `e04b821fdc575548b687779c56ba4b85a0bd388d761baa4be8ed449b4461aa62`，Windows 数字版本 `2.3.1.0`、NSIS 基础版本 `2.3.1`；生产编译、NSIS 打包、原生版本资源与发布资产校验通过；未签名、未自动安装、未启动、未打标签、未推送。本版本无数据库迁移，覆盖安装后重启 Codex 即可重试原会话。

已修复：[TASK-20261116-010](../tasks/completed/2026-11/TASK-20261116-010-codex-unsupported-includes.md) Codex 0.169 起选择 River 模型每轮必失败（`0c372b1` 之后仍复现）：新内核默认请求 `include: ["reasoning.encrypted_content","output.encrypted_content"]`，River 收到 `output.encrypted_content` 会在 `200` 与 SSE 开头之后断开连接。抓到桌面端真实正文（102,957 字节）后逐项对照定位；网关现在在 Codex 入口改走协议路径时移除该取值并记 `codex unsupported includes dropped`（保留 `reasoning.encrypted_content`）。同一正文在新构建隔离实例上两次 `200` + `response.completed`。目标版本 `v2.3.1-beta.12`。

本地构建：[TASK-20261116-009](../tasks/completed/2026-11/TASK-20261116-009-build-local-v2.3.1-beta.11.md) 已产出 `v2.3.1-beta.11` Windows amd64 生产安装包，内容为 Codex 桌面端 + River 流中断修复（TASK-20261116-008，`69c372b1`）：安装器 21,096,005 bytes，SHA256 `563e0f2cbfe242c2cb374f6266b01b1b2d72e58ee00f8dd8517ee76a58c5c3ff`，Windows 数字版本 `2.3.1.0`、NSIS 基础版本 `2.3.1`；生产编译、NSIS 打包、原生版本资源与发布资产校验通过；未签名、未自动安装、未启动、未打标签、未推送。本版本无数据库迁移，覆盖安装后重启 Codex 即可重试原会话。

已修复：[TASK-20261116-008](../tasks/completed/2026-11/TASK-20261116-008-codex-orphan-tool-outputs.md) Codex 桌面端 + River `DeepSeek-V4.1-Flash-1017` 的流中断（`69c372b1`）：根因是桌面端把 Companion Page 快照注入成没有 `call_id` 的 `function_call_output` 伪工具结果，River 收到后先返回 `200` 与 SSE 开头再断开连接，客户端只看到 `error decoding response body`（真实 Key 上 7 组正文对照复现：加回字符串 `call_id` 即恢复完成）。网关在 Codex 入口改走协议路径时移除这类孤儿结果并记 `codex orphan tool outputs dropped`，River 适配器对非 Codex 入口的同类正文返回 `400 unsupported_content`；同批修正 `response.incomplete`（命中输出上限／内容过滤的正常收尾）不再被当成截断，终结事件前结束的流记录 `upstream_stream_kind=incomplete_stream`。真实失败正文在新构建隔离实例上两次 `200` + `response.completed`，`task verify` EXIT=0（155 文件／948 项前端测试、全部 Go 包、Windows production 构建）。构建：TASK-20261116-009（`v2.3.1-beta.11`）。

本地构建：[TASK-20261116-007](../tasks/completed/2026-11/TASK-20261116-007-build-local-v2.3.1-beta.10.md) 已产出 `v2.3.1-beta.10` Windows amd64 生产安装包，内容为配额页 DuMate 积分与本机 Token 用量同卡展示（TASK-20261116-006，`69f1e1db`），并包含 beta.9 的 HowToFix 余额与 Token 用量接入。安装器 21,092,215 bytes，SHA256 `745703c7c0dd41e270eaab9ad7ce8670e8ab434872dcf6b5c3d44e0be0168632`，Windows 数字版本 `2.3.1.0`、NSIS 基础版本 `2.3.1`；生产编译、NSIS 打包、原生版本资源与发布资产校验通过；未签名、未自动安装、未启动、未打标签、未推送。本版本无数据库迁移，覆盖安装后打开配额页即可看到 DuMate 积分与 Token 用量。

已实现：[TASK-20261116-006](../tasks/completed/2026-11/TASK-20261116-006-dumate-quota-points.md) 配额页不再把百度搭子 DuMate 账号标为「暂不支持」（`69f1e1db`）：新增 `dumate_points` 资源类型，卡片展示官方控制台积分（可用积分、已用／总量、到期信息）与该账号本机 Token 用量；实时成功按剩余积分判充足／不足，`stale` 标为待刷新、`unavailable` 标为查询失败，登录态失效显示需要登录且不请求控制台。积分查询与账号页共用查询键与内存快照，纳入单卡／批量刷新与「可监控账号」统计，首页资源卡片复用同一归类。`task verify` EXIT=0（155 文件／948 项前端测试、全部 Go 包、Windows production 构建）。

已实现：[TASK-20261116-004](../tasks/completed/2026-11/TASK-20261116-004-howtofix-quota-balance-usage.md) 配额页不再把 HowToFix 账号标为「暂不支持」（`0a38226d`）：把 `howtofix` 归入既有 `balance` 类资源，卡片上半部分显示官方预付美元剩余额度（缺失或不可解析为待确认，不当作耗尽），下半部分显示该账号本机 Token 用量并注明不是官方账单；单卡刷新、「刷新当前列表」与「可监控账号」统计一并覆盖，首页资源卡片复用同一归类。`task verify` EXIT=0（155 文件／945 项前端测试、全部 Go 包、Windows production 构建）。

本地构建：[TASK-20261116-005](../tasks/completed/2026-11/TASK-20261116-005-build-local-v2.3.1-beta.9.md) 已产出 `v2.3.1-beta.9` Windows amd64 生产安装包，内容为配额页 HowToFix 余额与本机 Token 用量同卡展示（TASK-20261116-004，`0a38226d`）。安装器 21,088,061 bytes，SHA256 `9f19500d862880d483cf7bb964267d192c98c9f257780d153fcb044796ba1af6`，Windows 数字版本 `2.3.1.0`、NSIS 基础版本 `2.3.1`；生产编译、NSIS 打包、原生版本资源与发布资产校验通过；未签名、未自动安装、未启动、未打标签、未推送。本版本无数据库迁移，覆盖安装后打开配额页即可看到 HowToFix 余额与 Token 用量。

本地构建：[TASK-20261116-002](../tasks/completed/2026-11/TASK-20261116-002-build-local-v2.3.1-beta.8.md) 已产出 `v2.3.1-beta.8` Windows amd64 生产安装包，内容为 HowToFix 目录自动同步（TASK-20261116-001）：启动与账号／服务商变更后后台补齐缺失目录、路由页可手动重新同步、账号页不再显示过期余额提示。安装器 21,085,494 bytes，SHA256 `2875014e88f930e2ee51ea2e097505922caa3f4f19b8cbd1c19ec2af63acff6c`，Windows 数字版本 `2.3.1.0`、NSIS 基础版本 `2.3.1`；生产编译、NSIS 打包、原生版本资源与发布资产校验通过；未签名、未自动安装、未启动、未打标签、未推送。用户当前运行 `v2.3.1-beta.7`，需从托盘完全退出并备份数据后覆盖安装；本版本无数据库迁移。

本地构建：[TASK-20261115-012](../tasks/completed/2026-11/TASK-20261115-012-build-local-v2.3.1-beta.7.md) 已产出 `v2.3.1-beta.7` Windows amd64 生产安装包，内容为 HowToFix 内置服务商接入（TASK-20261115-011，`974afdaa`：迁移 049、按账号分组同步 `/v1/models`、Chat 原生透传与 Responses／Messages 转换、预付美元余额面板、前端图标与文案）。安装器 21,075,467 bytes，SHA256 `ea3b699e608a4b969996cd2dd29bed7c25f5a504ed576a1acb89ff35bae80940`，Windows 数字版本 `2.3.1.0`、NSIS 基础版本 `2.3.1`；生产编译、NSIS 打包、原生版本资源与发布资产校验通过；未签名、未自动安装、未启动、未打标签、未推送。用户当前运行 `v2.3.1-beta.6`，需从托盘完全退出并备份数据后覆盖安装，首次启动执行迁移 049。

已实现：[TASK-20261115-011](../tasks/completed/2026-11/TASK-20261115-011-howtofix-provider-integration.md) 新增第十四个内置服务商 HowToFix（`https://api.howtofix.id/v1`，new-api 系 OpenAI 兼容网关，`974afdaa`）：`api_key` 账号、按账号分组同步 `GET /v1/models`（无预设，`hy4` 等分组模型不同）、Chat 原生透传、Responses／Messages 经既有 `agentprotocol` 转换；账号卡按 `/v1/dashboard/billing/subscription` 的 `hard_limit_usd` 显示剩余美元余额（实测该字段就是余额、扣费粒度为上游整数额度单位；`/usage` 恒为 0 故不展示已用）。迁移 049、前端标签与官方图标、余额与「接入检查」白名单完成；建好路由后 Claude Code／Codex／DSH 等受管客户端自动可见。真实 Key 复核：目录 12 个模型、Chat 200、余额字段形状；未接入 Embeddings／Files／签到／分组切换，不宣称原生 Anthropic／Gemini 路由、不发布推理档位。`task verify` EXIT=0（155 文件／940 项前端测试、全部 Go 包、Windows production 构建）。

本地构建：[TASK-20261115-010](../tasks/completed/2026-11/TASK-20261115-010-build-local-v2.3.1-beta.6.md) 已产出 `v2.3.1-beta.6` Windows amd64 生产安装包，内容为流式失败分类改进（TASK-20261115-009：上游在 SSE 里主动报错记为 `upstream_error_event`，非法 JSON／非对象形状仍为 `upstream_stream_failed`，日志追加 `upstream_stream_kind`、`upstream_event_type`、`upstream_error_code`）。安装器 21,029,561 bytes，SHA256 `f593af13b41d1427c814f3f54816a321efa04233d0b2af735b6fe3fc73004659`，Windows 数字版本 `2.3.1.0`、NSIS 基础版本 `2.3.1`；生产编译、NSIS 打包、原生版本资源与发布资产校验通过；未签名、未自动安装、未启动、未打标签、未推送。用户当前运行 `v2.3.1-beta.5`，需覆盖安装后重启 Codex 复测。

已实现：[TASK-20261115-009](../tasks/completed/2026-11/TASK-20261115-009-upstream-stream-error-classification.md) beta.5 安装后 Codex 桌面端 18:47:25–18:47:36 的 6 次请求仍全为 `upstream_stream_failed`（0 Token、200 + SSE）。定位结论：路由与正文形状已经正确——用生产 `CODEX_HOME` 抓到的等价正文（8 个 `namespace` + 11 个 `function` 工具、103 372 字节）经网关顺序重放 18/18 成功，真实 `codex-cli 0.163.0` 一轮对话正常，桌面端独有字段（`personality`、`reasoning.summary`、`text.verbosity`、`service_tier`、`truncation`、`instructions`）逐个探测全部通过；该 11 秒窗口属于上游侧失败。原来两类原因共用一个错误码，客户端只能看到 `error decoding response body`；现在上游主动报错单独记为 `upstream_error_event`，日志带可核实的分类与上游短码（最长 40 字符、只保留字母数字与 `._-`），说明文字仍不回显、不落日志。`task verify` EXIT=0（154 文件／935 项前端测试、全部 Go 包、Windows production 构建）。

本地构建：[TASK-20261115-008](../tasks/completed/2026-11/TASK-20261115-008-build-local-v2.3.1-beta.5.md) 已产出 `v2.3.1-beta.5` Windows amd64 生产安装包，内容为 Codex 入口移除第三方服务商无法表达的命名空间工具（TASK-20261115-007：`type: "namespace"` 分组在交给 River 等只支持函数工具的服务商前移除，函数工具保留并记日志）。安装器 21,021,154 bytes，SHA256 `99f2aa9392ed980a4c654817fe703c0a5ca48c9e85dcb0254489c5f7f0c90e53`，Windows 数字版本 `2.3.1.0`、NSIS 基础版本 `2.3.1`；生产编译、NSIS 打包、原生版本资源与发布资产校验通过；未签名、未自动安装、未启动、未打标签、未推送。

已修复：[TASK-20261115-007](../tasks/completed/2026-11/TASK-20261115-007-codex-namespace-tools.md) beta.4 上 Codex 选 River 模型仍失败：请求已正确路由到 `builtin_river` + `deepseek-ai/DeepSeek-V4.1-Flash-1017`，但 45 ms 内被本地判 `400 unsupported_content`。用临时 `CODEX_HOME` 与只记录字段形状的监听器取到真实正文：Codex 把 MCP 与多智能体工具包成 `type: "namespace"`（8 个分组，含嵌套函数工具），River 只接受 `type: "function"`。网关现在在路由完成后按目标服务商类型移除这些分组、保留全部函数工具与其它字段并记录 `codex namespace tools dropped`；`FromCodexEntry` 只由透明入口设置，`/v1` 与其它客户端不受影响。真实 River Key 下用真实工具形状验证：非流式 200／2733 ms、流式 200／904 ms，回显 `tools` 只剩 `exec_command`。代价：该模型上 MCP／多智能体工具不可用（已写入文档与发行说明）。

已修复：[TASK-20261115-005](../tasks/completed/2026-11/TASK-20261115-005-codex-non-openai-model-routing.md) Codex 客户端选择 River／DeepSeek 等非 OpenAI 模型时整池 401：`/codex/v1` 透明转发只与 OpenAI 共用 Responses 契约，而 `attemptFromAPIKey` 在提供商基址为空时一律回落 `api.openai.com`，把第三方 Key 发到了错误主机；同时透明转发不改写模型与档位，River 的公共 ID／Codex 档位词汇无法还原。现在 `/v1/responses`（含 `/compact`）解析出模型后，若目标不是 OpenAI 就回到协议入口处理（改写官方模型 ID 与 effort、走适配器校验）；其它路径与无法判定模型的请求保持透明，第三方凭据不再发往 `api.openai.com`。真实 River Key 的只读验证：`/codex/v1/responses` + `DeepSeek-V4.1-Flash-1017` 非流式 200／1907 ms、流式 200／833 ms；`task verify` EXIT=0（154 文件／935 项前端测试、54 个 Go 包、Windows production 构建）。真机复测发现命名空间工具问题，已由 TASK-20261115-007 与 `v2.3.1-beta.5` 修复。

本地构建：[TASK-20261115-004](../tasks/completed/2026-11/TASK-20261115-004-build-local-v2.3.1-beta.3.md) 已产出 `v2.3.1-beta.3` Windows amd64 生产安装包，内容为网关回填被 Antigravity 丢弃的工具结果图片（TASK-20261115-003，`f85af40b`：按同一 `tool_call_id` 的参数路径回读本地图片并补成 `inlineData`，仅 Gemini 族生效）。安装器 21,010,954 bytes，SHA256 `d380fd1ba0c9740192ea628998a79c70a3bd6ff59b3b5e6cd15bd634ffa50221`，Windows 数字版本 `2.3.1.0`、NSIS 基础版本 `2.3.1`；生产编译、NSIS 打包、原生版本资源与发布资产校验通过；未签名、未自动安装、未启动、未打标签、未推送。升级后 `read_file` 读图应能直接看到像素；浏览器截图形态不在回填范围；Antigravity 真机复测已通过（模型答出浅绿底 / Z3ZVB9 / 深蓝方块、红菱形、绿圆）。版本提交 `6d2d124b`。
已实现：[TASK-20261115-003](../tasks/completed/2026-11/TASK-20261115-003-antigravity-local-image-backfill.md) Antigravity 在 Enterprise Gateway 模式（`wireProtocol: openai`）下会把工具结果里的图片剥成 `Showing binary file of type image/png` 占位文本：客户端侧 `read_file` 确实产出了 media（会话 `transcript.jsonl` 里既有占位文本也有 `media` 指向落盘 PNG），但同轮请求只多 329 Token，而同一张图经网关直发占 1100+ Token，像素没有出客户端。网关现在按「同一 `tool_call_id` 的调用参数里有绝对路径 + 结果命中图片占位文本」回读本地文件，嗅探为 PNG／JPEG／GIF／WebP 且 ≤12 MiB 时补成同一回合 `functionResponse` 之后的 `inlineData`；仅对目录声明了图片输入的 Gemini 族生效，路径缺失、非图片、超限或参数无路径时保持原样。新增 5 组单元测试（命中回填、单层参数、非图片、缺文件／相对路径／无路径参数／文本结果／其它二进制、非 Gemini 不回填）。

本地构建：[TASK-20261115-002](../tasks/completed/2026-11/TASK-20261115-002-build-local-v2.3.1-beta.2.md) 已产出 `v2.3.1-beta.2` Windows amd64 生产安装包，内容为 Gemini 图片能力（TASK-20261115-001，`1d7120c4`：目录声明 `supportsImages: true`、Chat 接受工具结果 `inlineData`）。安装器 21,007,062 bytes，SHA256 `12ea539d3c689967fde1ace883deb5046397c92478bdc0b6e8eaf3b9326b6968`，Windows 数字版本 `2.3.1.0`、NSIS 基础版本 `2.3.1`；生产编译、NSIS 打包、原生版本资源与发布资产校验通过；未签名、未自动安装、未启动、未打标签、未推送。升级后需重新「同步官方模型」并重启 Antigravity；真机截图复测未执行。版本提交 `2ba857eb`。

已实现：[TASK-20261115-001](../tasks/completed/2026-11/TASK-20261115-001-gemini-image-capability.md) Antigravity 的 Gemini 模型不再被声明成纯文本：Google 订阅目录对 Gemini 发布 `supportsImages: true`（Claude／GPT-OSS 仍为纯文本），Chat 整形接受工具结果里的内联图片并转成同一 user 回合 `functionResponse` 之后的 `inlineData`；此前 agent 用 `read_file` 读 PNG 只得到占位提示。隔离实例真实请求（生产数据副本、端口 3011）三组均 200：用户消息图片 `Pink`、纯文本工具结果对照组明确说拿不到图片、工具结果图片 `Pink`。`task --force verify` EXIT=0（154 文件／935 项前端测试、全部 Go 包、Windows production 构建）。已有账号需重新「同步官方模型」并重连桌面端才会看到新能力；Antigravity 真机复测未执行。实现提交 `1d7120c4`。

本地构建：[TASK-20261114-004](../tasks/completed/2026-11/TASK-20261114-004-build-local-v2.3.1-beta.1.md) 已产出 `v2.3.1-beta.1` Windows amd64 生产安装包，包含流式响应头／心跳修复（TASK-20261114-002，`4347a6d0`）与 DuMate 图片能力声明（TASK-20261114-003，`313a7833`）。安装器 21,003,545 bytes，SHA256 `5505ad3697e470eeab248f0e1dfc2e121eaabf653cff7e183a1cfa89608ef089`，Windows 数字版本 `2.3.1.0`、NSIS 基础版本 `2.3.1`；生产编译、NSIS 打包、原生版本资源与发布资产校验通过；未签名、未自动安装、未启动、未打标签、未推送。Antigravity 桌面端复测与真实 DuMate 发图未执行。版本提交 `a970ca6b`。

已实现：[TASK-20261114-003](../tasks/completed/2026-11/TASK-20261114-003-dumate-image-modality.md) DuMate 的两个预设别名（`model-text`、`dm-auto-model/text.L0`）在模型目录与受管客户端配置里改为声明 `text` + `image` 输入。依据是搭子桌面端自带的模型目录（`qianfan_desk_xdg\<账号>\config\opencode\opencode.json`）给这些别名标了 `text`+`image`；网关的 Chat 整形本来就保留 `image_url`，Responses／Messages 也会转换图片，阻断点只是能力声明。上下文与输出容量仍不发布。目标包与全仓 Go 测试、format／lint／build 均通过；真实账号发图验证未执行。实现提交 `313a7833`。

已修复：[TASK-20261114-002](../tasks/completed/2026-11/TASK-20261114-002-stream-header-before-first-token.md) 流式请求在上游思考期间不再让下游静默：上游超过 3 秒没有首个可见分片就提交 `200` 与 SSE 响应头，之后每 10 秒发一条 `: keep-alive` 注释（遇到未完成事件会跳过），首个事件即失败仍在宽限期内按 HTTP 错误返回。Antigravity 桌面端 60 秒「等响应头」超时导致的一次任务连续 6 条「已取消／未报告」应不再出现；`copyStream` 迁入 `internal/core/proxy/stream.go`。格式／lint／类型检查／Go 与前端测试（154 文件／935 项）／Windows production 构建全部通过；桌面端真机复测待安装新构建。实现提交 `4347a6d0`。

已发布：[TASK-20261114-001](../tasks/completed/2026-11/TASK-20261114-001-release-v2.3.0.md) `v2.3.0` 已于 2026-11-14 17:40:10（Asia/Singapore）公开为正式 Latest。首次漏提交源码已由 `9ac66518` 修复；用户授权后仅更正未发布标签，托管 CI、完整质量门及 Release build／sign／publish 全成功。公开签名安装器 21,030,576 bytes，SHA256 `72c5d243c9bb26f297abbefd63089d669da75f2974ff7b0e5f18339161f2aacc`；生产更新组件的正式／Beta 发现、资产配对、实际下载和摘要复验通过，公开版本资源及证书 pin 通过。新增迁移 046–048；真实 DuMate 账号、覆盖安装和首次实机迁移未验收。不自动安装、启动或操作真实账号，项目自签不代表系统公开信任。

本地构建：[TASK-20261113-021](../tasks/completed/2026-11/TASK-20261113-021-build-local-v2.2.3-beta.24.md) 已产出 `v2.2.3-beta.24` Windows amd64 生产安装包，内容为百度搭子 DuMate 个人版接入（TASK-20261113-020，`741a5d29`：登录态导入与身份绑定、gateway token 合并刷新、Chat 转发与 Responses／Messages 转换、积分与手动签到、迁移 048），并继承 beta.19–beta.23 的用量页分析视图与两栏布局、本机代理探测修复、Google 轮换设置（迁移 047）等。安装器 20,986,834 bytes，SHA256 `56b033b66505a966c243f68c317b43aff2d6c5ab1911d979b4a6999747f953ee`，Windows 数字版本 `2.2.3.0`；生产编译、NSIS 打包、原生版本资源与发布资产校验通过；未签名、未自动安装、未启动、未打标签、未推送。真实百度账号验证未执行。实现提交 `de68b5a2`。

已实现：[TASK-20261113-020](../tasks/completed/2026-11/TASK-20261113-020-dumate-provider-integration.md) 新增第十三个内置服务商百度搭子 DuMate 个人版：`provider/dumate` 只读解析桌面端 `auth.json`（AES-256-GCM）或用户粘贴的 Cookie 请求头，经远端 `user/info` 核对身份后以独立 `dumate_cookie` 账号类型写入 DPAPI；网关按账号与凭据版本合并换取 gateway token（401 只清 token），Chat 原生转发、Responses／Messages 经既有转换；积分与手动签到只读公开接口并区分实时／历史快照／失败，自动签到未实现。迁移 048、路由别名（`model-text`、`dm-auto-model/text.L0`）、Wails 绑定与账号导入／积分／签到界面完成。`task verify` exit 0（154 文件／935 项前端测试、全部 Go 包、Windows production 构建）。真实百度账号验证未执行。实现提交 `741a5d29`。

本地构建：[TASK-20261113-019](../tasks/completed/2026-11/TASK-20261113-019-build-local-v2.2.3-beta.23.md) 已产出 `v2.2.3-beta.23` Windows amd64 生产安装包，包含用量页结构区两栏布局（TASK-20261113-018，`d8d673d9`），并继承 beta.22 的用量页分析图表（TASK-20261113-015，`7f642910`）与本机代理探测主机修复（TASK-20261113-016，`fbc0364a`），以及 beta.19–beta.21 的 Google 卡片瘦身、Antigravity 内联图片、Google 轮换设置（迁移 047）、变体档位修复与进行中置顶。安装器 20,793,487 bytes，SHA256 `e5f21d32e57f0ac6cad49fd5ebfc5aa56ea35fd841652018097eed4450ce66af`，Windows 数字版本 `2.2.3.0`；生产编译、NSIS 打包、原生版本资源与发布资产校验通过；未签名、未自动安装、未启动、未打标签、未推送。用户当前运行 beta.18，首次启动会执行迁移 047。实现提交 `13e4401a`。

已优化：[TASK-20261113-018](../tasks/completed/2026-11/TASK-20261113-018-usage-structure-layout.md) 用量页结构区在宽屏（≥1280px）改为两栏：左栏「Token 构成」在上、「提供商用量占比」在下，右栏「模型用量占比」跨两行，三张卡拼成一个整齐矩形，不再是三列等高在较矮卡片下方留下大片空白。卡片内容区改为可纵向伸展，环形图在富余高度中居中，模型条目均匀铺开；不隐藏内容，也没有新增卡片内滚动条（提供商卡保留原有滚动）。窄屏按构成 → 提供商 → 模型单列堆叠，DOM 顺序与宽屏阅读顺序一致。`task verify` exit 0（151 文件／924 项前端测试）。实现提交 `d8d673d9`。

本地构建：[TASK-20261113-017](../tasks/completed/2026-11/TASK-20261113-017-build-local-v2.2.3-beta.22.md) 已产出 `v2.2.3-beta.22` Windows amd64 生产安装包，包含用量页分析图表（TASK-20261113-015，`7f642910`）与本机代理探测主机修复（TASK-20261113-016，`fbc0364a`），并继承 beta.19–beta.21 的 Google 卡片瘦身、Antigravity 内联图片、Google 轮换设置（迁移 047）、变体档位修复与进行中置顶。安装器 20,791,060 bytes，SHA256 `d5f175876dc7fc3f66b628096bc755f3f4432237cdb33b42b2b1dfd93f84994f`，Windows 数字版本 `2.2.3.0`；生产编译、NSIS 打包、原生版本资源与发布资产校验通过；未签名、未自动安装、未启动、未打标签、未推送。用户当前运行 beta.18，首次启动会执行迁移 047。

已修复：[TASK-20261113-016](../tasks/completed/2026-11/TASK-20261113-016-proxy-detection-host.md) 「探测本机代理」回填的服务器地址不再带 `auto://` 前缀：探测结果新增 `host` 字段，表单不再从展示文本反解主机；地址含协议、端口或路径时就地提示并禁用测试／保存。`task verify` exit 0（151 文件／924 项前端测试）。实现提交 `fbc0364a`。

已实现：[TASK-20261113-015](../tasks/completed/2026-11/TASK-20261113-015-usage-analytics-charts.md) 用量页补齐图表与分析维度：顶部 6 个 KPI（含近 30 天环比、缓存命中下界、成功率），每日趋势支持 7／14／30 天与 Token／请求数切换，新增 Token 构成环形图、模型与提供商占比、Top 6 模型每日堆叠、24 小时时段分布、近 30 天请求质量与账号成员排行，保留「按提供商与模型」明细。数据只读自现有累计表、`usage_accounts` 与 `dashboard_buckets`，无迁移、无图表库；时段与质量只承诺近 30 天。实现提交 `7f642910`。

本地构建：[TASK-20261113-014](../tasks/completed/2026-11/TASK-20261113-014-build-local-v2.2.3-beta.21.md) 已产出 `v2.2.3-beta.21` Windows amd64 生产安装包，包含请求页进行中置顶与分组分隔（TASK-20261113-013，`b0ac93b1`）、变体型号档位修复（TASK-20261113-011，`338261e9`），并继承 beta.19／beta.20 的 Google 卡片瘦身、Antigravity 内联图片与 Google 轮换设置（迁移 047）。安装器 20,763,665 bytes，SHA256 `c4016808b63836a39f23c955f65efc183ce22ffd125bea5b42213a29226ee338`，Windows 数字版本 `2.2.3.0`；生产编译、NSIS 打包、版本资源与发布资产校验通过；未签名、未自动安装、未启动、未打标签、未推送。用户当前运行 beta.18。

已优化：[TASK-20261113-013](../tasks/completed/2026-11/TASK-20261113-013-pin-pending-requests.md) 请求页把进行中的记录固定置顶：列表排序先按 `state='pending'` 分组再按开始时间倒序（跨分页也成立），表格在两组之间插入一条「已结束」分隔行；前端同时按状态再分组一次，组内保持接口顺序。只影响请求页，仪表盘「最近请求」仍是纯时间线。`task --force verify` exit 0（149 文件／904 项前端测试）。

本地构建：[TASK-20261113-012](../tasks/completed/2026-11/TASK-20261113-012-build-local-v2.2.3-beta.20.md) 已产出 `v2.2.3-beta.20` Windows amd64 生产安装包，包含实测有效的变体型号档位修复（TASK-20261113-011，`338261e9`），并继承 beta.19 的 Google 卡片瘦身、Antigravity 内联图片与 Google 轮换设置（迁移 047）。安装器 20,761,087 bytes，SHA256 `e1754bfedb5e4104e4e870017c5a3e70b951908c3cabe8b71ab15f5a5549554c`，Windows 数字版本 `2.2.3.0`；生产编译、NSIS 打包、版本资源与发布资产校验通过；未签名、未自动安装、未启动、未打标签、未推送。用户当前运行 beta.18。

已修复：[TASK-20261113-011](../tasks/completed/2026-11/TASK-20261113-011-variant-effort-without-base-model.md) 上一轮的「型号档位优先」在真实目录下没生效：它依赖目录折叠后的 `Metadata.EffortModels` 映射，而 Google 只发布变体（`gemini-4-hydrogen-high` 等）、没有基础型号 `gemini-4-hydrogen`，折叠因此不会发生，判定恒为假。现在折叠映射不可用时改用同前缀兄弟档位确认（同一前缀下至少两个已知档位），型号后缀即档位；只有一个后缀时保留客户端档位。隔离实例用真实目录复现并验证：`gemini-4-hydrogen-xhigh` + `reasoning_effort: low` → 记录与下发都是 `xhigh`。

本地构建：[TASK-20261113-010](../tasks/completed/2026-11/TASK-20261113-010-build-local-v2.2.3-beta.19.md) 已产出 `v2.2.3-beta.19` Windows amd64 生产安装包，一次性交付 Google 卡片瘦身（`71c97f8c`）、Antigravity 内联图片（`0b55d05d`）、Google 轮换设置（`40f1f92a`，迁移 047）与型号档位修复（`97d15cdb`）。安装器 20,755,171 bytes，SHA256 `f3dbe97bbb4e06eb8bda5511414847b32511c4bfd73900e2eb72c1ef3fbae4d5`，Windows 数字版本 `2.2.3.0`；生产编译、NSIS 打包、版本资源与发布资产校验通过；未签名、未自动安装、未启动、未打标签、未推送。

已优化：[TASK-20261113-009](../tasks/completed/2026-11/TASK-20261113-009-google-card-drop-manual-sync.md) Google 账号卡片去掉重复的「重新同步到 AI Agent」按钮与那段长说明：自动同步已覆盖启动／登录／导入／刷新模型列表，而卡片右上角的刷新图标本身就会触发一次同步，等于保留了手动重试。同步说明移入展开的模型列表底部。

本地构建：[TASK-20261113-008](../tasks/completed/2026-11/TASK-20261113-008-build-local-v2.2.3-beta.18.md) 已产出 `v2.2.3-beta.18` Windows amd64 生产安装包，包含 Antigravity 内联图片修复（TASK-20261113-007，`0b55d05d`），并沿用 beta.17 的 Google 轮换设置与型号档位修复。生产编译、NSIS 打包、原生版本资源与发布资产核对通过。安装器 20,753,619 bytes，SHA256 `05d5773b45c2b9e2b1d0b43b6ab02652bc9d860904659ba16d75f9d29887f270`，Windows 数字版本 `2.2.3.0`；未签名、未自动安装、未启动、未打标签、未推送或公开发布。

已修复：[TASK-20261113-007](../tasks/completed/2026-11/TASK-20261113-007-antigravity-image-input.md) Antigravity 发图片被本地 `400 unsupported_content` 拒绝：整形层只接受纯文本 part，用户消息里的 `image_url` 直接失败。现在用户消息的 `data:` base64 图片转成上游 `inlineData`（白名单 PNG／JPEG／WebP／GIF／HEIC／HEIF，单图 16 MiB），文本与图片并存；远程 URL、非白名单格式与 system／assistant／工具结果里的图片仍明确失败。隔离实例真实请求：非流式与流式各一次 200，1x1 PNG 被上游描述出来，证明图片真的到达模型。

本地构建：[TASK-20261113-006](../tasks/completed/2026-11/TASK-20261113-006-build-local-v2.2.3-beta.17.md) 已产出 `v2.2.3-beta.17` Windows amd64 生产安装包，包含 Google 订阅账号轮换设置（TASK-20261113-005，`40f1f92a`，迁移 047）与变体型号档位优先（TASK-20261113-004，`97d15cdb`）。生产编译、NSIS 打包、原生版本资源与发布资产核对通过。安装器 20,745,659 bytes，SHA256 `a4147c27e2071d6191d3c705f878288efc59657395a07561f52ee0d67fdba637`，Windows 数字版本 `2.2.3.0`；未签名、未自动安装、未启动、未打标签、未推送或公开发布，供用户从托盘退出并备份数据后本地覆盖 beta.16。

已修复：[TASK-20261113-004](../tasks/completed/2026-11/TASK-20261113-004-antigravity-variant-effort-authority.md) Antigravity 选择 `gemini-4-hydrogen-high` 时「推理等级」显示 `low`：桌面端把变体型号当模型发送，同时又带一个档位字段，旧实现用字段值覆盖了型号本身的档位。现在目录确认型号是档位变体时以型号为准（并从正文移除矛盾的档位字段），显示与上游 `thinkingLevel` 都是 high。

已实现：[TASK-20261113-005](../tasks/completed/2026-11/TASK-20261113-005-google-account-rotation.md) Google 账号页新增「Google 账号设置」，可切换队列轮换／平衡切换（迁移 047 新建 `google_settings`）；只对 Google AI 订阅账号生效，API Key 账号与固定账号不参与。截图中的 WebSocket 对 Google 无对应上游传输，不实现；自动激活额度窗口可行但会给账号发送真实消息、消耗额度，待用户确认后另开任务。

本地构建：[TASK-20261113-003](../tasks/completed/2026-11/TASK-20261113-003-build-local-v2.2.3-beta.16.md) 已产出 `v2.2.3-beta.16` Windows amd64 生产安装包，包含 `xhigh` 思考档位透传（TASK-20261113-001，`1263e1f7`）与导入旧版数据后自动同步模型目录（TASK-20261113-002，`c0c06f2f`），无新增迁移。生产编译、NSIS 打包、原生版本资源与发布资产核对通过。安装器 20,732,136 bytes，SHA256 `d92c88a8b7f549b9c3ee8e034e551ab207c7c92ba73fdaff356edc3910c1a462`，Windows 数字版本 `2.2.3.0`；未签名、未自动安装、未启动、未打标签、未推送或公开发布，供用户从托盘退出并备份数据后本地覆盖 beta.15。

已完成：[TASK-20261113-002](../tasks/completed/2026-11/TASK-20261113-002-legacy-import-auto-model-sync.md) 导入旧版数据后自动同步模型目录：`ImportLegacyData` 成功后请求既有的 Google／OpenAI 自动同步（后台扫描 → `RefreshCatalog` 重写受管客户端 → `modelcatalog:updated`），用户不再需要逐个账号点「重新同步到 AI Agent」；导入失败不触发同步，手动按钮保留用于重试。回归测试在隔离 profile 中先消费启动扫描、再导入并断言两个通道各收到一次通知。实现提交 `c0c06f2f`。

已完成：[TASK-20261113-001](../tasks/completed/2026-11/TASK-20261113-001-gemini-xhigh-thinking-level.md) Gemini 4 Hydrogen 的 `xhigh` 档不再被降级：`levelOf` 之前只映射 `low`／`medium`／其它→`high`，模型 ID 已换成 `-xhigh` 但 `thinkingConfig.thinkingLevel` 仍写 `high`。真实请求确认上游接受 `xhigh`（`gemini-4-hydrogen-xhigh`、以及 `gemini-4-hydrogen` + `reasoning_effort: xhigh` 均 200），故改为透传。实现提交 `1263e1f7`。

已修复：[TASK-20261112-017](../tasks/completed/2026-11/TASK-20261112-017-antigravity-response-header-timeout.md) Antigravity 会话在约 30.1 秒统一变成 `502 operation_failed`：订阅客户端 `ResponseHeaderTimeout` 只有 30 秒，而桌面端使用的思考型模型（Gemini 4 Argon 等）在首个 token 前可能先想一分钟以上，流式响应也要等首个分片才有响应头。响应头等待改为 5 分钟、TLS 握手仍 10 秒；同时新增 `clientRequestTimeout`，Antigravity 整请求至少 10 分钟（普通 120 秒会切断长流），其它客户端时限不变。隔离实例验证：带约 8 KB system 的流式请求 60.3 秒返回 200（修复前必然 30.1 秒失败），常速请求仍 9.1 秒。

已修复：[TASK-20261112-015](../tasks/completed/2026-11/TASK-20261112-015-antigravity-protocol-marker.md) Antigravity 请求缺少 `Protocol` 标记导致任意 Google 模型 `400 unsupported_protocol`：桌面端走 `ParseAntigravityRequest` → `parseChatRequest`，该分支没填协议。现在解析层统一标记 `chat`。

已修复：[TASK-20261112-013](../tasks/completed/2026-11/TASK-20261112-013-antigravity-family-model-resolution.md) Antigravity 家族模型名（`gemini-4-argon`）解析到目录变体，实现提交 `c19339b8`。

本地构建：[TASK-20261112-018](../tasks/completed/2026-11/TASK-20261112-018-build-local-v2.2.3-beta.15.md) 已产出 `v2.2.3-beta.15` Windows amd64 生产安装包，包含上述三项 Antigravity 修复，无新增迁移。版本提交 `042d00be`；生产编译、NSIS 打包、原生版本资源与发布资产核对通过。安装器 20,730,171 bytes，SHA256 `ca4d3e87d3e1c46be7bbc1ee1dffc13175104f6b9fa50d9bcf86322624a0c5c5`，Windows 数字版本 `2.2.3.0`；未签名、未自动安装、未启动、未打标签、未推送或公开发布，供用户从托盘退出并备份数据后本地覆盖 beta.14。

本地构建（已被 beta.15 取代）：[TASK-20261112-016](../tasks/completed/2026-11/TASK-20261112-016-build-local-v2.2.3-beta.14.md) 曾产出 `v2.2.3-beta.14`（协议标记修复），安装器 20,727,670 bytes，SHA256 `5f913efb24141c9e1a89d38ec4761998cc8fd261feb10cd589867abc2c40df97`；用户已安装，因 30 秒响应头超时仍失败，由 beta.15 取代。

本地构建：[TASK-20261112-012](../tasks/completed/2026-11/TASK-20261112-012-build-local-v2.2.3-beta.12.md) 已产出 `v2.2.3-beta.12` Windows amd64 生产安装包，把网关页的 Antigravity 入口从整行横幅改为与其它客户端一致的网格卡片（TASK-20261112-011，`b2e501bb`）：品牌图标 + 分组标题 + 描述 + 单条客户端条目（状态徽标按 Antigravity 自身语义显示「已连接本地网关／配置需要检查／尚未配置」，安装状态「已安装／未安装」）+ 分隔线下的整宽操作按钮；提示与 Google 登录说明精简以适配更窄列宽，不再显示拉长卡片的重复模型摘要。仅前端版式与文案，无迁移、无后端变化。版本提交 `89daea9f`；生产编译、NSIS 打包、原生版本资源与发布资产核对通过。安装器 20,717,553 bytes，SHA256 `8aecc54d75eaabdf02dc1e60e5ee805c20e9725946e3e873ca393856c93807d1`，Windows 数字版本 `2.2.3.0`；未签名、未自动安装、未启动、未打标签、未推送或公开发布，供用户从托盘退出并备份数据后本地覆盖 beta.11。

本地构建（已被 beta.12 取代）：[TASK-20261112-010](../tasks/completed/2026-11/TASK-20261112-010-build-local-v2.2.3-beta.11.md) 已产出 `v2.2.3-beta.11` Windows amd64 生产安装包，包含 Antigravity 桌面端官方 Enterprise Gateway 接入与 Google 订阅全部模型（Gemini／Claude／GPT-OSS，TASK-20261112-009），无新增迁移。版本提交 `fbaec345`；生产编译、NSIS 打包、原生版本资源与发布资产核对通过。安装器 20,715,162 bytes，SHA256 `8354c351a9acc0f68608c258574ab7024ca5247d17d715eb84dcc8710ca28af8`，Windows 数字版本 `2.2.3.0`；未签名、未自动安装、未启动、未打标签、未推送或公开发布，用户已覆盖安装，其中 Antigravity 卡片版式由 beta.12 修正。

已实现（待真机）：[TASK-20261112-009](../tasks/completed/2026-11/TASK-20261112-009-antigravity-desktop-client.md)，Antigravity 桌面端通过官方 Enterprise Gateway（`wireProtocol: "openai"`）一键接入本地网关：同时写入 `~/.gemini/config/config.json`（2.30+）与 `~/.antigravity/settings.json`（≤2.29），`models.listSource` 指向 `/v1/models?format=antigravity`，目录发布 Google 订阅账号实际提供的全部文本模型（Gemini、Claude、GPT-OSS）；连接期间不使用 Google 登录，断开按加密备份恢复。桌面端请求复用现有 Google 订阅多账号路由、额度冷却与故障切换，仅对该客户端剥离 `reasoning_effort`／`service_tier`／`metadata`／`store`。Go 全量包测试、前端 typecheck／lint 通过；当前环境未安装桌面端，真机请求验证待用户重启客户端后确认。

已核对：[TASK-20261112-008](../tasks/completed/2026-11/TASK-20261112-008-tool-count-limit-audit.md) 其余五个适配器的 128 工具上限：StepFun（官方 Tool Call 文档写明 “Up to 128 tools are allowed.”）与 Google 订阅（Gemini 函数声明上限 128）**有官方依据，保留**；Kimi、MiniMax、MiMo 三家**没有任何官方或实测依据**，但本机只有 3 个 Google 订阅账号、没有这三家的 Key，本轮无法像 River 那样用真实请求核对，暂未改动。建议后续按 River 方式移除数量分支、保留形状校验并补测试与文档，待有账号时再补一次上游探测。

本地构建：[TASK-20261112-007](../tasks/completed/2026-11/TASK-20261112-007-build-local-v2.2.3-beta.10.md) 已产出 `v2.2.3-beta.10` Windows amd64 生产安装包，包含 River 适配器不再按 128 个工具上限拒绝请求（TASK-20261112-006，`4a62be80`），无新增迁移。版本提交 `2a51e6ab`；生产编译、NSIS 打包、原生版本资源与发布资产核对通过。安装器 20,683,630 bytes，SHA256 `1bf3ab2e6164625afd0bd8a0b038387a48fa51ba69963762e1b3aa4b928c088f`，Windows 数字版本 `2.2.3.0`；未签名、未自动安装、未启动、未打标签、未推送或公开发布，供用户从托盘退出并备份数据后本地覆盖更新，再恢复 DSH 的 OpenPencil MCP 实测 176 个工具。

已修复：[TASK-20261112-006](../tasks/completed/2026-11/TASK-20261112-006-river-tool-count-limit.md)，River 适配器不再按未核对的 128 个工具上限拒绝请求：DeepSeek Harness 把内置工具与三个 MCP 合并发送共 176 个工具，旧实现 `validateTools` 在 129 个就本地返回笼统的 `400 invalid_request`，请求根本未到达上游（生产日志 3 次同特征 400、0 token）。官方 Limits 只公布 50 MiB 请求体，未公布工具数量上限；用生产 Key 直接对上游发送 176 个函数工具实测 200，故移除计数分支，保留 `type=function`、函数名非空且 ≤128 字符的逐条校验，不截断工具。新增 4 组测试（含走 `Client.Forward` 断言 176 个工具原样到达上游）；`docs/product/RIVER.md` 新增「工具数量」说明。`task --force verify` exit 0（147 文件／895 项前端、全部 Go 包、Windows production 构建）。用户侧已临时停用 OpenPencil MCP 恢复可用，发版后可按备份恢复。

本地构建：[TASK-20261112-004](../tasks/completed/2026-11/TASK-20261112-004-build-local-v2.2.3-beta.9.md) 已产出 `v2.2.3-beta.9` Windows amd64 生产安装包，包含 Google 订阅 Agent 链路对齐（TASK-20261112-002，`d4af73e9`，含设置页「Google 订阅请求」／「按原文发送 system prompt」开关），无新增迁移。版本提交 `9f2d825d`；生产编译、NSIS 打包、原生版本资源与发布资产核对通过。安装器 20,678,269 bytes，SHA256 `64221dbddc193f2f3f4cddebc2f977b5f47f29eec1b7b78dd130933a22f9d42f`，Windows 数字版本 `2.2.3.0`；未签名、未自动安装、未启动、未打标签、未推送或公开发布，供用户从托盘退出并备份数据后本地覆盖更新。

已完成：[TASK-20261112-002](../tasks/completed/2026-11/TASK-20261112-002-google-subscription-agent-chain-parity.md)，Google 订阅 Agent 链路对齐参考实现：system prompt 中会被上游当成额度耗尽拒绝的少数行按词打散（设置页「Google 订阅请求」可改为按原文发送）、内容拒绝改报不可重试的 `400 prompt_turned_away`、同 prompt 6 小时预判跳过、容量 429 按上游重置时间休息并在有候选时换号、请求历史修复、模型族生成参数与工具模式（思考档位、`VALIDATED`、跳过签名）、稳定会话标识、模型目录权益与停用过滤、客户端标识与实时协议版本。`task verify` PASS（147 文件／895 项前端、全部 Go 包、Windows production 构建）；真机对照已完成：原文 system prompt 得到 `400 prompt_turned_away`，打散后与删去命中行均为 `200`（1 个订阅账号、`gemini-2.5-flash`、21 工具／约 88.8 KB，各 1 次、无重试）。实现提交 `d4af73e9`。

本地构建：[TASK-20261112-003](../tasks/completed/2026-11/TASK-20261112-003-build-local-v2.2.3-beta.8.md) 已产出 `v2.2.3-beta.8` Windows amd64 生产安装包，包含「保存当前正在使用的端口不再被误判为占用」（TASK-20261112-001，`15842462`），无新增迁移。版本提交 `dc114884`；生产编译、NSIS 打包、原生版本资源与发布资产核对通过。安装器 20,611,512 bytes，SHA256 `cc36c202c52770ecc46a1b0e0936bba8509d6e171c6e5920aeabaf663763002e`，Windows 数字版本 `2.2.3.0`；未签名、未自动安装、未启动、未打标签、未推送或公开发布，供用户从托盘退出并备份数据后本地覆盖更新。

已修复：[TASK-20261112-001](../tasks/completed/2026-11/TASK-20261112-001-fix-proxy-port-self-occupied-adjustment.md) 保存当前正在使用的网关端口不再被误判为占用：软件开着时「保存端口」填当前端口（生产 3000）会被自动避让成 3001 并 `Adjusted=true`，点「恢复默认端口」同样中招。根因是可用性探测只能回答「还能不能再监听一次」，本进程自己持有的端口必然探测失败；状态栏 `proxyPortState` 早已把运行中端口视为可用，保存流程 `applyProxyPort` 漏了同一例外。现由 `listeningPort()` 统一表达「本进程持有的端口」（以 `Runtime.State == running` 为前提，`error`／`stopped` 保留的端口号不算持有）：目标端口等于它时跳过探测并按无变化处理——不重启监听器、不取消在途请求、不改写受管客户端、不落盘新端口；其它端口仍照常探测与避让。新增 3 项回归测试（含以 `StartedAt` 未变化证明监听器未重启，及「被其它程序占用时仍避让」防过度放宽）。format／lint／typecheck／Go 全部包／`task build` 通过；前端全量测试在默认并发下出现 3 项既有超时（`stepfun.test.tsx`、`kimi-code.test.tsx`，与本次改动无关），限 4 worker 重跑 146 文件／893 项全部通过。

本地构建：[TASK-20261111-002](../tasks/completed/2026-11/TASK-20261111-002-build-local-v2.2.3-beta.7.md) 已产出 `v2.2.3-beta.7` Windows amd64 生产安装包，包含单实例守卫与重复启动时的窗口唤起（TASK-20261111-001，`5d6fef11`），无新增迁移。版本提交 `07cd91ad`；生产编译、NSIS 打包、原生版本资源与发布资产核对通过。安装器 20,608,748 bytes，SHA256 `6b1260117d1179973b23ccb2702a8981e7d924ca090997ef59b23c41119b2da4`，Windows 数字版本 `2.2.3.0`；未签名、未自动安装、未启动、未打标签、未推送或公开发布，供用户从托盘退出并备份数据后本地覆盖更新；原生窗口置前待用户实机确认。

已修复：[TASK-20261111-001](../tasks/completed/2026-11/TASK-20261111-001-single-instance-window-activation.md) 补齐单实例：`main()` 在读取配置、打开数据库、执行迁移与初始化日志之前取得 profile 级命名互斥量；重复启动只向已运行实例发送激活事件并以 0 退出，已有实例再显示并聚焦主窗口（托盘隐藏与最小化均可恢复），生产／开发／测试 profile 仍各自独立。生产日志中 2026-11-11 20:31:25 的第二次启动（控制端口 3890 绑定失败）不再发生。`task verify` exit 0（53 个 Go 测试包、前端 146 文件／893 项、Windows production 编译）；进程级验证中重复启动 259 ms 内 exit 0 且未创建数据目录、未写日志。实现提交 `5d6fef11`；原生窗口前台激活待用户实机确认（本会话 WebView2 报 `800700aa`，无法创建窗口控制器）。

本地构建：[TASK-20261110-004](../tasks/completed/2026-11/TASK-20261110-004-build-local-v2.2.3-beta.6.md) 已产出 `v2.2.3-beta.6` Windows amd64 生产安装包，包含仪表盘／用量／请求页手动刷新按钮移除与日志页脚固定行高（TASK-20261110-003，`d383ccc7`），无新增迁移。版本提交 `375e5333`；生产编译、NSIS 打包、原生版本资源与发布资产核对通过。安装器 20,599,143 bytes，SHA256 `e691d8caef25d49ccc542663dc496f14d60201ba05f2fe6139bd4399cc373ca5`，Windows 数字版本 `2.2.3.0`；未签名、未自动安装、未启动、未打标签、未推送或公开发布，供用户从托盘退出并备份数据后本地覆盖更新。

已完成：[TASK-20261110-003](../tasks/completed/2026-11/TASK-20261110-003-remove-manual-refresh-and-stabilize-log-footer.md)：移除仪表盘「刷新概况」、用量页与请求页的「刷新」按钮（三页本就按记账事件与 5 秒轮询自动更新），日志页脚「回到最新」按钮与「自动跟随最新」提示改为共用固定 32px 槽位，跟随状态切换不再挤压日志列表、页面不再跳动。全量前端测试（限 4 worker，146 文件／893 项）、Go 全部包测试与生产构建通过；`task verify` 在默认并发下因 3 个无关既有文件的 5 秒超时中断，单独重跑与限并发全量均通过。实现提交 `d383ccc7`。

本地构建：[TASK-20261110-002](../tasks/completed/2026-11/TASK-20261110-002-build-local-v2.2.3-beta.5.md) 已产出 `v2.2.3-beta.5` Windows amd64 生产安装包，包含 OpenAI API Key Codex 接入修复（`a175b8ca`），版本提交 `c6e1d167`，无新增迁移。按用户要求不重跑测试；强制生产编译、NSIS 打包、原生版本资源与发布资产核对通过。安装器 20,597,316 bytes，SHA256 `b25030280c702cdf03db8c7a3bb21f40ee3b612996be56212f9e087106dfd483`，Windows 数字版本 `2.2.3.0`；未签名、未自动安装、未启动、未打标签、未推送或公开发布，供用户从托盘退出并备份数据后本地覆盖更新。

已完成代码修复：[TASK-20261110-001](../tasks/completed/2026-11/TASK-20261110-001-fix-openai-apikey-codex.md) 修复 OpenAI API Key 的 Codex 默认 API 基址、后台模型同步及新增账号同步通知。官方模型目录认证 HTTP 200，后端全量测试、OpenAI 前端 10 项及开发模式 Go 编译通过；前端全量质量门／Task 构建未完成，限制见任务记录。未改生产数据、未替换安装版、未发送真实计费推理。

本地构建：[TASK-20261109-005](../tasks/completed/2026-11/TASK-20261109-005-build-local-v2.2.3-beta.4.md) 已产出 `v2.2.3-beta.4` Windows amd64 生产安装包，包含请求明细记录并展示推理等级（TASK-20261109-004，`e8dfc47e`），新增迁移 046（`request_records.reasoning_effort`）。版本提交 `60dda7a3`；生产编译、NSIS 打包、原生版本资源与发布资产校验通过。安装器 20,594,633 bytes，SHA256 `367a8d4240656e3d1d7eb3bc325b6cf8b3c867fdd5e1900e3fa1b9a1f7bce4f7`，Windows 数字版本 `2.2.3.0`；未签名、未自动安装、未启动、未打标签、未推送或公开发布，供用户从托盘退出后本地覆盖更新。

已完成：[TASK-20261109-004](../tasks/completed/2026-11/TASK-20261109-004-request-reasoning-effort.md)，请求明细记录并展示推理等级：迁移 046 增加 `reasoning_effort`，档位在请求时从正文旁路提取（Messages `output_config.effort`／Responses `reasoning.effort`／Chat `reasoning_effort`），以路由改写后的实际档位为准；未指定、历史记录与不可解析正文显示「—」，不推测上游默认值，不参与聚合与计费。列表新增「推理等级」列并带说明提示，详情新增同名字段。实现提交 `e8dfc47e`；`go test . ./internal/...`（51 包）、`go vet`、`staticcheck`、前端 typecheck／lint、892 项前端测试（Vitest 限 4 worker）与生产构建全部通过，原生窗口观感待用户实机确认。

本地构建：[TASK-20261109-003](../tasks/completed/2026-11/TASK-20261109-003-build-local-v2.2.3-beta.3.md) 已产出 `v2.2.3-beta.3` Windows amd64 生产安装包，包含 OpenAI 按量 API Key 账号接入 Codex（TASK-20261109-002，`eb2095dd`），无新增数据库迁移。版本提交 `fc044397`；生产编译、NSIS 打包、原生版本资源与发布资产校验通过。安装器 20,587,976 bytes，SHA256 `49a28d0d8fb5c5d5eab65919aded90e4ebca472ed7909c7d7a8a44380e84169b`，Windows 数字版本 `2.2.3.0`；未签名、未自动安装、未启动、未打标签、未推送或公开发布，供用户本地覆盖更新。

本地构建：[TASK-20261109-001](../tasks/completed/2026-11/TASK-20261109-001-build-local-v2.2.3-beta.2.md) 已产出 `v2.2.3-beta.2` Windows amd64 生产安装包，包含 OpenAI 目录自动同步与兜底轮换（TASK-20261107-001，`d6f413b0`），无新增数据库迁移。版本提交 `46745cb1`；生产编译、NSIS 打包、原生版本资源与发布资产校验通过。安装器 20,572,398 bytes，SHA256 `f0bd1994de7536cdde99468662e75a4ac5204f340e6b8a44f099fe7de5045770`，Windows 数字版本 `2.2.3.0`；未签名、未自动安装、未启动、未打标签、未推送或公开发布，供用户本地覆盖更新。

本地构建：[TASK-20261104-002](../tasks/completed/2026-11/TASK-20261104-002-build-local-wails-v3.1.0-beta.md) 已产出 `v2.2.3-beta.1` Windows amd64 生产安装包，源码提交 `8399d382`，包含 Wails `v3.1.0` 升级，无新增数据库迁移。按用户要求未重复测试或完整质量门，仅执行生产构建／NSIS 打包及原生版本资源、构建信息、摘要校验。安装器 20,555,019 bytes，SHA256 `e11b86bb53ed1e7605afeecaa8e8d5c8cfe983ce7b877ffebb825441b92e5a61`，Windows 数字版本 `2.2.3.0`；未签名、未自动安装、未启动、未打标签、未推送或公开发布，供用户本地覆盖更新。

已完成：[TASK-20261107-001](../tasks/completed/2026-11/TASK-20261107-001-auto-catalog-sync-and-rotation-resilience.md)，OpenAI 订阅模型目录在启动、授权变化与账号更新后后台自动同步；目录过期／为空／同步失败时 `/codex/v1` 透明入口仍按同池候选执行队列／平衡轮换，不再固定第一个账号。同步失败保留旧快照并只记录固定错误码，模型目录页展示只读同步状态。完整 Go／前端测试（146 文件／891 项）、类型检查、lint 与生产构建通过；`task verify` 的 build 依赖在环境中卡住，已用等价 `pnpm build` 与生产标签 `go build` 补足。实现提交 `d6f413b0`，未推送。

已完成：[TASK-20261104-001](../tasks/completed/2026-11/TASK-20261104-001-upgrade-wails-v3.1.0.md)，Wails Go 模块、前端 runtime、本机 CLI 与 CI／Release 已固定升级到正式版 `3.1.0`；保留现有 Taskfile。完整质量门（Vitest 限 4 并发，146 文件／890 项前端测试、51 个 Go 测试包）与隔离 Windows 开发 EXE 构建、原生版本资源核验通过，实现提交 `b74dd234`；未制作安装包、未启动应用、未推送，原生窗口／托盘人工验收仍待执行。

当前 GitHub 正式版：[v2.2.2](https://github.com/mibgb65-cloud/OmniProxy/releases/tag/v2.2.2)，2026-11-01 23:24:49（Asia/Singapore）公开为 stable Latest，标签源码 `077194e5`。修复 Codex 订阅目录容量丢失与自动压缩触发依据缺失；main CI [41319427444](https://github.com/mibgb65-cloud/OmniProxy/actions/runs/41319427444) 及 Release [41319427603](https://github.com/mibgb65-cloud/OmniProxy/actions/runs/41319427603) 的构建／签名／发布全部成功。升级后同步受影响账号模型并重新加载 Codex；本轮不做真实客户端／覆盖安装验收，完整记录见 [TASK-20261101-001](../tasks/completed/2026-11/TASK-20261101-001-codex-auto-compaction-capacity.md)。下方保留历史发布与构建记录。

GitHub 发布已完成：[TASK-20261031-005](../tasks/completed/2026-10/TASK-20261031-005-release-v2.2.1.md)，[v2.2.1](https://github.com/mibgb65-cloud/OmniProxy/releases/tag/v2.2.1) 于 2026-10-31 21:25:03（Asia/Singapore）公开为正式 Latest（非草稿、非预发布）。标签源码 `870c1344`，main CI [41204152658](https://github.com/mibgb65-cloud/OmniProxy/actions/runs/41204152658) 与 Release [41204152545](https://github.com/mibgb65-cloud/OmniProxy/actions/runs/41204152545) 全部成功（build／sign／publish）。公开安装器 20,406,184 bytes，SHA256 `b94f311eb8c12a4ad92f21fd8076dc454470e865fb6e01bb743bfbf4574040ad`，与侧车摘要、GitHub API digest 及实际下载一致；签名证书 `CN=OmniProxy Self-Signed`，SHA256 pin `bfd485e9…c054` 匹配仓库公开证书。生产更新组件的正式／Beta 发现、资产选择、下载与摘要复验全部通过（本次默认传输未再出现 EOF）。实机覆盖安装、迁移 045 首次执行与原生窗口观感保持独立人工验收。

本地构建：[TASK-20261031-004](../tasks/completed/2026-10/TASK-20261031-004-build-local-v2.2.1-beta.5-installer.md) 已产出 `v2.2.1-beta.5` 本地 Windows amd64 production 安装包，内容为账号 Token 用量改为终身累计（TASK-20261031-003，`c2c538b4`）：账号卡片／配额页此前读受保留上限（默认 10000 条）约束的 `request_records`，与「用量」页相差 1.5–2.4 倍且会随时间下降；迁移 045 新建按记账身份索引的 `usage_accounts`，与 `usage_totals`／`usage_buckets`／`usage_provider_models` 同事务按差值累计，建表时从每日桶回填历史（`rv_1fjif` 卡片 749,404,763 → 1,798,841,626）。完整质量门（146 文件／890 项前端测试、51 个 Go 包）、NSIS 打包、Windows 版本资源与发布资产校验通过；安装器 20,366,155 bytes，SHA256 `10d3c0664ca7424c6bef4b1a77f5c27ca5f94e1383567eafbc5bafb7f433ef38`，Windows 数字版本 `2.2.1.0`。未签名、未自动安装、未打标签、未推送或公开发布，供用户本地覆盖更新。

已修复：[TASK-20261031-003](../tasks/completed/2026-10/TASK-20261031-003-account-lifetime-token-usage.md)，账号卡片／配额页的「Token 用量」改为该记账身份的终身累计，不再随请求明细淘汰而变小：此前它读受保留上限（默认 10000 条）约束的 `request_records`，而同账号在「用量」页读不淘汰的每日桶，实测相差 1.5–2.4 倍（`rv_1fjif` 1,798,841,626 对 749,404,763、`mibgb65@gmail.com` 1,029,907,068 对 703,496,436），卡片数值甚至会下降。迁移 045 新建 `usage_accounts`（`subject` 主键），与 `usage_totals`／`usage_buckets`／`usage_provider_models` 在同一记账事务内按差值更新，缓存明细只增不减；建表时从每日桶回填 Token／请求数／完整用量数，并用仍在保留期内的明细回填缓存已知部分（更早的缓存保持下界语义）。`AccountTokenUsage` 改主键读取，`pendingRequests` 仍取留存明细；身份边界与每日桶一致，订阅身份为「提供商类型 + 邮箱 + 工作区」。新增「淘汰 5 条明细后累计仍为 105000」「删除账号行不减少」「同一请求重复缓存快照不重复计入」「迁移回填」四项回归测试。实现提交 `c2c538b4`。

本地构建：[TASK-20261031-002](../tasks/completed/2026-10/TASK-20261031-002-build-local-v2.2.1-beta.4-installer.md) 已产出 `v2.2.1-beta.4` 本地 Windows amd64 production 安装包，修正账号页原位展开面板里账号卡片被拉成半个屏幕宽：`bento-accounts.css` 曾用 `repeat(2, minmax(0, 1fr))` 覆盖详情页既有的封顶列宽，2560×1392 全屏时单卡约 1075px、卡片内额度与 Token 信息被摊平；现沿用 `auto-fill` + `clamp(20rem, …, 28rem)` 只覆盖间距，宽屏只增列不增宽（同一容器 2 列 × ≈1075px → 4 列 × 448px），窄面板单列时用满 28rem 上限，并补 3 项 CSS 断言测试禁止再写固定列数。完整质量门（146 文件／890 项前端测试）、NSIS 打包、Windows 版本资源与发布资产校验通过；安装器 20,357,883 bytes，SHA256 `85727445caac9adb51d2e2636c42819006d7d5670eada16f9eb9384b4c435475`。未签名、未自动安装、未打标签、未推送或公开发布，供用户本地覆盖更新。

本地构建：[TASK-20261030-006](../tasks/completed/2026-10/TASK-20261030-006-reset-credit-usability.md) 已产出 `v2.2.1-beta.3`（已被 beta.4 取代）本地 Windows amd64 production 安装包，修正「重置卡」面板里「使用这张卡」按钮变灰。安装器 20,356,443 bytes，SHA256 `5ba8696e9490ab5c57fab45fe79e3bb6a461081e9ea3bf4e7fc80a4f4ff95553`。

本地构建：[TASK-20261030-005](../tasks/completed/2026-10/TASK-20261030-005-accounts-dock-pinned-scroll-area.md) 已产出 `v2.2.1-beta.2` 本地 Windows amd64 production 安装包，修正账号页展开态的滚动归属：外层页面滚动区在展开时被锁定（`data-locked` + `overflow-y: clip`）并把偏移归零，覆盖层自身 `overflow: clip`，Dock 所在两行网格改用显式 `data-has-dock`；即使滚动内容里残留 660px 溢出，页面也不可滚动、Dock 坐标不变，只有详情区滚动。完整质量门（145 文件／885 项前端测试）、NSIS 打包、Windows 版本资源与发布资产校验通过；安装器 20,354,025 bytes，SHA256 `0d2ad9a56c2edfc44ec6ee1314ef315bc72732e41d8c8b71d1935c031b3d866f`。未签名、未自动安装、未打标签、未推送或公开发布，供用户本地覆盖更新。

本地构建：[TASK-20261030-004](../tasks/completed/2026-10/TASK-20261030-004-build-local-v2.2.1-beta.1-installer.md) 已产出 `v2.2.1-beta.1` 本地 Windows amd64 production 安装包，相对公开 `2.2.0` 的用户可见改动为仪表盘右侧卡片自适应填充（TASK-20261030-003，`c6c2f658`）与账号页提供商切换栏固定／详情独立滚动（TASK-20261030-002，`ab47f044`）；完整质量门（145 文件／884 项前端测试）、NSIS 打包、Windows 版本资源（应用 `2.2.1-beta.1`、安装器 `2.2.1`、数字版本 `2.2.1.0`）与发布资产校验通过。安装器 20,352,203 bytes，SHA256 `8f14e3281b5984927ee9c2c251d5eb5d1294b2e29391f902f6970608dfa54cd1`。未签名、未自动安装、未打标签、未推送或公开发布，供用户本地覆盖更新。

已优化：[TASK-20261030-003](../tasks/completed/2026-10/TASK-20261030-003-dashboard-cards-adaptive-fill.md)，仪表盘在超宽窗口不再出现右侧卡片下方的大块空白：两行网格由 `items-start` 改为拉伸对齐、`2xl` 断点把 2:1 收到 1.75:1；「待处理问题」空态换成三行体检清单（订阅登录／额度与余额／路由配置，与问题列表共用同一过滤口径，有单测断言两者一致），有 issue 时按类型分组计数并用一行带出「其余正常」；「资源概况」新增健康分布条与按供应商状态点阵，缓存与入口收口到卡底；调用趋势绘图高度改为 13／14.5／16.5rem 断点变量、柱宽上限 28px。`task verify` exit 0（145 文件／884 项前端测试、Windows production 构建），隔离 Chromium 2560×1392 与 1440×900 截图核对通过，原生 WebView2 观感待确认。

已修复：[TASK-20261030-002](../tasks/completed/2026-10/TASK-20261030-002-accounts-dock-scroll-stability.md)，账号页提供商切换栏不再在页面底部上下移动：展开后使用有界工作区与独立详情滚动，Dock 固定到底部且不遮挡账号内容；动画副本保留滚动位置。32 项针对性测试、隔离 Chromium 11 项布局／交互检查及完整质量门通过（145 文件／883 项前端测试、Windows production 构建；Vitest 进程限制为 4 worker）。实现提交 `ab47f044`；原生 WebView2 观感待确认。

GitHub 发布已完成：[TASK-20261030-001](../tasks/completed/2026-10/TASK-20261030-001-release-v2.2.0.md)，[v2.2.0](https://github.com/mibgb65-cloud/OmniProxy/releases/tag/v2.2.0) 于 2026-10-30 14:10:34（Asia/Singapore）公开为正式 Latest。发布源码 CI、Release 构建／自签／篡改拒绝和公开资产校验通过；安装器 20,384,832 bytes，SHA256 `36a59e88eb369a2d0ee296e93b7e76b34bbb7e0fe48ff986e2d310a27d3404d7`。正式／Beta 发现及临时 HTTP/1.1 公开下载复核通过，本机默认传输仍有 EOF／摘要获取失败，实机覆盖安装与原生窗口验收保持独立。

本地构建：[TASK-20261029-009](../tasks/completed/2026-10/TASK-20261029-009-build-local-v2.1.1-beta.5-installer.md) 已产出 `v2.1.1-beta.5` 本地 Windows amd64 production 安装包，内容为全部弹窗与浮层的进出过渡（TASK-20261029-008）、「更新完成」提示（TASK-20261029-005）、升级浮窗三段式布局与浮窗／设置页共用的 Markdown 渲染；完整质量门（145 文件／880 项前端测试）、NSIS 打包、Windows 版本资源（应用 `2.1.1-beta.5`、安装器 `2.1.1`、数字版本 `2.1.1.0`）与发布资产校验通过。安装器 20,343,683 bytes，SHA256 `96df05939fe238f8c386d3d07969a07a1b9a3bfd6a7703b05fd8ca1f2376dfa4`。未签名、未自动安装、未打标签、未推送或公开发布，供用户本地覆盖更新。

已修复：[TASK-20261029-008](../tasks/completed/2026-10/TASK-20261029-008-unify-overlay-motion.md)，弹窗与浮层的过渡扫尾：12 个弹窗（账号新增／编辑／删除确认、订阅登录、请求详情、Google 项目、代理设置、路由编辑／删除、优先级编辑、设置窗口、两个更新浮窗）与 5 个浮层（账号设置、MiMo 详情、模型预览、订阅模型、重置卡）统一为 150ms 淡入淡出 + 轻微缩放，全局提示补上退出过渡；仍是条件挂载的四处改为常驻，新增 `useLastValue`（关闭动画期间保留数据）与 `useOpenGeneration`（重新打开换 key 保持空白草稿），`ProviderPriorityEditor`／`ProxySettingsDialog` 改为受控 `open`。`task verify` exit 0（145 文件／880 项前端测试、Windows production 构建），生产 CSS 与审计脚本确认无「进入有、退出无」的残留。实现提交 `a226264d`。原生 WebView2 观感待用户确认。

已修复：[TASK-20261029-006](../tasks/completed/2026-10/TASK-20261029-006-settings-dialog-exit-animation.md)，关闭「设置与关于」窗口不再闪一下就消失：内容改为常驻 `Dialog.Portal`，由 Radix Presence 控制挂载生命周期，遮罩与窗口补上 150ms 的淡入淡出与 `.95` 缩放（`motion-safe`，减少动画偏好下直接切换）；居中用独立 `translate` 属性，缩放期间不跳位。升级浮窗与「更新完成」浮窗同步补齐退出动画。关闭后内容仍由 Presence 释放，焦点归还、草稿保留与按需加载的既有测试全部维持。`task verify` exit 0（145 文件／880 项前端测试、Windows production 构建），生产 CSS 工具类与静态采样截图核对通过。实现提交 `7d4ff154`。

已实现：[TASK-20261029-005](../tasks/completed/2026-10/TASK-20261029-005-update-completed-notice.md)，升级完成后不再没有任何反馈：后端在更新记录里保存安装前版本与「已提示」版本，`restore()` 判定升级确实生效且尚未提示时给出一次性 `installed` 通知；前端根布局挂载监视器，自动弹出三段式「更新完成」浮窗，说明「升级前版本 → 当前版本」并按 Markdown 列出本版新增内容（正文取构建内置的 `docs/releases/<运行版本>.md`，不额外联网）。确认、关闭按钮、Esc 与遮罩点击都写入 `noticeSeen` 回执，同一版本只提示一次，写入失败不假装已读；「查看完整更新日志」先回执再打开设置页关于分区。「只下载未安装」「安装回执失败」「无更新记录」都不提示。`task verify` exit 0（145 文件／880 项前端测试、Windows production 构建），隔离 Chromium 深浅主题与 900×560／760×560 窄窗截图核对通过；原生 WebView2 与 140% 字号观感待用户本地更新后确认。实现提交 `84e3b785`。

已修复：[TASK-20261029-003](../tasks/completed/2026-10/TASK-20261029-003-settings-changelog-markdown.md)，设置页「当前版本更新日志」不再原样显示 Markdown 记号，改由与升级浮窗共用的 `Markdown` 组件渲染；卡片保留区域语义与版本代码样式，顶部重复标题由 `withoutTopHeading` 去掉，链接白名单（仅 `http(s)` 与根相对路径）与「远端图片只保留替代文字」的安全边界一并生效。删除了旧的 `parseReleaseNotes`／`ReleaseNoteBlock` 手写分支。新增 3 项卡片测试（渲染真实发布说明、链接只出 2 条、`<script>` 不进 DOM）与 3 项 `withoutTopHeading` 测试；`task verify` exit 0（143 文件／873 项前端测试、Windows production 构建）。实现提交 `ae97d7b8`。

本地构建（已被 beta.2 取代）：[TASK-20261029-002](../tasks/completed/2026-10/TASK-20261029-002-build-local-v2.1.1-beta.1-installer.md) 曾产出 `v2.1.1-beta.1` 本地 Windows amd64 production 安装包，内容为升级浮窗三段式布局与发布说明 Markdown 渲染；完整质量门（142 文件／869 项前端测试）、NSIS 打包、Windows 版本资源与发布资产校验通过。安装器 20,332,085 bytes，SHA256 `b029b3742df30bd6d253738891a5e9ff6bb5abdf8a8bdd82293d5e4f80a53a5c`。因不含 TASK-20261029-003 的设置页修复，未交付使用，由 `v2.1.1-beta.2` 取代。

已优化：[TASK-20261029-001](../tasks/completed/2026-10/TASK-20261029-001-update-dialog-layout-and-markdown.md)，升级浮窗改为「固定标题栏 + 可滚动正文 + 固定操作区」，版本摘要按「当前版本 → 可升级版本」分区并附发布时间／包大小／发布页入口；发布说明不再原样输出 Markdown 源码，改由新增的零依赖解析器（块级 + 行内）渲染标题、段落、粗体／斜体／行内代码、链接、有序／无序及嵌套列表、引用、代码块与分隔线，HTML 与 `javascript:` 链接只作纯文本、远端图片只保留替代文字。`task verify` exit 0（142 文件／869 项前端测试、Windows production 构建），隔离 Chromium 深浅主题／空闲／可重启及 900×560 窄窗截图核对通过；原生 WebView2 实机观感待用户确认。实现提交 `cd67d25b`。

已发布：[TASK-20261028-012](../tasks/completed/2026-10/TASK-20261028-012-release-v2.1.0.md)。`v2.1.0` 于 2026-10-29（Asia/Singapore）公开为正式 Latest；main CI `40719270841`、Release `40719321092` 成功，完整质量门（139 文件／851 项前端测试）、托管生产构建、项目自签／证书 pin／篡改拒绝及摘要复验通过。生产更新组件确认正式／Beta 渠道均发现新版，公开下载及校验成功；未自动安装或改动用户数据。

本地构建：[TASK-20261028-011](../tasks/completed/2026-10/TASK-20261028-011-build-local-v2.0.1-beta.7-installer.md) 已产出 `v2.0.1-beta.7` Windows amd64 production 安装包，包含 TASK-20261028-010 的账号 Dock 越界与遮挡修复；完整质量门（139 文件／851 项前端测试）、NSIS 打包、原生版本资源与 SHA256 校验通过。安装包 20,318,085 bytes，SHA256 `515bff6d371f4a84ea8742af32998c51d36c3ebfef42860b9f8f0478a65d4664`。未签名、未自动安装、未打标签、未推送或公开发布，供用户本地覆盖更新。

已修复：[TASK-20261028-010](../tasks/completed/2026-10/TASK-20261028-010-fix-provider-dock-layout.md)，账号页提供商切换动画不再侵入侧栏：副本限制在账号网格和主视口内，详情／Dock／迷你卡片分层绘制，Dock 使用不透明主题底色，避免文字和图标重叠。`task --force verify` exit 0（139 文件／851 项前端测试、Go 检查及 Windows production 构建），隔离 Chromium 九组检查通过；原生测试实例无可操作窗口或 CDP，实机视觉仍待确认。未重打安装包或替换运行中的安装版。实现提交 `970990e0`。

本地构建：[TASK-20261028-009](../tasks/completed/2026-10/TASK-20261028-009-build-local-v2.0.1-beta.6-installer.md) 已产出 `v2.0.1-beta.6` 本地 Windows amd64 production 安装包（未签名、未打标签、未推送、未公开发布），内容为本地网关端口可配置与端口冲突自动避让；`task --force verify` exit 0（139 文件／849 项前端测试）、NSIS 打包、Windows 版本资源与发布资产校验通过。安装器 20,315,659 bytes，SHA256 `3fee16a3f6d79358c4a1bfdd9da662455b527de435d224a97fe58fa686eb7aa3`，覆盖安装由用户执行。

已实现：[TASK-20261028-008](../tasks/completed/2026-10/TASK-20261028-008-configurable-gateway-port.md)，本地网关端口可配置：`app.json` 新增 `proxyPort`（`OMNIPROXY_PROXY_PORT` 仍优先，锁定时界面只读），设置页「通用设置 → 本地网关端口」保存后监听器在新端口重启、受管客户端地址同步改写；端口被占用时（含启动自动启动）在同区间自动避让 20 个候选端口并持久化，被外部改动过的客户端保持原样并提示重新配置。新增 `internal/core/netport`、`proxy.Server.SetPort`、`gateway.Service.SetPort`、`agentconfig.RebasePort`。`task verify` exit 0（139 文件／849 项前端测试、Windows production 构建），原生窗口与真实客户端联调待人工验收。

已实现：[TASK-20261028-007](../tasks/completed/2026-10/TASK-20261028-007-accounts-bento-motion-polish.md)，修复账号 Bento 闪动与 Dock 拥挤：保留 600ms 原位布局动画，改用可打断的只读过渡层与文字反缩放，移除整块 0.12 淡化；底部改为单行横向滚动切换条，去除详情总外框与额度嵌套框。`task --force verify` 通过（138 文件／841 项前端测试、Go 检查和 Windows production 构建），隔离 Chromium 九项检查通过。原生隔离 WebView2 未加载出可操作页面，原生观感仍待实机确认；未重打安装包、未发布。实现提交 `8e3c3652`。

本地构建：[TASK-20261028-006](../tasks/completed/2026-10/TASK-20261028-006-build-local-v2.0.1-beta.5-installer.md) 已产出 `v2.0.1-beta.5` 本地 Windows amd64 production 安装包（未签名、未打标签、未推送、未公开发布），含账号概览页 Bento 原位展开与底部切换 Dock；`task --force verify` exit 0（135 文件／826 项前端测试）、NSIS 打包、Windows 版本资源与发布资产校验通过。安装器 20,283,688 bytes，SHA256 `3f71ca546726f212945c0cc6aab772bbdb7a6a705a35ba57a969c209f6cf2a7e`，覆盖安装由用户执行。

新增：[TASK-20261028-005](../tasks/completed/2026-10/TASK-20261028-005-accounts-bento-expand-dock.md) 账号概览页 Bento 原位展开初版：卡片点击不再跳路由，顶部全宽详情与底部切换 Dock 使用原生 `getBoundingClientRect` + `Element.animate`（零新依赖），减少动画时直接切换，独立详情深链接保留。实现提交 `34953623`；初版飞行期间全内容淡化与 Dock 多行挤压由 TASK-20261028-007 继续修正。

新增：[TASK-20261028-003](../tasks/completed/2026-10/TASK-20261028-003-sidebar-sliding-nav-indicator.md) 侧栏九个导航项的选中态改为独立滑动药丸背景（450ms `cubic-bezier(0.22, 1, 0.36, 1)`，`z-index: 0` 不拦截点击、内容层 `relative z-10`，选中判定观察链接上的 `data-active`，字号缩放与侧栏收展重测，首次测量完成前不加过渡）。实现提交 `fc03fa98`。

已修复：[TASK-20261027-015](../tasks/completed/2026-10/TASK-20261027-015-reset-credits-http-display.md) 重置卡面板在此之前恒显示「官方暂未返回重置卡信息」——额度改走 `/backend-api/wham/usage` 后没有任何代码读取重置卡。官方 HTTP 客户端补上 `/rate-limit-reset-credits`（数量以 `availableCount` 为准，`credits:null` 只表示详情未知，缺失获得时间保持未知），界面读取与额度并行取得并合并，失败只记稳定码并保持未知，后台观察与调度不额外请求。`gofmt`／`go vet`／`staticcheck`／Go 全量包、前端 132 文件／811 项测试与 production 构建通过；真实账号上的接口字段仍待一次实机刷新确认。实现提交 `edc2edaa`。

源码修复完成：[TASK-20261027-003](../tasks/completed/2026-10/TASK-20261027-003-fix-passthrough-token-accounting.md) 已修复 HTTP 透明转发提前结束尝试导致的 Token 漏记，并统一透明响应记账失败的非截断策略。真实 SQLite／错误路径定向重复 10 次通过，干净副本完整 `task verify`（含 809 项前端测试及 Windows production 构建）通过；实现提交 `04e053c`。未回填历史数据、安装、重启或发布生产程序。

生产排查：[TASK-20261027-002](../tasks/completed/2026-10/TASK-20261027-002-production-missing-token-investigation.md) 已确认 Codex HTTP 透明转发提前结束尝试，导致上游已报告的 Token 在持久化时整笔回滚；隔离复现与候选顺序调整的相关包测试通过。**仅完成排查，尚未正式修复、部署或回填历史数据**。

GitHub 发布已完成：[TASK-20261026-005](../tasks/completed/2026-10/TASK-20261026-005-publish-v2-stable-github.md)／[TASK-20261026-006](../tasks/completed/2026-10/TASK-20261026-006-remove-signpath-dependency.md)。[v2.0.0](https://github.com/mibgb65-cloud/OmniProxy/releases/tag/v2.0.0) 已公开并成为 stable Latest；正式 [Actions 40366364069](https://github.com/mibgb65-cloud/OmniProxy/actions/runs/40366364069) 从标签重新构建、完整质量门、自签、pin／篡改／SHA256 及公开资产核验通过。项目私钥仅在维护者用户证书库与本项目 encrypted Secrets，Git 只有公开证书；未修改用户信任库，自签不等同于公开受信任 CA。历史 Release／标签保留，master 只修正签名文档。

收尾验证：[TASK-20261027-001](../tasks/completed/2026-10/TASK-20261027-001-quota-observer-test-barrier.md) 修复并发主分支 CI 的测试完成信号竞态，等待实际额度发布结束而非读取结束；重复 100 次及包测试通过。仅改测试，不移动 v2.0.0 标签或替换公开资产。

发布准备：[TASK-20261026-004](../tasks/completed/2026-10/TASK-20261026-004-prepare-v2-stable-release.md)。已修复原始评估 [TASK-20261026-003](../tasks/completed/2026-10/TASK-20261026-003-v2-release-readiness-review.md) 的旧数据目录保护与提权用户身份问题，并补齐原生中文目录传输。最终质量门、Windows production 打包、版本资源及 SHA256 通过；隔离用户级原生向导／改程序目录／静默覆盖升级／卸载保留数据验收通过。真实跨用户／机器级 UAC 与主客户端真实请求仍需发布前人工确认；修复已本地提交 `bc49edd`，未创建标签、推送或公开发布。

已完成：[TASK-20261026-001](../tasks/completed/2026-10/TASK-20261026-001-provider-outbound-proxy.md)，提供商出站代理：`proxy_settings` 单例 + `providers.proxy_mode` 三态（迁移 044），Core `internal/core/netproxy` 负责端点解析、mixed 端口协议探测与运行期纠偏、本机端口发现与按提供商分流的 Transport；11 个适配器、网关作用域、连通性探针、Codex 透明转发（HTTP/WebSocket）、额度与续期已接入；代理层故障使用独立错误码且不写账号冷却。见 `docs/product/NETWORK_PROXY.md` 与 ADR-025。

已归档：[TASK-20261022-004](../tasks/completed/2026-10/TASK-20261022-004-codex-compaction-river-token-usage.md)，River 本机输入／输出／缓存 Token 统计已实现，干净副本完整质量门／724 项前端测试及 Windows 构建通过；隔离原生窗口空白，视觉验收未完成。Codex 约 500k 提前压缩仍未复现，已排除简单的全局阈值遗漏，保留用户既有 1.05M／900k 设置，不宣称已修复或扩大上游能力。

## Current Version

**最新正式版：2.4.0** — 标签源码 `cf6cc102`，Windows 数字版本 `2.4.0.0`。公开自签安装器 21,499,256 bytes，SHA256 `3babedd715d5acb5e58a32c8ada542ac1d88a660fced6cc6573ef4e71faa8015`。

**历史已发布：2.2.2** — 2026-11-01 23:24:49（Asia/Singapore）公开 Windows amd64 正式版，曾取代 2.2.1 成为 stable Latest。标签源码 `077194e5`，Windows 数字版本 `2.2.2.0`。安装器 20,417,368 bytes，GitHub API SHA256 `e4c44bbf11077aa97d65f739ff505814840aee996ae69e115886b0303123e04c`；托管构建、自签、篡改拒绝、摘要复验及发布全部通过，见 [TASK-20261101-001](../tasks/completed/2026-11/TASK-20261101-001-codex-auto-compaction-capacity.md)。本轮按用户要求暂不进行真实客户端或覆盖安装验收。

**历史已发布：2.2.1** — 2026-10-31 21:25:03（Asia/Singapore）公开 Windows amd64 正式版，非草稿／非预发布，曾为 stable Latest，现由 2.2.2 取代。标签源码 `870c1344`，Windows 数字版本 `2.2.1.0`。内容为 2.2.0 之后的 6 项用户可见改动：仪表盘卡片自适应填充与空态体检清单（`c6c2f658`）、账号页提供商切换栏固定与滚动锁定（`ab47f044`／`902cc49c`）、重置卡可用性判定统一（`7a53b872`）、展开面板卡片列宽封顶（`6c934061`）、账号 Token 用量改终身累计并新增迁移 045（`c2c538b4`）。公开安装器 20,406,184 bytes，SHA256 `b94f311eb8c12a4ad92f21fd8076dc454470e865fb6e01bb743bfbf4574040ad`；签名 pin、版本资源、更新发现与下载摘要已核验，实机覆盖安装与迁移 045 首次执行待独立验收，见 [TASK-20261031-005](../tasks/completed/2026-10/TASK-20261031-005-release-v2.2.1.md)。

**历史本地构建（未发布，已被 2.2.1 取代）：2.2.1-beta.5** — 2026-10-31 本地 Windows amd64 production 安装包，账号 Token 用量改为该身份的终身累计（TASK-20261031-004／TASK-20261031-003，`c2c538b4`）：迁移 045 新建 `usage_accounts`，与 `usage_totals`／`usage_buckets`／`usage_provider_models` 同事务按差值累计，建表时从每日桶回填历史，明细淘汰／账号删除／重启都不再让卡片变小。完整质量门（146 文件／890 项前端测试、51 个 Go 包）、Windows 版本资源与发布资产校验通过；安装器 20,366,155 bytes，SHA256 `10d3c0664ca7424c6bef4b1a77f5c27ca5f94e1383567eafbc5bafb7f433ef38`，Windows 数字版本 `2.2.1.0`。其变更已纳入本次 2.2.1 正式版。

**历史本地构建（未发布，已被 beta.5 取代）：2.2.1-beta.4** — 2026-10-31 本地 Windows amd64 production 安装包，修正账号页展开面板的账号卡片宽度（TASK-20261031-002／TASK-20261031-001，`6c934061`）：恢复单卡 28rem 封顶并按可用宽度自动增列，全屏下每行多列、卡片内部不再被摊平。安装器 20,357,883 bytes，SHA256 `85727445caac9adb51d2e2636c42819006d7d5670eada16f9eb9384b4c435475`，记录见 [TASK-20261031-002](../tasks/completed/2026-10/TASK-20261031-002-build-local-v2.2.1-beta.4-installer.md)。

**历史本地构建（未发布，已被 beta.4 取代）：2.2.1-beta.3** — 2026-10-30 本地 Windows amd64 production 安装包，修正重置卡「使用这张卡」按钮不可用（TASK-20261030-006）。安装器 20,356,443 bytes，SHA256 `5ba8696e9490ab5c57fab45fe79e3bb6a461081e9ea3bf4e7fc80a4f4ff95553`，记录见 [TASK-20261030-006](../tasks/completed/2026-10/TASK-20261030-006-reset-credit-usability.md)。

**历史本地构建（未发布，已被 beta.3 取代）：2.2.1-beta.2** — 2026-10-30 本地 Windows amd64 production 安装包，相对 `2.2.1-beta.1` 修正账号页展开态滚动归属（TASK-20261030-005）：外层页面滚动区锁定为 `overflow-y: clip` 并归零偏移、覆盖层 `overflow: clip`、Dock 行改用 `data-has-dock`，页面不可滚动、只有详情区滚动。完整质量门（145 文件／885 项前端测试）、Windows 版本资源与发布资产校验通过；安装器 20,354,025 bytes，SHA256 `0d2ad9a56c2edfc44ec6ee1314ef315bc72732e41d8c8b71d1935c031b3d866f`，Windows 数字版本 `2.2.1.0`。未签名、未自动安装、未打标签、未推送或公开发布，供用户本地覆盖更新，记录见 [TASK-20261030-005](../tasks/completed/2026-10/TASK-20261030-005-accounts-dock-pinned-scroll-area.md)。

**历史本地构建（未发布，已被 beta.2 取代）：2.2.1-beta.1** — 2026-10-30 本地 Windows amd64 production 安装包，相对公开 `2.2.0` 的用户可见改动为仪表盘右侧卡片自适应填充（`c6c2f658`）与账号页提供商切换栏固定／详情独立滚动（`ab47f044`）。完整质量门（145 文件／884 项前端测试）、Windows 版本资源与发布资产校验通过；安装器 20,352,203 bytes，SHA256 `8f14e3281b5984927ee9c2c251d5eb5d1294b2e29391f902f6970608dfa54cd1`，Windows 数字版本 `2.2.1.0`。未签名、未自动安装、未打标签、未推送或公开发布，供用户本地覆盖更新，记录见 [TASK-20261030-004](../tasks/completed/2026-10/TASK-20261030-004-build-local-v2.2.1-beta.1-installer.md)。

**历史已发布：2.2.0** — 2026-10-30 14:10:34（Asia/Singapore）公开 Windows amd64 正式版，非草稿／非预发布，曾为 stable Latest，现由 2.2.1 取代。标签源码 `fe4509528e027cea1693043a59102bdae0623c5f`，Windows 数字版本 `2.2.0.0`。包含更新完成提示、发布说明 Markdown 排版和弹窗／浮层进出过渡，无新增数据库迁移或依赖。签名安装器及摘要、原生版本资源、内嵌证书 pin 已核验；详细网络和人工验收边界见 [TASK-20261030-001](../tasks/completed/2026-10/TASK-20261030-001-release-v2.2.0.md)。

**历史已发布：2.1.0** — 2026-10-29 00:03:34（Asia/Singapore）公开 Windows amd64 正式版，非草稿／非预发布，曾为 stable Latest，现由 2.2.0 取代。标签源码 `4cf789542dfe805dcf31cd0eb42d98233372a223`，Windows 数字版本 `2.1.0.0`。安装器 20,362,016 bytes，SHA256 `8c11a064c3e69726ba71c9d3c72804a7c313ed7cc8f3aa3d452a2f55c9dda8ca`。包含 v2.0.0 之后的网关端口管理与自动避让、新模型、账号交互及记账／额度修复；无新增数据库迁移或依赖。正式／Beta 更新渠道、公开下载、摘要及内嵌证书 pin 已核验，自签仍可能提示未知发布者，实机覆盖安装和客户端联调仍需独立验收。

**历史本地构建（未发布，已被 2.2.0 取代）：2.1.1-beta.5** — 2026-10-29 本地 Windows amd64 production 安装包，相对公开 `2.1.0` 的用户可见改动为全部弹窗与浮层的进出过渡（`a226264d`）、「更新完成」提示（`84e3b785`）、升级浮窗三段式布局与发布说明 Markdown 渲染（`cd67d25b`）、设置页「当前版本更新日志」改用同一渲染（`ae97d7b8`）。完整质量门（145 文件／880 项前端测试）、Windows 版本资源与发布资产校验通过；安装器 20,343,683 bytes，SHA256 `96df05939fe238f8c386d3d07969a07a1b9a3bfd6a7703b05fd8ca1f2376dfa4`。未签名、未自动安装、未打标签、未推送或公开发布，供用户本地覆盖更新，记录见 [TASK-20261029-009](../tasks/completed/2026-10/TASK-20261029-009-build-local-v2.1.1-beta.5-installer.md)。

**历史本地构建（未发布，已被 beta.5 取代）：2.1.1-beta.4** — 2026-10-29 本地 Windows amd64 production 安装包，相对公开 `2.1.0` 的用户可见改动为「更新完成」提示（`84e3b785`）、弹窗淡入淡出（`7d4ff154`）、升级浮窗三段式布局与发布说明 Markdown 渲染（`cd67d25b`）、设置页「当前版本更新日志」改用同一渲染（`ae97d7b8`）。完整质量门（145 文件／880 项前端测试）、Windows 版本资源与发布资产校验通过；安装器 20,341,751 bytes，SHA256 `c5078af748d3b7dc47bb86297441075af610f1314a9c4707012ec6f67f6e0a93`。未签名、未自动安装、未打标签、未推送或公开发布，供用户本地覆盖更新，记录见 [TASK-20261029-007](../tasks/completed/2026-10/TASK-20261029-007-build-local-v2.1.1-beta.4-installer.md)。

**历史本地构建（未发布，已被 beta.4 取代）：2.1.1-beta.3** — 2026-10-29 本地 Windows amd64 production 安装包，内容为「更新完成」提示与既有的浮窗／设置页 Markdown 渲染；完整质量门（145 文件／880 项前端测试）、Windows 版本资源与发布资产校验通过；安装器 20,340,868 bytes，SHA256 `6f9068194a06b2fddab3292b3a95a7bd45fd2a2fd9ef1e7ee0ca4ec7509e35fe`，记录见 [TASK-20261029-005](../tasks/completed/2026-10/TASK-20261029-005-update-completed-notice.md)。因不含弹窗退出动画，未交付安装，由 `beta.4` 取代。

**历史本地构建（未发布，已被 beta.3 取代）：2.1.1-beta.2** — 2026-10-29 本地 Windows amd64 production 安装包，包含升级浮窗三段式布局与浮窗／设置页共用的发布说明 Markdown 渲染；完整质量门（143 文件／873 项前端测试）、Windows 版本资源与发布资产校验通过；安装器 20,332,270 bytes，SHA256 `2067937c9f62899870fe875287bc3db88c17242a25011b118d260aab3332a07f`，记录见 [TASK-20261029-004](../tasks/completed/2026-10/TASK-20261029-004-build-local-v2.1.1-beta.2-installer.md)。

**历史本地构建（未发布，已被 beta.2 取代）：2.1.1-beta.1** — 2026-10-29 本地 Windows amd64 production 安装包，相对公开 `2.1.0` 的唯一用户可见改动为升级浮窗三段式布局与发布说明 Markdown 渲染（TASK-20261029-001，`cd67d25b`）。完整质量门（142 文件／869 项前端测试）、Windows 版本资源与发布资产校验通过；安装器 20,332,085 bytes，SHA256 `b029b3742df30bd6d253738891a5e9ff6bb5abdf8a8bdd82293d5e4f80a53a5c`。未交付使用，由 `v2.1.1-beta.2` 取代（缺少设置页日志修复），记录见 [TASK-20261029-002](../tasks/completed/2026-10/TASK-20261029-002-build-local-v2.1.1-beta.1-installer.md)。

**历史已发布：2.0.0** — 2026-10-27（Asia/Singapore）公开 Windows amd64 正式版，非草稿／非预发布，曾为 stable Latest，现由 2.1.0 取代。标签源码 `c9c48b4a31988a6cc3fa2f4b1d423e61bd10f71b`；Actions 完整质量门 132 文件／809 项前端测试及 Windows 构建通过。安装器 20,286,400 bytes，SHA256 `d43abd28773a192b46139a68dac6411543f146781dedb22b0da3e3f285a0e6a1`，实际下载及内嵌自签证书 pin 核验通过。公开 Beta.5 及更早版本会按需执行既有 035–044，升级前备份；自签仍可能触发 SmartScreen／未知发布者提示，不代表公开受信任 CA。安装器只分发公开证书、不导入用户信任库。


**历史本地构建（未发布）：2.0.1-beta.7** — 2026-10-28 本地 Windows amd64 production 安装包，相对 Beta.6 包含账号 Dock 越界与遮挡修复（TASK-20261028-010，`970990e0`）。完整质量门（139 文件／851 项前端测试）、Windows 版本资源与发布资产校验通过；数字版本仍为 `2.0.1.0`；安装器 20,318,085 bytes，SHA256 `515bff6d371f4a84ea8742af32998c51d36c3ebfef42860b9f8f0478a65d4664`。未签名、未自动安装、未推送或公开发布；其变更纳入本次 2.1.0 正式版。

**本地构建（未发布，已被 beta.7 取代）：2.0.1-beta.6** — 相对 Beta.5 包含本地网关端口可配置与冲突自动避让（TASK-20261028-008，`4f09490a`）；安装器 20,315,659 bytes，SHA256 `3fee16a3f6d79358c4a1bfdd9da662455b527de435d224a97fe58fa686eb7aa3`，记录见 [TASK-20261028-009](../tasks/completed/2026-10/TASK-20261028-009-build-local-v2.0.1-beta.6-installer.md)。

**本地构建（未发布，已被 beta.6 取代）：2.0.1-beta.5** — 相对 2.0.1-beta.4 含一项用户可见改动：账号概览页 Bento 原位展开与底部切换 Dock（TASK-20261028-005，`34953623`）；安装器 20,283,688 bytes，SHA256 `3f71ca546726f212945c0cc6aab772bbdb7a6a705a35ba57a969c209f6cf2a7e`，记录见 [TASK-20261028-006](../tasks/completed/2026-10/TASK-20261028-006-build-local-v2.0.1-beta.5-installer.md)。

**本地构建（未发布，已被 beta.5 取代）：2.0.1-beta.4** — 相对 2.0.1-beta.3 含一项用户可见改动：侧栏导航选中态滑动药丸背景（TASK-20261028-003，`fc03fa98`）；安装器 20,280,078 bytes，SHA256 `08788bb9851a3a589164d6ffa6a3c09c4a42f3522667c6219ad9df2e531a2dd9`，记录见 [TASK-20261028-004](../tasks/completed/2026-10/TASK-20261028-004-build-local-v2.0.1-beta.4-installer.md)。

**本地构建（未发布，已被 beta.4 取代）：2.0.1-beta.3** — 相对 2.0.1-beta.2 含一项用户可见改动：主题切换圆形扩散过渡（TASK-20261028-001，`63c8e3df`）；安装器 20,278,174 bytes，SHA256 `b167f19b5017754b3ec8e9e45b0614ef2033ec15f657d47b5aae7f8dbe972a9c`，记录见 [TASK-20261028-002](../tasks/completed/2026-10/TASK-20261028-002-build-local-v2.0.1-beta.3-installer.md)。

**本地构建（未发布，已被 beta.3 取代）：2.0.1-beta.2** — 相对 2.0.1-beta.1 含三项用户可见改动：重置卡信息恢复读取（TASK-20261027-015，`edc2edaa`）、请求列表横向滚动条改为统一细滑块（TASK-20261027-013）、请求页改为表格内部滚动（TASK-20261027-014）；安装器 20,275,456 bytes，SHA256 `9ebea510011723c6def363fca1062b4b535fc3fb7006113f0bb83f199ce3b15a`，记录见 [TASK-20261027-016](../tasks/completed/2026-10/TASK-20261027-016-build-local-v2.0.1-beta.2-installer.md)。

**本地构建（未发布，已被 beta.2 取代）：2.0.1-beta.1** — 相对 2.0.0 含 HTTP 透明转发 Token 用量的尝试生命周期修复（TASK-20261027-003）、OpenAI 预设对齐官方 Featured models 且 River 预设增至六款（TASK-20261027-011）；安装器 20,260,640 bytes，SHA256 `bbca554220f277ee6bf4d2e4eae747582a20a523da0d18bc5de5ad3aee7dc11c`。

## In Progress

当前无正在实现的任务。`docs/tasks/active/` 有两条已登记、尚未开始的任务：

- [TASK-20261112-003](../tasks/active/TASK-20261112-003-gemini-cli-subscription-channel.md)
  （Planned）新增 Gemini CLI 订阅通道（Code Assist Standard / Enterprise），复用
  TASK-20261112-002 的传输层与错误语义，但按原文发送 system prompt。
- [TASK-20261112-005](../tasks/active/TASK-20261112-005-google-subscription-chat-clients-parity.md)
  （Planned）Google 订阅覆盖 DSH 等非 Claude/Codex 客户端：先做 DSH 真机验证，再按错误码
  定点补 Chat 推理档位（`reasoning_effort` 当前 400）、目录档位声明、实测拒绝行与客户端矩阵。
  协议与目录层面已确认可连通（10 个 Chat 客户端 + Claude 两入口 + Codex）。

已撤销：[TASK-20261027-008](../tasks/completed/2026-10/TASK-20261027-008-v2.1.0-development-baseline.md)（`2.1.0`）
与 [TASK-20261027-009](../tasks/completed/2026-10/TASK-20261027-009-version-baseline-2.0.1.md)（`2.0.1`）
两条版本基线记录改为 Cancelled，见
[TASK-20261027-010](../tasks/completed/2026-10/TASK-20261027-010-revert-version-baseline.md)：
上述记录撤销时用户尚未决定发布，版本源曾退回 `2.0.0`。本轮用户已明确选择 `2.1.0`，
以 TASK-20261028-012 为本次发布依据，不改变历史 Cancelled 结论。

`docs/tasks/active/` 在本轮之前已清空并归档：所有创建于 v2.0.0（2026-10-27 发布）之前的
任务记录均已完成归档，见
[TASK-20261027-007](../tasks/completed/2026-10/TASK-20261027-007-archive-pre-v2-tasks.md)。
归档的 34 项最终全部标记 Completed（其中 Atria 规划草稿与既有实现记录同 ID，按用户要求
一并标记 Completed 并注明其不承载独立交付）。

### Post-release Follow-ups（v2.0.0 交付后待人工验收）

以下 8 类事项来自 v2.0.0 归档时「已交付但未由人工验收」与「已知未修复」两部分，
按验收 → 修复 → 复验推进；它们不是某个已定版本的范围，等用户确定版本后再排期：


- **Codex 实机**：CLI／Desktop 在 `/codex/v1` 下的登录身份、长会话（16 MiB 上限）、模型目录与
  Ultra 档位菜单，WebSocket 断线重连与「Codex WebSocket」开关的实际效果
  （[TASK-20261024-001](../tasks/completed/2026-10/TASK-20261024-001-fixed-agent-entry-prefixes.md)、
  [007](../tasks/completed/2026-10/TASK-20261024-007-codex-websocket-reauth-and-ultra-effort.md)、
  [015](../tasks/completed/2026-10/TASK-20261024-015-codex-passthrough-outcome-and-runtime-labels.md)）。
- **Codex Desktop 额度拦截**：待授权正常续期后，验收「客户端登录账号耗尽、网关另有可用账号」时的
  真实发送与原聊天续接
  （[TASK-20261020-008](../tasks/completed/2026-10/TASK-20261020-008-gateway-startup-quota-content-compatibility.md)）。
- **Gemini Desktop**：完整默认工具请求仍遇 429，跨登录身份对照未完成，不作为已修复
  （[TASK-20261021-006](../tasks/completed/2026-10/TASK-20261021-006-reproduce-gemini-desktop-rejection.md)）。
- **Codex 约 500k 提前压缩**：未复现、根因未定位，不宣称已修复
  （[TASK-20261022-004](../tasks/completed/2026-10/TASK-20261022-004-codex-compaction-river-token-usage.md)）。
- **原生窗口视觉**：请求页缓存／成本／速度四项指标与横向细滑块、请求页表格内部滚动、仪表盘调用趋势与自绘滚动条、
  存储占用拆分、用量页滚动条与本地 Agent 分组「一键配置」
  （[TASK-20261023-014](../tasks/completed/2026-10/TASK-20261023-014-request-page-cache-cost-speed.md)、
  [TASK-20261027-013](../tasks/completed/2026-10/TASK-20261027-013-request-table-horizontal-scrollbar.md)、
  [TASK-20261027-014](../tasks/completed/2026-10/TASK-20261027-014-requests-view-internal-scroll.md)、
  [016](../tasks/completed/2026-10/TASK-20261023-016-dashboard-trend-ui-and-scrollbar.md)、
  [017](../tasks/completed/2026-10/TASK-20261023-017-storage-breakdown-and-update-leftovers.md)、
  [TASK-20261022-006](../tasks/completed/2026-10/TASK-20261022-006-agent-usage-scrollbar-and-group-one-click-config.md)）。
- **推理档位实机表现**：Claude／Harness／Claude Desktop 的 Effort 控件与滑杆、按模型固定档位后
  上游是否真按最高档推理
  （[TASK-20261023-001](../tasks/completed/2026-10/TASK-20261023-001-claude-effort-single-model-picker.md)、
  [007](../tasks/completed/2026-10/TASK-20261023-007-claude-harness-reasoning-effort.md)、
  [011](../tasks/completed/2026-10/TASK-20261023-011-claude-desktop-effort-entry.md)、
  [012](../tasks/completed/2026-10/TASK-20261023-012-model-effort-pin.md)）。
- **安装器**：Beta.21–36 未做真实覆盖安装验收，已被 v2.0.0 取代；v2.0.0 的跨用户／机器级 UAC
  提权安装与主客户端真实请求仍需人工确认
  （[TASK-20261026-004](../tasks/completed/2026-10/TASK-20261026-004-prepare-v2-stable-release.md)）。
- **发布后修复待部署**：透明转发 Token 漏记已在源码修复（`04e053c`），历史数据未回填、生产程序
  未替换（[TASK-20261027-003](../tasks/completed/2026-10/TASK-20261027-003-fix-passthrough-token-accounting.md)）。

## Recently Completed

- [TASK-20261110-004](../tasks/completed/2026-11/TASK-20261110-004-build-local-v2.2.3-beta.6.md)：`v2.2.3-beta.6` 本地 Windows amd64 生产安装包已构建并通过版本映射、NSIS 打包、原生版本资源与发布资产校验（20,599,143 bytes，SHA256 `e691d8ca…73ca5`）；内容为三页手动刷新按钮移除与日志页脚固定行高，未签名、未安装、未推送或发布，等待用户从托盘退出后本地覆盖更新。

- [TASK-20261110-003](../tasks/completed/2026-11/TASK-20261110-003-remove-manual-refresh-and-stabilize-log-footer.md)：移除仪表盘、用量页与请求页的手动刷新按钮，保留事件与 5 秒轮询自动更新；日志页脚「回到最新」按钮与「自动跟随最新」提示共用固定 32px 行高，切换不再引起页面跳动。限 4 worker 的全量前端测试 146 文件／893 项、Go 测试与 `task build` 通过，实现提交 `d383ccc7`。

- [TASK-20261109-005](../tasks/completed/2026-11/TASK-20261109-005-build-local-v2.2.3-beta.4.md)：`v2.2.3-beta.4` 本地 Windows amd64 生产安装包已构建并通过版本映射、NSIS 打包、原生版本资源与发布资产校验（20,594,633 bytes，SHA256 `367a8d42…bce4f7`）；内容为推理等级记录与展示（迁移 046），未签名、未安装、未推送或发布，等待用户从托盘退出后本地覆盖更新。

- [TASK-20261109-004](../tasks/completed/2026-11/TASK-20261109-004-request-reasoning-effort.md)：请求明细新增并展示推理等级（迁移 046 `reasoning_effort`）。Messages／Responses／Chat 三种协议字段在请求时旁路提取，Codex 透明转发（HTTP 与 WebSocket 逐轮）同样覆盖，以路由改写后的实际档位为准；未指定、历史记录与不可解析正文显示「—」。`go test . ./internal/...`（51 包）、`go vet`、`staticcheck`、前端 typecheck／lint、892 项前端测试（限 4 worker）与生产构建通过；实现提交 `e8dfc47e`，原生窗口观感待用户实机确认。

- [TASK-20261109-003](../tasks/completed/2026-11/TASK-20261109-003-build-local-v2.2.3-beta.3.md)：`v2.2.3-beta.3` 本地 Windows amd64 生产安装包已构建并通过版本映射、NSIS 打包、原生版本资源与发布资产校验（20,587,976 bytes，SHA256 `49a28d0d…e84169b`）；未签名、未安装、未推送或发布，等待用户托管退出后本地覆盖更新。

- [TASK-20261109-002](../tasks/completed/2026-11/TASK-20261109-002-openai-api-key-codex-plan.md)：OpenAI 按量 API Key 已接入 Codex——`/codex/v1` 按账号切换到 `api.openai.com/v1`，普通 `/v1` 同步支持，模型目录与路由资格补齐；Codex 身份和客户端配置不变，订阅与按量分池；余额展示未做，等待用户实机验证。实现提交 `eb2095dd`。

- [TASK-20261101-001](../tasks/completed/2026-11/TASK-20261101-001-codex-auto-compaction-capacity.md)：修复 Codex 订阅目录默认容量与自动压缩触发依据，完成离线回归和质量门，正式发布 `2.2.2`。

- [TASK-20261031-005](../tasks/completed/2026-10/TASK-20261031-005-release-v2.2.1.md)：`v2.2.1` 正式版已公开发布并成为 stable Latest（2026-10-31 21:25:03 Asia/Singapore）。标签源码 `870c1344`，main CI 与 Release 的 build／sign／publish 全部成功；公开安装器 20,406,184 bytes、SHA256 `b94f311e…40ad` 与侧车摘要、API digest 及实际下载一致，签名 pin 匹配仓库公开证书；正式／Beta 渠道发现、资产选择、下载与摘要复验通过。未自动安装或修改用户数据。

- [TASK-20261031-004](../tasks/completed/2026-10/TASK-20261031-004-build-local-v2.2.1-beta.5-installer.md)：`v2.2.1-beta.5` 本地 production 安装包已构建并通过完整质量门（146 文件／890 项前端测试、51 个 Go 包）、NSIS 打包、Windows 版本资源与发布资产校验（20,366,155 bytes，SHA256 `10d3c066…ef38`）；内容为账号 Token 用量改为终身累计（迁移 045），未签名、未安装、未推送或发布，等待用户本地覆盖更新。

- [TASK-20261031-003](../tasks/completed/2026-10/TASK-20261031-003-account-lifetime-token-usage.md)：账号卡片／配额页的「Token 用量」改为记账身份的终身累计——迁移 045 新建 `usage_accounts` 并回填每日桶历史，明细淘汰、账号删除、重启都不再让数值变小，同一账号在卡片与「用量」页口径统一（`rv_1jfif` 749,404,763 → 1,798,841,626）；新增 4 项回归测试，`task verify` exit 0。实现提交 `c2c538b4`。

- [TASK-20261031-002](../tasks/completed/2026-10/TASK-20261031-002-build-local-v2.2.1-beta.4-installer.md)：`v2.2.1-beta.4` 本地 production 安装包已构建并通过完整质量门（146 文件／890 项前端测试）、NSIS 打包、Windows 版本资源与发布资产校验（20,357,883 bytes，SHA256 `85727445…5475`）；内容为账号页展开面板卡片列宽修复，未签名、未安装、未推送或发布，等待用户本地覆盖更新。

- [TASK-20261031-001](../tasks/completed/2026-10/TASK-20261031-001-bento-panel-card-grid-width.md)：账号页原位展开面板的账号卡片宽度失控——`bento-accounts.css` 用 `repeat(2, minmax(0, 1fr))` 覆盖了详情页既有的封顶列宽，2560×1392 全屏时单卡被拉到约 1075px、卡片内部信息被摊平；改为沿用 `auto-fill` + `clamp(20rem, (100% - gap) / 2, 28rem)` 并只覆盖间距，宽屏只增列不增宽（同一容器修复前 2 列 × ≈1075px → 现在 4 列 × 448px），补 3 项 CSS 断言测试；`task verify` exit 0（146 文件／890 项前端测试、Windows production 构建），原生 WebView2 观感待用户实机确认，运行中的安装版需重新构建。

- [TASK-20261030-006](../tasks/completed/2026-10/TASK-20261030-006-reset-credit-usability.md)：重置卡「使用这张卡」按钮变灰——徽标只看官方状态、按钮还要求 `reset_type` 字面量相等，口径分叉导致「写着可使用、按钮是灰的」；改为共用归一判定（`codexRateLimits`／`codex_rate_limits`／`rateLimits` 均可用），后端前置检查同步放宽，刷新按钮读取期间保持可用。含 `v2.2.1-beta.3` 本地安装包（20,356,443 bytes，SHA256 `5ba8696e…5553`），`task verify` exit 0（145 文件／887 项前端测试）。

- [TASK-20261030-005](../tasks/completed/2026-10/TASK-20261030-005-accounts-dock-pinned-scroll-area.md)：账号页展开态「切换提供商」栏不再随页面滚动上移——外层滚动区锁定为 `overflow-y: clip` 并在展开时归零偏移，覆盖层 `overflow: clip`，Dock 行改用显式 `data-has-dock`；注入 660px 残留溢出的隔离 Chromium 核对下页面不可滚动、Dock 坐标不变、详情区正常滚动。含 `v2.2.1-beta.2` 本地安装包（20,354,025 bytes，SHA256 `0d2ad9a5…866f`），`task verify` exit 0（145 文件／885 项前端测试）。

- [TASK-20261030-004](../tasks/completed/2026-10/TASK-20261030-004-build-local-v2.2.1-beta.1-installer.md)：`v2.2.1-beta.1` 本地 production 安装包已构建并通过完整质量门（145 文件／884 项前端测试）、NSIS 打包、Windows 版本资源与发布资产校验（20,352,203 bytes，SHA256 `8f14e328…4cd1`）；内容为仪表盘卡片自适应填充与账号页切换栏修复，未签名、未安装、未推送或发布，等待用户本地覆盖更新。

- [TASK-20261030-003](../tasks/completed/2026-10/TASK-20261030-003-dashboard-cards-adaptive-fill.md)：仪表盘右侧卡片自适应填充——两行网格改为拉伸对齐并在 `2xl` 收窄比例，待处理问题空态换成三行体检清单（与问题列表共用过滤口径），资源概况新增健康分布条与按供应商状态点阵，调用趋势绘图高度改为断点变量。`task verify` exit 0（145 文件／884 项前端测试、Windows production 构建），隔离 Chromium 2560×1392／1440×900 截图核对通过。实现提交 `c6c2f658`。

- [TASK-20261030-001](../tasks/completed/2026-10/TASK-20261030-001-release-v2.2.0.md)：v2.2.0 正式发布，main CI 与 Release 均成功，公开安装器自签、摘要、版本资源和证书 pin 核验通过。默认网络下载仍有失败，临时 HTTP/1.1 复核成功，未自动安装或修改用户设置。

- [TASK-20261029-009](../tasks/completed/2026-10/TASK-20261029-009-build-local-v2.1.1-beta.5-installer.md)：`v2.1.1-beta.5` 本地 production 安装包已构建并通过完整质量门（145 文件／880 项前端测试）、NSIS 打包、Windows 版本资源与发布资产校验（20,343,683 bytes，SHA256 `96df0593…dfa4`）；内容为全部弹窗／浮层过渡与「更新完成」提示，未签名、未安装、未推送或发布，等待用户本地覆盖更新。

- [TASK-20261029-008](../tasks/completed/2026-10/TASK-20261029-008-unify-overlay-motion.md)：12 个弹窗与 5 个浮层统一为 150ms 淡入淡出 + 轻微缩放，全局提示补上退出过渡；条件挂载全部常驻，新增 `useLastValue` / `useOpenGeneration`，`ProviderPriorityEditor`／`ProxySettingsDialog` 改为受控 `open`。`task verify` exit 0（145 文件／880 项前端测试），审计脚本确认无「进入有、退出无」。实现提交 `a226264d`。


- [TASK-20261029-007](../tasks/completed/2026-10/TASK-20261029-007-build-local-v2.1.1-beta.4-installer.md)：`v2.1.1-beta.4` 本地 production 安装包已构建并通过完整质量门（145 文件／880 项前端测试）、NSIS 打包、Windows 版本资源与发布资产校验（20,341,751 bytes，SHA256 `c5078af7…0a93`）；内容为「更新完成」提示与弹窗淡入淡出，未签名、未安装、未推送或发布，等待用户本地覆盖更新。

- [TASK-20261029-006](../tasks/completed/2026-10/TASK-20261029-006-settings-dialog-exit-animation.md)：设置窗口关闭不再瞬间消失——内容常驻 Portal 由 Radix Presence 控制卸载，遮罩与窗口补上 150ms 淡入淡出 + `.95` 缩放（`motion-safe`），升级浮窗与「更新完成」浮窗同步补齐退出动画；既有焦点、草稿与按需加载测试全部维持，`task verify` exit 0（145 文件／880 项前端测试）。实现提交 `7d4ff154`。

- [TASK-20261029-005](../tasks/completed/2026-10/TASK-20261029-005-update-completed-notice.md)：升级并重启后自动弹出一次「更新完成」浮窗，说明「升级前版本 → 当前版本」并按 Markdown 列出本版新增内容；正文取构建内置的发布说明，确认后写入 `noticeSeen` 回执，同一版本只提示一次。含 `v2.1.1-beta.3` 本地 production 构建（20,340,868 bytes，SHA256 `6f906819…35fe`）；`task verify` exit 0（145 文件／880 项前端测试），未签名、未安装、未推送或发布。实现提交 `84e3b785`。

- [TASK-20261029-004](../tasks/completed/2026-10/TASK-20261029-004-build-local-v2.1.1-beta.2-installer.md)：`v2.1.1-beta.2` 本地 production 安装包已构建并通过完整质量门（143 文件／873 项前端测试）、NSIS 打包、Windows 版本资源与发布资产校验（20,332,270 bytes，SHA256 `2067937c…a07f`）；内容为升级浮窗布局与浮窗／设置页共用的发布说明 Markdown 渲染，未签名、未安装、未推送或发布，已由 `v2.1.1-beta.3` 取代。

- [TASK-20261029-003](../tasks/completed/2026-10/TASK-20261029-003-settings-changelog-markdown.md)：设置页「当前版本更新日志」改用与升级浮窗共用的 `Markdown` 组件渲染，去掉重复顶部标题，保留区域语义、版本代码样式与加载／失败／未知版本状态；链接限制为 `http(s)` 与根相对路径，HTML 与远端图片不进入 DOM。新增 3 项卡片测试与 3 项 `withoutTopHeading` 测试，`task verify` exit 0（143 文件／873 项前端测试）。实现提交 `ae97d7b8`。

- [TASK-20261029-002](../tasks/completed/2026-10/TASK-20261029-002-build-local-v2.1.1-beta.1-installer.md)：`v2.1.1-beta.1` 本地 production 安装包已构建并通过完整质量门（142 文件／869 项前端测试）、NSIS 打包、Windows 版本资源与发布资产校验（20,332,085 bytes，SHA256 `b029b374…a5c`）；内容为升级浮窗布局与发布说明 Markdown 渲染，未签名、未安装、未推送或发布；不含设置页修复，已由 `v2.1.1-beta.2` 取代。

- [TASK-20261029-001](../tasks/completed/2026-10/TASK-20261029-001-update-dialog-layout-and-markdown.md)：升级浮窗重排为固定标题栏／滚动正文／固定操作区，版本摘要按「当前版本 → 可升级版本」分区并附发布时间、包大小与发布页入口；新增零依赖 Markdown 解析与渲染（标题、段落、粗体／斜体、行内代码、链接、有序／无序及嵌套列表、引用、代码块、分隔线），HTML 与 `javascript:` 链接只作纯文本、远端图片只保留替代文字。`task verify` exit 0（142 文件／869 项前端测试、Windows production 构建），隔离 Chromium 四态与 900×560 窄窗截图核对通过；未打包或发布。实现提交 `cd67d25b`。

- [TASK-20261028-012](../tasks/completed/2026-10/TASK-20261028-012-release-v2.1.0.md)：`v2.1.0` 已公开为正式 Latest；源码 `4cf78954`，main CI `40719270841`／Release `40719321092` 成功，托管构建、自签、证书 pin、篡改拒绝和公开下载／更新渠道核验通过。安装器 20,362,016 bytes，SHA256 `8c11a064c3e69726ba71c9d3c72804a7c313ed7cc8f3aa3d452a2f55c9dda8ca`；未安装或修改用户数据。

- [TASK-20261028-011](../tasks/completed/2026-10/TASK-20261028-011-build-local-v2.0.1-beta.7-installer.md)：`v2.0.1-beta.7` 本地 Windows production 安装包已构建并通过完整质量门（139 文件／851 项前端测试）、原生版本资源与 SHA256 校验；包含 Dock 越界与遮挡修复，20,318,085 bytes，未签名、未安装、未推送或发布。构建记录提交 `13dc37e8`。

- [TASK-20261028-010](../tasks/completed/2026-10/TASK-20261028-010-fix-provider-dock-layout.md)：修复账号切换副本侵入侧栏和压住 Dock，保留 600ms 动画与键盘/横向切换；完整质量门及隔离浏览器九组检查通过，新 Windows 可执行文件已生成，未重新打包或安装。实现提交 `970990e0`。

- [TASK-20261028-009](../tasks/completed/2026-10/TASK-20261028-009-build-local-v2.0.1-beta.6-installer.md)：`v2.0.1-beta.6` 本地 production 安装包已构建并通过完整质量门（139 文件／849 项前端测试）、Windows 版本资源、SHA256 与资产校验（20,315,659 bytes，SHA256 `3fee16a3…7aa3`）；版本源统一为 `2.0.1-beta.6`／`2.0.1.0`／NSIS `2.0.1`，内容为本地网关端口可配置与端口冲突自动避让；未签名、未自动安装、未打标签、未推送或发布，等待用户本地覆盖安装。

- [TASK-20261028-006](../tasks/completed/2026-10/TASK-20261028-006-build-local-v2.0.1-beta.5-installer.md)：`v2.0.1-beta.5` 本地 production 安装包已构建并通过完整质量门（135 文件／826 项前端测试）、Windows 版本资源、SHA256 与资产校验（20,283,688 bytes，SHA256 `3f71ca54…2a7e`）；版本源统一为 `2.0.1-beta.5`／`2.0.1.0`／NSIS `2.0.1`，内容为账号概览页 Bento 原位展开与底部切换 Dock；未签名、未自动安装、未打标签、未推送或发布，等待用户本地覆盖安装。

- [TASK-20261028-005](../tasks/completed/2026-10/TASK-20261028-005-accounts-bento-expand-dock.md)：账号概览页改为 Bento 原位展开——点击提供商卡片不再跳路由，该卡片在网格顶部横跨整行展开账号／额度详情（复用 `ProviderAccountsView` 的 `embedded` 模式），其余提供商以 600ms `cubic-bezier(0.22, 1, 0.36, 1)` 的 FLIP 压缩成底部切换 Dock，点 Dock 无缝切换、面板内「返回账号」收起回卡片墙；FLIP 用原生 `getBoundingClientRect` + `Element.animate` 手写（零新依赖），飞行期内容淡到 0.12 避免缩放压扁文字，`prefers-reduced-motion` 下直接切换；`/accounts/<providerId>` 深链接仍进独立详情页。`task verify` exit 0（135 文件／826 项前端测试、Windows production 构建），真实窗口观感待用户验收。实现提交 `34953623`。

- [TASK-20261028-004](../tasks/completed/2026-10/TASK-20261028-004-build-local-v2.0.1-beta.4-installer.md)：`v2.0.1-beta.4` 本地 production 安装包已构建并通过完整质量门（135 文件／824 项前端测试）、Windows 版本资源、SHA256 与资产校验（20,280,078 bytes，SHA256 `08788bb9…2dd9`）；版本源统一为 `2.0.1-beta.4`／`2.0.1.0`／NSIS `2.0.1`，内容为侧栏导航滑动药丸背景；未签名、未自动安装、未打标签、未推送或发布，等待用户本地覆盖安装。

- [TASK-20261028-003](../tasks/completed/2026-10/TASK-20261028-003-sidebar-sliding-nav-indicator.md)：侧栏导航选中态改为独立的滑动药丸背景（方案 A：DOM 测量 + CSS transform，无新依赖）——背景块按选中项真实 `offsetTop`／`offsetHeight` 定位，450ms `cubic-bezier(0.22, 1, 0.36, 1)` 阻尼缓动在 `transform`／`height` 上过渡，`z-index: 0` 且不拦截点击、内容层 `relative z-10`；选中判定由 `MutationObserver` 观察链接上的 `data-active`（不复制路由匹配规则，嵌套路由行为不变），字号缩放与侧栏收展由 `ResizeObserver` 重新测量，首次测量完成前不加过渡，`prefers-reduced-motion` 下直接到位。`task verify` exit 0（135 文件／824 项前端测试、Windows production 构建），真实窗口滑动观感待用户验收。实现提交 `fc03fa98`。

- [TASK-20261028-002](../tasks/completed/2026-10/TASK-20261028-002-build-local-v2.0.1-beta.3-installer.md)：`v2.0.1-beta.3` 本地 production 安装包已构建并通过完整质量门（134 文件／819 项前端测试）、Windows 版本资源、SHA256 与资产校验（20,278,174 bytes，SHA256 `b167f19b…72a9c`）；版本源统一为 `2.0.1-beta.3`／`2.0.1.0`／NSIS `2.0.1`，内容为主题切换圆形扩散过渡；未签名、未自动安装、未打标签、未推送或发布，等待用户本地覆盖安装。

- [TASK-20261028-001](../tasks/completed/2026-10/TASK-20261028-001-theme-circular-reveal-transition.md)：标题栏亮暗模式按钮改为基于点击位置的圆形扩散过渡（`document.startViewTransition` + `::view-transition-new(root)` 上的 `clip-path: circle()` 关键帧，700ms `cubic-bezier(0.4, 0, 0.2, 1)`，半径取点击点到最远屏幕角），禁用默认交叉淡入淡出；无该 API／系统减少动画／浏览器拒绝启动时立即切换；键盘激活取按钮中心，连续点击只由最新一次清理自定义属性。前端 134 文件／819 项测试与 production 构建通过，真实窗口观感待用户验收。实现提交 `63c8e3df`。

- [TASK-20261027-014](../tasks/completed/2026-10/TASK-20261027-014-requests-view-internal-scroll.md)：请求页固定为内容区可视高度（新增 `.app-page-fit` = `100dvh` − 标题栏 2.75rem − 根页面留白 3rem，日志页同步改用该类），标题／搜索筛选／保留条数与分页常驻，50 行只在表格内部纵横向滚动，表头用 `.app-table-head` 吸顶且底色不透明；滚动视口沿用 `.app-scroll`，上一任务的 `.app-scroll-x` 被取代并删除。新增 1 项布局回归测试；`task verify` exit 0（132 文件／811 项前端测试、Windows production 构建），无头 Edge 复现 1200×800 得到 `main scrollH=664/clientH=664`（外部不滚动）与 `table scrollH=1706/clientH=456`（内部滚动），真实原生窗口、140% 字号与窄窗口高度待用户验收。实现提交 `82c28ed3`。

- [TASK-20261027-013](../tasks/completed/2026-10/TASK-20261027-013-request-table-horizontal-scrollbar.md)：请求列表底部的 WebView2 原生横向滚动条（整幅浅色轨道 + 两端箭头）换成与产品其它滚动区一致的细滑块（10px 槽位、透明轨道、4px 圆角滑块、悬停加深、箭头隐藏），列宽、分页与数据契约不变，新增 1 项容器类名回归测试；`task verify` exit 0（132 文件／810 项前端测试、Windows production 构建），深浅主题由生产 CSS + 无头 Edge 静态复现核对，真实原生窗口与 140% 字号待用户视觉验收。实现提交 `d9a30e6a`。其中 `.app-scroll-x` 已由 [TASK-20261027-014](../tasks/completed/2026-10/TASK-20261027-014-requests-view-internal-scroll.md) 的表格内部滚动取代。

- [TASK-20261027-012](../tasks/completed/2026-10/TASK-20261027-012-build-local-v2.0.1-beta.1-installer.md)：v2.0.1-beta.1 本地生产安装包已构建并通过完整质量门（132 文件／809 项前端测试）、Windows 版本资源、SHA256 与资产校验（20,260,640 bytes，SHA256 `bbca5542…dc11c`）；内容为透明转发 Token 漏记修复与 OpenAI 预设／River 六款模型两项改动，版本源统一为 `2.0.1-beta.1`／`2.0.1.0`／NSIS `2.0.1`；未签名、未自动安装、未打标签、未推送或发布，等待用户本地覆盖安装验收。实现提交 `3bc4f850`。

- [TASK-20261027-011](../tasks/completed/2026-10/TASK-20261027-011-refresh-openai-and-river-models.md)：提供商页 OpenAI 预设与官方 Featured models 对齐（`GPT-6 Astra`／`GPT-6.1 Sol`／`GPT-6.1 Terra`／`GPT-6 Luna`，移除过时的 `GPT-5.4`／`o3`）；River 依官方能力表与公开计费接口加入 `Qwen/Qwen3.8-27B-FP8`（262144／262143，none·low·medium·xhigh）与 `moonshotai/Kimi-K3`（1048576／32768，none·max），预设增至六款，公共 ID 为 `Qwen3.8-27B-FP8`／`Kimi-K3`，`Kimi-K3` 不与直连 `kimi-k3` 合并；路由测试改为按真实元数据断言。`task verify` exit 0（132 文件／809 项前端测试及 Windows production 构建）；真实 Key 推理与原生窗口视觉待用户验收。实现提交 `ba5ea28f`。

- [TASK-20261025-014](../tasks/completed/2026-10/TASK-20261025-014-build-local-beta42-installer.md)：Beta.42 production 本地安装包已构建并通过完整质量门（131 文件／792 项前端测试）、Windows 版本资源、SHA256 与资产校验（20,103,644 bytes，SHA256 `8b2fe33feac3f68151a7188e9adb98f28adc983106b1334ca541b826d757a3ca`）；内容为自动激活后台常驻／自动刷新与提供商卡片进入账号页两项改动；未签名、未自动安装、未推送或发布，等待用户本地覆盖安装验收。

- [TASK-20261025-013](../tasks/completed/2026-10/TASK-20261025-013-provider-card-open-accounts.md)：提供商页的卡片（内置与自定义）可点击进入该提供商自己的账号页面——整卡点击与标题键盘入口都跳转 `/accounts/<providerId>`，卡片内的启停、测试、模型预览、编辑、删除用 `closest` 守卫排除，不会被整卡点击吞掉；导航由路由层 `useNavigate` 注入，feature 组件保持无路由器依赖，未配置的内置预设仍不可点击。`task verify` exit 0（131 文件／792 项前端测试，含新增的路由级跳转验证）；真实窗口悬停／焦点与自定义提供商账号页待用户验收。实现提交 `d7a4cec`。

- [TASK-20261025-012](../tasks/completed/2026-10/TASK-20261025-012-background-quota-activation-refresh.md)：自动激活改为真正后台常驻——开启后关闭主窗口留在托盘（启动时对已开启用户同样校正，托盘「退出」仍真正退出），出现滑动候选时启动／唤醒后约 35 秒补一次独立观测（连续最多 3 次）而不是等满 5 分钟；每轮结束推送 `subscription:activation-updated`（只有计数与稳定错误码），根布局的应用级监视器自动刷新并提示，不必打开设置面板，同一结果不重复弹出。发送判定、持久去重与至多一次语义不变。`task verify` exit 0（130 文件／787 项前端测试，Windows production 构建通过）；真实账号后台激活与托盘长周期行为待用户运行验收。实现提交 `4ec3667`，补检上限收尾修正 `f038213`。

- [TASK-20261025-011](../tasks/completed/2026-10/TASK-20261025-011-build-local-beta41-installer.md)：Beta.41 production 本地安装包已构建并通过完整质量门（129 文件／785 项前端测试）、Windows 版本资源、SHA256 与资产校验（20,093,224 bytes，SHA256 `f78bbef2e5536ddab8466e6638ae681563d2b48bad2ad2bb8c8e3f00f156f8d4`）；内容为侧栏通顶与 River「正在使用」圆环两项界面改动；未签名、未自动安装、未推送或发布，等待用户本地覆盖安装验收。

- [TASK-20261025-010](../tasks/completed/2026-10/TASK-20261025-010-account-in-use-indicator.md)：River 账号卡片不再闪烁「包含进行中或用量未完整返回的请求…」说明行——改为 API Key 与「已启用」徽标之间的固定槽位：请求进行中显示旋转圆环，悬浮提示「该 API Key 正在使用中」，卡片高度因此恒定；判断依据从历史 `incompleteRequests` 换成新增的 `pendingRequests`（`state='pending'` 记录数），并保留 1.2 秒避免连续请求闪断。`task --force verify` exit 0（129 文件／785 项前端测试），1200×800 原生窗口圆环与悬浮提示截图核对通过；浅色与 80%／140% 字号待用户视觉验收。

- [TASK-20261025-009](../tasks/completed/2026-10/TASK-20261025-009-sidebar-full-height-brand-header.md)：侧栏改为一体制通顶布局——标题栏不再横跨全屏左侧品牌，品牌标识（图标＋`OmniProxy`）只在侧栏顶部出现一次，收展按钮移到品牌栏右侧（收起态整行即展开按钮）；标题栏只覆盖内容区，保留拖动区与双击最大化。`task --force verify` exit 0（129 文件／782 项前端测试），1200×800 原生窗口展开／收起／悬停截图核对通过；浅色与 80%／140% 字号待用户视觉验收。

- [TASK-20261025-008](../tasks/completed/2026-10/TASK-20261025-008-build-local-beta40-installer.md)：Beta.40 production 本地安装包已构建并通过完整质量门（129 文件／780 项前端测试）、Windows 版本资源、SHA256 与资产校验（20,090,750 bytes，SHA256 `b9000218bfb7360f77797acfb561d9c51fe10e17f387a9cf9737b6f697cccb3d`）；未签名、未自动安装、未推送或发布，等待用户本地覆盖安装验收。

- [TASK-20261025-007](../tasks/completed/2026-10/TASK-20261025-007-codex-quota-http-fast-path-and-retention.md)：Codex 订阅额度改走官方 HTTP 额度接口（`/backend-api/wham/usage`，只读本地隔离授权材料，不再为每次刷新启动官方子进程；拒绝授权直接返回未授权，传输／协议失败与需要续期才回退 stdio），显示快照写入失败降级为告警；前端额度改为 keep-last-good（瞬时失败在最近成功后 10 分钟内继续显示上次结果并标注，确定性失败立即透出）。`task verify` exit 0（129 文件／780 项前端测试）。未提交，等待用户确认。

- [TASK-20261025-006](../tasks/completed/2026-10/TASK-20261025-006-build-local-beta39-installer.md)：Beta.39 production 本地安装包已构建并通过完整质量门（128 文件／760 项前端测试）、Windows 版本资源、SHA256 与资产校验（20,075,276 bytes，SHA256 `3a1f56ec43cfcba2e52d8b824c84e87b15db59400f78188c36b34aa317ab6dd5`）；未签名、未自动安装、未推送或发布，等待用户本地覆盖安装验收。

- [TASK-20261025-005](../tasks/completed/2026-10/TASK-20261025-005-websocket-client-runtime-label.md)：`dde6dc8`，WebSocket 请求记录补回 Codex 运行形态归属——透明入口的逐轮记账此前误用前缀归属 `codex`，协议入口的 WS 也从未细化；两条路径改为一律调用 `recordedClient(originator/User-Agent)`，`access.client` 原始值不变以保住逐帧 `client_mismatch` 判定。`task verify` exit 0。

- [TASK-20261025-004](../tasks/completed/2026-10/TASK-20261025-004-build-local-beta38-installer.md)：`3491874`，Beta.38 production 本地安装包已构建并通过完整质量门（128 文件／760 项前端测试）、Windows 版本资源、SHA256 与资产校验（20,073,994 bytes，SHA256 `40a60aa74a22159c0a2ee950644e6688bf2ccd0c3ab5832525bf1f872efcf826`）；未签名、未自动安装、未推送或发布，等待用户本地覆盖安装验收。

- [TASK-20261025-003](../tasks/completed/2026-10/TASK-20261025-003-passthrough-websocket-turn-accounting.md)：`e539de9`＋`b2b215f`，透明转发 WebSocket 按轮记账——每个 `response.create` 帧在转发前建一条 `transport=websocket` 请求并登记本轮账号尝试，上游终结事件写入该轮 input／output／缓存 Token 与首字耗时；客户端在终结事件前断开记 `request_cancelled`（499）、上游中途断开记 `upstream_disconnected`（502）、`generate:false` 预热不记账，帧字节始终原样中继。`task verify` exit 0；实机 Codex WebSocket 会话待用户验收。

- [TASK-20261025-002](../tasks/completed/2026-10/TASK-20261025-002-quota-estimate-unknown-usage-tolerance.md)：`7279fa8`，额度美元估算不再被零星「成功但无 usage」的记录整窗否决——生产库实测一周窗口 192 条中有 4 条此类记录；现未知占比 ≤ 两成时按已确认样本估算（金额本就带 `≈`），超过才显示 `—`，未知价格模型仍整窗否决。`task verify` exit 0。

- [TASK-20261025-001](../tasks/completed/2026-10/TASK-20261025-001-build-local-beta37-installer.md)：`db6d331`，Beta.37 production 本地安装包已构建并通过完整质量门（128 文件／760 项前端测试）、Windows 版本资源、SHA256 与资产校验（20,063,983 bytes，SHA256 `0c117ed5564903f7867b615b5308497c13017ba164e907c8047bf11c7e73f365`）；未签名、未自动安装、未推送或发布，等待用户本地覆盖安装验收。

- [TASK-20261024-022](../tasks/completed/2026-10/TASK-20261024-022-passthrough-quota-failover.md)：`1173f20`，Codex 透明入口（`/codex/v1`）在执行前额度拒绝时也能换号——额度判定上提到 `core/proxy` 共用、首事件 4 KiB 有界预读命中即按真实 `resets_at` 冷却换号、透明转发改尝试级记账（修掉换号即 `accounting_unavailable` 的缺陷）、冷却遵循上游 `Retry-After`、成功／拒绝后按需去抖刷新额度观察。全量 Go 测试与 format／vet／staticcheck 通过；完整 `task verify` 与实机 Codex 客户端验收待用户执行。

- [TASK-20261024-020](../tasks/completed/2026-10/TASK-20261024-020-builtin-oxionai-provider.md)：新增第十二个内置服务商 Oxion AI——`https://oxionai.com/v1`、`cc_` Bearer Key、只有 OpenAI 兼容 Chat Completions；目录按账号从 `GET /v1/models` 同步（只收 `type=chat`，映射上下文窗口与 vision／tools），无内置预设；Chat 原生透传，Responses／Messages 由网关转换后回包，不注入官方未声明的 `stream_options`／`reasoning_effort`。迁移 043、路由资格、模型目录、网关与前端名称／品牌图标完成；`task verify` exit 0（128 文件／760 项前端测试、Windows production 构建）。真实 Key 与原生窗口视觉待用户验收。

2026-10-24 提交批次（工作区此前累积的 Codex 透明转发与握手修复改动）：`94985cb` 后端、`e8f0756` 前端、`9c7d61b` 版本、`90681e0` 文档、`6bb2538` 记录回填。这些任务互为编译依赖，逐任务拆分会产生无法编译的中间提交，因此按可构建边界合并；逐任务明细见各自 Task Record 的 Git 章节。

- [TASK-20261024-019](../tasks/completed/2026-10/TASK-20261024-019-codex-websocket-handshake-repair.md)：Codex WebSocket 握手修复收尾——独立总预算（总计 10 秒／凭据合计 5 秒／单候选 3 秒／拨号 5 秒，握手结束即释放）、取消与超时分开分类（`credential_prepare_timeout`／`upstream_socket_timeout`）、阶段诊断不输出认证材料、按账号可取消互斥 `core/syncgate`、订阅健康快路径与必要时官方续期、自管授权 CAS 回写、受管配置旧 WebSocket 标记清理。八个相关包 `-count=1` 通过；现场同版本 Codex CLI 0.163.0 隔离契约以 WebSocket PASS；热路径连续 20 次握手四轮均 20/20、P95 约 1.3–1.7 ms；`task verify` exit 0（127 文件／757 项前端测试、Windows production 构建）。真实账号的 CLI／Desktop 实机验收属任务 Out of Scope，待用户执行。提交：`94985cb`（后端）／`e8f0756`（前端）／`90681e0`（文档）／`6bb2538`（记录回填）。

- [TASK-20261024-011](../tasks/completed/2026-10/TASK-20261024-011-installer-data-directory-choice.md)：`6529fde`，安装向导新增「数据存储位置」页（留空=当前用户默认目录），选择写入安装目录 `data-dir.txt`；profile 解析顺序改为 `OMNIPROXY_DATA_DIR` > `app.json` > 安装选择 > 默认，应用内设置优先、静默升级不改写、目录不可用时回落并告警。`makensis` 编译 5 页通过、`task verify` exit 0；试用安装器 `bin/OmniProxy-amd64-installer-data-dir-page.exe`（19,793,667 bytes，未签名），向导页未做真实点击验收。

- [TASK-20261024-010](../tasks/completed/2026-10/TASK-20261024-010-settings-switch-color-consistency.md)：`43bff26`，通用设置「桌面行为」里两个开关原本是两套实现（手写 `bg-primary` 近白 vs 共享 `Switch` 蓝色），现统一复用共享 `Switch`，颜色、尺寸、滑块与聚焦环一致，并加类名一致性回归测试；完整质量门 exit 0／751 项前端测试通过，原生窗口视觉待用户确认。

- [TASK-20261023-009](../tasks/completed/2026-10/TASK-20261023-009-quota-usage-tooltip-request-agent.md)：`211a98f`，配额页对没有官方额度／余额接口的账号改显示本机已用 Token（输入／输出／缓存／请求数），账号详情与配额页共用同一用量面板；Token 用量悬浮改用产品统一 Tooltip；迁移 040 让请求明细记录受管 Agent 归属（按独立接入 Key 识别），请求列表／详情显示 Agent，未知来源显示「—」。完整质量门 exit 0／731 项前端测试、Go 全部包与 Windows production 构建通过；原生窗口 Tooltip 与真实客户端归属待用户验收。

- [TASK-20261023-006](../tasks/completed/2026-10/TASK-20261023-006-build-local-beta23-installer.md)：Beta.23 production 本地安装包已构建并通过完整质量门、Windows 版本资源与发布资产校验（18 个发布目录各 2 文件，历史资产未变）。安装器 19,577,322 bytes／SHA256 `4baa576391909fdfbea3b826573621c48bf9a199d9fbd196f8d57a0eaacf216d`，未签名、未自动安装、未推送或发布，供用户本地覆盖更新。

- [TASK-20261023-005](../tasks/completed/2026-10/TASK-20261023-005-client-catalog-image-modalities.md)：本地 Agent 客户端目录按上游已确认能力声明图片输入——Harness／Pi 写 `input`、OpenCode 系写 `modalities.input`、Goose 写 `supports_vision`；未确认能力的模型保持纯文本。此前四处写死纯文本，导致客户端在本地拦截附图。定向回归 + 完整质量门 exit 0／724 项前端测试通过；真实客户端发图未验收。

- [TASK-20261023-004](../tasks/completed/2026-10/TASK-20261023-004-build-local-beta22-installer.md)：Beta.22 production 本地安装包已构建并通过完整质量门、Windows 版本资源与发布资产校验（17 个发布目录各 2 文件，历史资产未变）。安装器 19,574,954 bytes／SHA256 `6906f9b334aaa5f408b207658cf54418dee3e7fe59408c811ef2deb89ae78fb8`，未签名、未自动安装、未推送或发布，供用户本地覆盖更新。

- [TASK-20261023-003](../tasks/completed/2026-10/TASK-20261023-003-river-claude-vision-input.md)：River 图片输入按官方契约接入。Claude Code／Desktop 的 Messages 与 Responses 图片（含截图工具结果）不再本地 400，而是转成 Chat `image_url`／保留 `input_image` 转发上游；目录标记 `text` + `image`。补齐 `core/proxy` 纯文本前置判定，仍拒绝未知图片源、`input_file`／`input_audio` 与越界数据。定向回归 + 完整质量门 exit 0／724 项前端测试／Windows production 构建通过。未用真实 River Key，未重启原生客户端。

- [TASK-20261022-005](../tasks/completed/2026-10/TASK-20261022-005-reasoning-compaction-beta20.md)：补齐第三方模型推理档位（Codex 缺省档位、Claude 显式档位选项、River Messages→Chat 档位校验透传、River 能力目录刷新）与压缩请求专用 10 分钟时限／`responses/compact` 独立记账；专项回归、完整质量门／724 项前端测试、Windows production 打包、版本资源与资产校验通过。Beta.20 本地安装包 19,562,228 bytes／SHA256 `53010de584cbff6b915d345b525a1e906afbdb31aa27c62b44929e3d87169da2`，未签名、未自动安装、未推送或发布。Codex 约 500k 提前压缩根因仍未确认，不宣称已修复。

- [TASK-20261022-003](../tasks/completed/2026-10/TASK-20261022-003-build-local-beta19-installer.md)：`36144ec`，Beta.19 production 本地安装包及 SHA256 已构建，包含 Fast 目录修复和关于页正式入口。强制完整门禁／718 项前端测试、NSIS、Windows 版本／生产标记、1,769 项源码来源、隔离运行时及 34 项保护文件基线验证通过；未签名、未自动安装、未创建发布标签或公开发布。

- [TASK-20261021-010](../tasks/completed/2026-10/TASK-20261021-010-about-project-legal-links.md)：`59644eb`，关于页五项固定 HTTPS 入口及官网三份协议正式发布已完成；当前工作区完整门禁／715 项前端测试／Windows production 构建通过。用户允许可见隔离测试后，1200×800 深色／960×720 浅色原生窗口的五个入口、48 px 点击区域、焦点和 Esc 返回验收通过，测试进程已关闭。未打开外部浏览器、改真实配置、安装或推送；官网浏览器视觉与专业法律审核不在已通过结论内。

- [TASK-20261022-002](../tasks/completed/2026-10/TASK-20261022-002-restore-codex-fast-mode.md)：`4420c05`，恢复官方 GPT 模型 Fast 服务档位的采集、持久快照与 Codex 目录输出，别名按实际账号继承；不伪造第三方能力、不强制开启 Fast。专项回归 10 轮、CLI／Desktop 真实内核隔离契约及干净副本完整门禁／706 项前端测试／Windows production 构建通过；当时关于页类型错误造成的工作区阻断已由 TASK-20261021-010 解除。真实配置、运行程序和其他任务改动未变，未安装或发布。

- [TASK-20261021-009](../tasks/completed/2026-10/TASK-20261021-009-build-local-beta18-installer.md)：`c8df0c0`，确认全部功能代码已在 main，完成 Beta.18 production 安装包及 SHA256；完整质量门／706 项前端测试、NSIS、1,753 项来源、原生版本／隔离启动和保护基线校验通过。包含内存优化、周额度及卡片精简；未自动安装、推送或公开发布。

- [TASK-20261021-008](../tasks/completed/2026-10/TASK-20261021-008-investigate-v2-memory-usage.md)：`d59ba99`，复现 Codex 官方 scrypt 因子 20 的单次 1 GiB 和重复解密后的约 2 GiB 保留；增加 DPAPI 保护的有界缓存、源／凭据变更失效、注销清理及大工作区回收，不降低官方强度。相关回归、官方因子专项及完整质量门／703 项前端测试通过；缓存读取分配约 10.6 KiB，独立测试进程完成后私有提交约 50 MiB。验证构建位于 `tmp/codex-memory-verify-20261021/`，未打包安装、替换生产进程或发布。

- [TASK-20261021-007](../tasks/completed/2026-10/TASK-20261021-007-independent-weekly-quota-estimate.md)：`007563d`，周美元估算使用完整独立周窗口，忽略历史周裁剪基线；卡片精简为总额／剩余两列，移除指定额度／Token 提示。针对性回归、完整质量门／703 项前端测试及 Windows 隔离构建通过；原生自动导航未成功，视觉验收待人工确认。未修改生产数据、安装或发布。

- [TASK-20261021-005](../tasks/completed/2026-10/TASK-20261021-005-investigate-gemini-client-retry.md)：确认 Beta.17 下 13:05 Gemini 连续 429 是 Claude 客户端重试，每条网关请求只有一次尝试且始终同账号；当前 Google 429 策略也不自动切换订阅账号。13:12 官方周／5h 余额约 99.9956%／99.9882%，同账号单次短合成请求 200。未补得原始 429 细分原因，不宣称原会话恢复；仅更新诊断说明，不改生产代码、配置或安装版本。

- [TASK-20261021-004](../tasks/completed/2026-10/TASK-20261021-004-build-local-beta17-installer.md)：`0bd390a`，Beta.17 本地 production 安装包 19,537,034 bytes／SHA256 `22d4459d340ebcabf43e7f5f8aa9cf569d3d3cfe2a2f2e6f7a4644b8cb271f0e`，包含 Gemini Schema 修复。完整质量门／703 项前端测试、命令工具测试／vet、NSIS、原生版本、来源、隔离启动及 25 项保护文件基线通过。未签名、未自动安装或公开发布，供用户自行更新；真实 Gemini 调用和 429 限制仍需实际验收。

- [TASK-20261021-003](../tasks/completed/2026-10/TASK-20261021-003-claude-desktop-gemini-failure.md)：`f4ae785`，修复 Claude Code 自带工具完整 JSON Schema 被误放入 Gemini `parameters` 导致 400，改用 `parametersJsonSchema` 且不删约束；非 Gemini 通道不变。真实合成 A/B 400→200、三协议 JSON／SSE 回归及完整质量门／703 项前端测试／Windows 构建通过。进一步隔离 Desktop 内核遇 429，未宣称完整调用恢复；未替换生产程序、客户端配置或安装发布。

- [TASK-20261021-002](../tasks/completed/2026-10/TASK-20261021-002-build-local-beta16-installer.md)：`eeb7188`，Beta.16 本地 production 安装包 19,536,016 bytes／SHA256 `0e91ae41849e072bd79b92c71805349c2a3d6fa6ba78cd582ae30aff949fca0d`；完整质量门／703 项前端测试、命令工具测试／vet、NSIS、原生版本、来源、隔离启动和 23 项保护文件基线通过。未签名、未自动安装或公开发布，供用户自行更新。
- [TASK-20261021-001](../tasks/completed/2026-10/TASK-20261021-001-google-subscription-error-classification.md)：`f214c79`，修复 Google 非令牌端点 HTTP 400 被误报为 401，保留 OAuth 令牌拒绝、真实认证／权限／限流语义和脱敏。12 组分类回归、三协议网关／记账、完整质量门（118 文件／703 项前端测试）及 Windows production 构建通过；未安装或发布。历史 401 原因与实际 429 限制来源未确认，不宣称真实推理已恢复。
- [TASK-20261020-017](../tasks/completed/2026-10/TASK-20261020-017-build-local-beta15-installer.md)：`e188d1c`，Beta.15 安装包 19,533,652 bytes／SHA256 `99617167f1168f557eca05da61407eca45c5463ecf33f51e41de76fb69653d06`；完整门禁／703 项前端测试、命令工具测试／vet、NSIS、版本、来源和隔离启动通过。18 个旧资产未变；安装／进程已在中断期间变化，只读确认与本次构建一致，不将原安装未变记为通过。未由本任务安装或公开发布。

- [TASK-20261020-016](../tasks/completed/2026-10/TASK-20261020-016-investigate-claude-invalid-messages.md)：`df49ed4`，关联 Claude → River 本地 `invalid_messages`，复现 342 条源消息展开为 513 后被旧阈值拒绝，修复条数及可信转换 16 MiB 容量；普通 Chat 保护不放宽，不裁剪／重放历史。关键协议回归、完整质量门／700 项前端测试及 Windows 构建通过。未保存原始失败请求体，不宣称精确现场条数或真实会话续接验收，未安装或发布。

- [TASK-20261020-015](../tasks/completed/2026-10/TASK-20261020-015-google-quota-cache-river-rotation.md)：`9149578`，Google 公开额度快照持久化、身份／授权隔离及失败保留；River 新增队列／均衡设置，同池连续网络／5xx 失败冷却并供后续请求切换，不重放不确定请求。三轮完整质量门／700 项前端测试、Windows 隔离构建及原生深浅设置／重启快照验收通过；未安装或发布。

- [TASK-20261020-014](../tasks/completed/2026-10/TASK-20261020-014-quota-estimate-token-summary.md)：`5691979`，Codex 5h／周美元估算改为单值双列，移除折叠说明，下方三列展示本机留存的输入／输出／缓存 Token，区分未知与零并自动更新。已核对主要型号官方价格；完整质量门／693 项前端测试、Windows 隔离构建及深浅主题 1200×800／960×720 原生合成验收通过。未打包安装程序、安装或发布。

- [TASK-20261020-013](../tasks/completed/2026-10/TASK-20261020-013-build-local-beta14-installer.md)：`1c5c44f`，Beta.14 本地 production 安装包 19,491,252 bytes／SHA256 `76d2f353b0d8442b3c22be4d58f39af2719de949d953cdfabaf9925031b07400`；隔离完整门禁／684 项前端测试、命令工具单测／vet、NSIS、原生版本和 1693 项来源验证通过。16 个旧发布资产未变；安装目录／进程在核对时已更新，已如实记录差异并确认应用与本次构建一致，未由本任务执行安装或发布。

- [TASK-20261020-012](../tasks/completed/2026-10/TASK-20261020-012-claude-deepseek-quota-usd.md)：`d743e2d`／`458e13d`，定位 Claude Code → River DeepSeek 的工具图片历史拒绝，补充固定安全诊断；沿用旧版当前窗口成本／已用比例公式，加入 Codex 5h／周美元总额与剩余粗估，支持实际模型价、缓存区间及独立重置／观察时刻。两轮完整门禁／681 项前端测试、Windows 构建和合成账号原生 1200×800／960×720 验收通过。估值不是官方余额，未安装或发布。

- [TASK-20261020-011](../tasks/completed/2026-10/TASK-20261020-011-consolidate-local-main.md)：当前启动设置／旧版登录试验／River 兼容边界分别提交至本地 main（`b6f3398`／`3b7e739`／`dced055`）；九包回归与暂存检查通过。19 个已覆盖分支清理，先前源提交完整保存在本地 `.git/local-backups` bundle，未重复合并、未更新远端。既有 Completed 记录补入版本控制；重复 Atria Planned 草稿保留未动，TASK-008 仍待产品验收。

- [TASK-20261020-010](../tasks/completed/2026-10/TASK-20261020-010-build-local-beta13-installer.md)：`3b7ab62`，Beta.13 本地 production 安装包 19,448,349 bytes／SHA256 `86eaa6c00ce058578c36e0c0a48510ebea4d27f84722b9cd730798774d7d9adb`；隔离完整门禁／674 项前端测试、NSIS、原生版本、1290 项来源及 15 项保护基线验证通过。包含 Google 自动同步，未签名、未自动安装或发布，供用户自行本地更新。

- [TASK-20261020-009](../tasks/completed/2026-10/TASK-20261020-009-google-agent-auto-integration.md)：`161fb82`，Google 受支持订阅模型在启动／授权／刷新后自动同步到受管 Agent，保留限选、默认模型及外部改动保护，卡片区分协议支持和实际接入。13 种客户端回归、完整质量门／673 项前端测试、Windows 隔离构建及原生开发窗口核对通过；未替换生产安装，运行中的 Agent 仍可能需要重载菜单。

- [TASK-20261020-007](../tasks/completed/2026-10/TASK-20261020-007-build-local-beta12-installer.md)：`adb1e5f`，Beta.12 本地 production 安装包 19,434,522 bytes／SHA256 `df50c4bed9b0f80960c5edc428b083c0181399fef166782273169400001af8ef`；完整门禁／669 项前端测试、NSIS、原生版本／生产标签、1282 项源码及 15 项旧资产／安装文件基线校验通过。未签名、未自动安装或发布，交付用户自行本地更新。

- [TASK-20261020-006](../tasks/completed/2026-10/TASK-20261020-006-fix-subscription-refresh-error-state.md)：`ac9d5a7`，普通订阅刷新取消强制 OAuth／已知标识重复查询，超时与取消分开，临时失败保留原授权状态；临时反馈 5 秒自动消失，真实身份错误继续可见，账号更新不继承旧红字。关键回归三轮及完整门禁／666 项前端测试、Windows 构建通过；原生 UIA／真实网络待验收，未发布或替换生产版。

- [TASK-20261020-005](../tasks/completed/2026-10/TASK-20261020-005-river-model-display-request-pagination.md)：`3dd7426`，River 原版 Flash 显示补全 V4.1，增加独立 1017 版本并保留原路由兼容；请求分页改为实际总页数。完整门禁／646 项前端测试、Windows 构建及原生请求页／模型预览核对通过；未发布或替换生产版，已同步账号需手动重新同步目录。

- [TASK-20261020-001](../tasks/completed/2026-10/TASK-20261020-001-persist-subscription-quota-snapshots.md)：`f5de7ca`，迁移 036 持久保存公开额度／重置时间，换页与重启后先恢复再刷新，失败或暂缺字段保留原显示；留存值不作为实时调度／激活依据。数据库重开、身份／错误／删除边界和完整门禁／639 项前端测试、Windows 构建通过；已纳入 Beta.12 本地安装包，真实 GUI／安装版重启待人工验收，未替换生产程序。

- [TASK-20261020-004](../tasks/completed/2026-10/TASK-20261020-004-build-local-beta11-installer.md)：`6fd860c`，Beta.11 本地 production 安装包 19,403,318 bytes／SHA256 `600c476645798deb415f47e0cd6ee01b192f7a61b74ff8c1d4400afb14cc37a8`；隔离完整门禁／632 项前端测试、NSIS、原生版本、24 项源码与 11 项文件基线校验通过。未签名、未自动安装或发布，交付用户自行本地更新。

- [TASK-20261020-003](../tasks/completed/2026-10/TASK-20261020-003-fix-responses-long-session-recovery.md)：`a467ffe`，解除 Responses／compact 的 512 项误限制，保留有界 JSON 和具体 WebSocket 校验码，区分流读写／超长事件错误；部分输出后长历史重连及网关记账／不重放回归、关键用例 10 轮、完整门禁／629 项前端测试与 Windows production 构建通过。仅本地提交，未替换运行程序或发布。

- [TASK-20261019-017](../tasks/completed/2026-10/TASK-20261019-017-openai-account-rotation-settings.md)：`58521d1`，OpenAI 设置精简三段补充说明，新增持久队列／平衡模式，真实同池请求按新鲜额度加权或等权轮换；检测摘要采用去重的 5 秒全局提示。迁移 035、固定／耗尽／不重放／并发／容量边界及完整门禁／629 项前端测试、Windows 构建通过；原生 UIA 未取得可靠结果，真实额度效果仍待人工验收，未发布或替换生产程序。

- [TASK-20261019-016](../tasks/completed/2026-10/TASK-20261019-016-improve-oauth-progress-account-deletion.md)：`4d0e76c`，登录弹窗展示真实处理阶段、支持复制链接和轮询恢复；ChatGPT 删除仅清理本地授权，不启动官方组件或调用 Logout。完整门禁／625 项前端测试、关键回归 10 轮及隔离 SQLite／DPAPI／Win32 删除验收通过；原生 UIA 验收未取得可靠结果，真实 OAuth 仍待人工验收，未发布或替换生产程序。

- [TASK-20261019-015](../tasks/completed/2026-10/TASK-20261019-015-build-local-beta10-installer.md)：`21b5e2a`，Beta.10 本地 production 安装包 19370853 bytes／SHA256 `d91f4459a9cd641b7f2f4e30a17e6d2f1dbb24d85476e18385e2ee5586a41025`；隔离完整门禁／620 前端测试、NSIS、原生元数据、源码与文件基线校验通过。未签名、未发布或自动安装，交付用户自行本地更新。

- [TASK-20261019-014](../tasks/completed/2026-10/TASK-20261019-014-fix-quota-refresh-timeouts.md)：`ab6f5a6`，取消额度查询前无条件强制续期，缩小模型请求的凭据锁范围、支持操作排队取消并区分繁忙提示。关键回归连续 10 轮及完整门禁／617 项前端测试、Windows 隔离构建通过；未替换生产程序或发布，真实过期授权与上游网络验收仍需后续执行。

- [TASK-20261019-013](../tasks/completed/2026-10/TASK-20261019-013-build-local-beta9-installer.md)：`d00dc59`，Beta.9 本地 production 安装包 19360936 bytes／SHA256 `ce6b5ba081878ea6ff5c49bdbe91c7d587a8f51d9ec0dcc76f9c2ed74fb0957b`；隔离源码完整质量门／616 前端测试、NSIS、原生版本、production 标签及资产校验通过。未签名、未自动安装或发布，交付用户自行安装测试。

- [TASK-20261019-012](../tasks/completed/2026-10/TASK-20261019-012-investigate-desktop-diff-compaction.md)：`697942b`，修复受管原生补丁工具能力、Compaction V2 标记丢失与 legacy compact 端点；CLI／Desktop 内核各三轮离线契约、HTTP／WebSocket 边界、压缩用量及完整质量门／613 项前端测试通过。真实 Codex 配置与生产二进制保持不变；尚未重新打包／发布／安装，真实上游、自动长上下文与 GUI 外壳验收不由离线契约替代。

- [TASK-20261019-011](../tasks/completed/2026-10/TASK-20261019-011-build-local-beta8-installer.md)：`427bc33`，Beta.8 本地 production 安装包 19,351,559 bytes／SHA256 `730f7fce13674312953fca7386b1af4e002bc066bc229041a20a8dfae175a765`。完整质量门／613 前端测试、NSIS 和原生版本／资产校验通过；未签名、未自动安装或发布，原生产 Beta.7 保持运行。

- [TASK-20261019-010](../tasks/completed/2026-10/TASK-20261019-010-investigate-codex-quota-token-refresh.md)：`2616efe`，额度读取前官方续期、30 秒预算及安全阶段诊断；完整质量门、610 项前端测试及 Windows 构建通过。原生产两个账号本次查询成功，历史失败未复现；未替换生产程序。

- [TASK-20261019-009](../tasks/completed/2026-10/TASK-20261019-009-refine-update-page-changelog.md)：`cc59582`，按参考图重排更新页并展示离线当前版本日志；自动下载独立开关默认关闭，正式安装环境显式开启后才下载／校验，安装仍需确认；“已是最新版本”改为 5 秒悬浮提示。并发渠道保护、完整质量门／608 前端测试、原生双主题／960×600／140% 字号和提示自动消失通过，开发版已重建，生产版未改动或发布。

- [TASK-20261019-007](../tasks/completed/2026-10/TASK-20261019-007-investigate-subscription-login-failure.md)：`9d001ec`，Codex 授权清理只读取自己的提供商引用，补充稳定错误提示与开始前日志；日志出口失败不阻断其他出口。先失败后通过的回归、官方组件初始化、真实 GUI 无 stderr 日志和完整门禁／577 前端测试通过。本地 Beta.7 安装器 19305220 bytes／SHA256 `0d56116d6137b6bfc857b355131bd7535f859a323561f9e4cb4727ff92c5c9fa`，未发布或自动安装。

- [TASK-20261019-006](../tasks/completed/2026-10/TASK-20261019-006-optimize-quota-failover-local-beta6.md)：`f31918d`，5h／周任一窗口耗尽后选择同池可用账号，覆盖重置、版本／陈旧快照、执行前明确拒绝、未同步备用及不重放边界；本地 Beta.6 安装包 19,300,902 bytes／SHA256 `fd60945e3373727c5b5fe2847e00ba3226207ab516590516dfde04b76844e638`。完整质量门、双原生内核契约和版本／资产校验通过，未发布或自动安装。
- [TASK-20261019-005](../tasks/completed/2026-10/TASK-20261019-005-investigate-desktop-cli-difference.md)：区分 CLI 成功与 Desktop 新会话失败；交付 2 MiB Responses 首事件兼容与固定安全诊断，合入本地 Beta.6。历史真实首事件未保存，不将开关差异或隔离测试冒充唯一根因与 GUI 验收。

- [TASK-20261019-002](../tasks/completed/2026-10/TASK-20261019-002-publish-v2-beta5.md)：已完成修复全部纳入并推送 main，发布源 `1310382`／新标签 v2.0.0-beta.5。CI `39189311494`、Release `39190351905` 成功；公开安装器 19,299,192 bytes／SHA256 `a12b4a554051a0e60d6bd7ebfbce9184f660c39a0d523eed9186fb913b894adb`，实际更新器、原生资源与两资产 digest 核对通过。迁移 034 保留旧发送登记，11 项隔离生命周期通过；旧发行、标签、稳定 Latest、生产进程与 Codex 配置保持不变。

- [TASK-20261019-001](../tasks/completed/2026-10/TASK-20261019-001-fix-codex-quota-auto-activation.md)：`d51455e` 修复未来滑动占位目标被误判为已激活。指定账号只读采样确认；双观测、迁移 034、原账号已登记窗口的发送前复核、秒级等待及未知结果不重发全部覆盖。关键安全回归十轮、补充边界五轮、前端 6 项与两轮完整质量门／576 前端测试及 Windows 构建通过。未触发真实激活、未改生产或真实登记；修复已随 Beta.5 推送／发布，真实激活仍待升级后核验。

- [TASK-20261018-020](../tasks/completed/2026-10/TASK-20261018-020-fix-openai-image-input.md)：`b2eb0a1` 修复已确认原生 OpenAI 图片能力被降为仅文本，Responses HTTP／WebSocket 改为独立 16 MiB，保留跨协议限制与最后边界。真实 gpt-6.1-sol HTTP／WebSocket、CLI／Desktop 内核共四次图片识别成功；双内核目录、回归五轮及完整质量门／575 前端测试与 Windows 构建通过。修复已随 Beta.5 推送／发布，用户配置及目录均未改动；当前存在外部配置差异，升级后需受控重新应用目录并重新加载客户端。

- [TASK-20261018-019](../tasks/completed/2026-10/TASK-20261018-019-publish-v2-beta4.md)：发布源 `6c0bd72`／新标签 v2.0.0-beta.4。CI `39139227077` 与 Release `39139988913` 成功；公开安装器 19,271,304 bytes／SHA256 `56df132691e7e9b561b183a6e3eb421ce1c9940a24494beeb7127518f62935ff`，默认实际更新发现／下载及两项资产验证通过。旧 Beta.1–3 和 stable Latest 保持不变，未自动安装或更改 Agent。

- [TASK-20261018-018](../tasks/completed/2026-10/TASK-20261018-018-fix-subscription-stream-response.md)：`ad105c1` 修复真实订阅 SSE 缺失媒体类型头被误拒绝；首事件有界校验／原字节回放，保留其他类型与坏流拒绝，并增加枚举化安全诊断。gpt-5.6-luna／gpt-6.1-sol、HTTP／WebSocket 及双 Codex 内核共六次真实请求通过，完整质量门／575 前端测试及 Windows 构建成功。修复已随 Beta.4 推送／发布，运行中的 Beta.3 未替换。

- [TASK-20261018-016](../tasks/completed/2026-10/TASK-20261018-016-verify-codex-cli-desktop-model-settings.md)：`a804ac1` 增强双内核原生契约及模型设置说明；CLI 0.163.0／Desktop 0.163.0-alpha.10.2、两提供商、实际默认／覆盖／新旧会话请求对照通过，完整质量门／575 项前端测试与 Windows 构建成功。仅后端及隔离协议验收，不宣称真实 Desktop 界面／订阅权限已验证；当前用户配置哈希不变。契约测试已随 Beta.4 推送／发布。
- [TASK-20261018-014](../tasks/completed/2026-10/TASK-20261018-014-publish-v2-beta3.md)：源码 `60fb745`／v2.0.0-beta.3 已推送并公开预发布。首次 CI 发现版本隔离缺陷后停止发布；TASK-015 修复，用户授权以精确旧对象租约移动未发布标签。新 CI `39130885754`、Release `39131810901` 成功；公开安装器 19,262,605 bytes／SHA256 `fe23a217d3d8b3e756100cafa9dc81bf2e7af3a077a5b6eaa07770f9ec51f856`，实际更新客户端发现及下载／校验通过。旧 Beta／正式 Latest 保留，Agent 配置／生产 Beta.2 未变。
- [TASK-20261018-015](../tasks/completed/2026-10/TASK-20261018-015-account-version-clock-isolation.md)：`60fb745` 修复账号修改的时钟重复／回拨版本复用，补齐乐观锁与越界保护。确定性回归先失败后通过、关键回归 20 轮、完整质量门／575 项前端测试、Windows 安装与实际离线 Codex 契约通过；远端 CI `39130885754` 成功，已接续 Beta.3 发布。
- [TASK-20261018-013](../tasks/completed/2026-10/TASK-20261018-013-fix-codex-isolated-forwarding.md)：`ad79d6e` 修复 Codex WebSocket 预热误转发、错误状态／Retry-After 丢失及完成后等待 EOF，保护嵌套错误原文；隔离实际 CLI 0.163.0 连续三次、临时数据库状态回归、最终完整质量门／575 项前端测试与 Windows 构建通过。当时仅本地验证，随后随 Beta.3 发布（TASK-014）；当前 Agent／生产配置未变，历史上游 400 的具体原因仍待真实账号独立验收。
- [TASK-20261018-011](../tasks/completed/2026-10/TASK-20261018-011-publish-v2-beta2.md)：`5de94cf`／v2.0.0-beta.2 已推送并公开预发布；原生 Beta.2 安装／升级／重启／卸载、CI `39119451562` 与 Release `39119455141` 均成功。公开安装器 19,255,511 bytes／SHA256 `0b4f4e56dc7f1c8a781a1c13fa0913e6f0ea124f8de2c837858346b658e4ce97`，默认更新客户端确认 Beta.1 可发现并下载校验 Beta.2；正式 Latest v1.3.1 与 Beta.1 原资产保留。
- [TASK-20261018-010](../tasks/completed/2026-10/TASK-20261018-010-fix-installed-startup-and-shortcuts.md)：历史统计库与迁移 008 冲突已定位，本机备份后隔离数据恢复；已实现只读布局识别／旧库保护／有效 v2 沿用／可见失败及日志落盘／独立快捷方式 ICO。最终完整质量门、575 项前端测试、用户级隔离安装／运行中升级／重启／卸载及错误提示通过；生产安装器原生资源校验通过。修复 `7085fe4` 已推送，公开 Beta.1 添加已知问题提示且资产未变，Beta.2 继续交付。
- [TASK-20261018-009](../tasks/completed/2026-10/TASK-20261018-009-publish-v2-beta1.md)：首个 v2.0.0-beta.1 已公开预发布，标签应用代码 `18cd42f`；干净环境质量门、远端 CI、源码一致性守卫、自动 NSIS／SHA256／发布及实际下载校验通过。旧 master／v1.3.1 Latest 保留。修复 `14edf51`／`18cd42f`／`ce89b68`；正式渠道编码问题在 Beta.1 说明中列出，main 修复 `38184e9` 通过定向／在线／完整验证，随后续测试版交付；默认 Beta 渠道正常。
- [TASK-20261018-008](../tasks/completed/2026-10/TASK-20261018-008-installer-and-in-app-updates.md)：安装器／下载进度／SHA256／取消重试／静默重启、侧栏升级标记和版本浮窗、Beta Release 工作流完成。完整质量门／575 项前端测试、用户级和机器级安装／运行中升级／重启／卸载、v1 覆盖、首次完成页普通用户启动与原生深浅／960 验收通过，最终生产安装包资源／SHA256 校验通过。实现 `cae895f`，启动身份修复 `5107c8f`；未操作真实账号／正式安装或发布远端，代码签名尚未接入。
- [TASK-20261018-007](../tasks/completed/2026-10/TASK-20261018-007-v1-import-and-beta-updates.md)：旧版只读 API Key 预览／导入、快照复核／去重重试及正式／Beta 检查；应用版本 2.0.0-beta.1，Windows 数字资源同步。完整质量门／571 项前端测试、隔离原生深浅／960、最终 Windows 构建与安装器编译通过。实现提交 `c77f3d1`；订阅、未知计费等迁移及手动安装限制见 UPGRADE，未操作真实账号或发布。
- [TASK-20261018-006](../tasks/completed/2026-10/TASK-20261018-006-sync-latest-main.md)：main 从 `558cdba` 快进至 `a1b4275`，完整纳入当前开发分支 68 个提交并切换至 main。完整质量门、102 文件／567 项前端测试与 Windows 生产构建通过；无额外业务／生成文件变更，五份既有未跟踪记录保持不变。本地同步，无远端推送。
- [TASK-20261018-005](../tasks/completed/2026-10/TASK-20261018-005-account-failover.md)：同服务商／认证／计费／地区账号切换，默认开启、最多三次；固定账号／200 后不重放、冷却与凭据保护、一次请求／多次尝试记录及原生开关／详情。完整质量门、102 文件／567 项前端测试、最终 Windows 构建、四组隔离原生宽窄／深浅主题验收通过，普通开发版已更新。实现提交 `6d6f8d0`；Google 429／未识别失败保守返回，未用真实付费账号验收。
- [TASK-20261018-004](../tasks/completed/2026-10/TASK-20261018-004-failover-design.md)：完成自动故障切换方案分析，用户确认首版只在同服务商同计费通道内切换；明确候选来源、固定账号、200 后不重放、冷却与尝试级记账、分期及测试清单。分析提交 `8c49d2c`；功能实施见 TASK-20261018-005。
- [TASK-20261018-003](../tasks/completed/2026-10/TASK-20261018-003-beta-readiness-upgrade-wails.md)：Wails Go／JS／CLI／CI 统一 beta.30，修复 NSIS 输入编码；完整质量门／564 项前端测试、Windows 构建、隔离原生与安装包编译通过，普通开发窗口已更新。实现提交 `695ae19`；建议进入小范围 Beta，实际安装／升级／卸载、客户端回归、版本／发布信息及更新渠道边界见任务记录。
- [TASK-20261018-002](../tasks/completed/2026-10/TASK-20261018-002-add-four-agents.md)：接入 Kimi Code、Pi、Factory Droid、Goose CLI／Desktop，增加模型选择／默认值、独立 Key、双文件备份回滚和固定官方软件入口；兼容 Kimi 旧 Python 配置。完整质量门／564 项前端测试／Windows 构建通过，原生深浅／960 预览和同名冲突保护通过。实现提交 `8a8679e`；实际客户端调用待验收，Pi 既有同名配置保持受保护。
- [TASK-20261018-001](../tasks/completed/2026-10/TASK-20261018-001-time-range-selection.md)：网关／仪表盘时间范围统一为高对比选中卡片，补齐间距、阴影和换行；559 项前端测试、完整质量门与 Windows 构建通过，正常原生深浅主题／三时段／960 窗口及可访问焦点共 14 项核对通过。实现提交 `c2b317e`。
- [TASK-20261017-026](../tasks/completed/2026-10/TASK-20261017-026-gateway-request-metrics.md)：网关新增六项指标、趋势、最近记录筛选／详情、累计上游分布和接入信息；迁移 032 记录实际下游首字及独立聚合，旧数据／非流式未知、真实零有效。559 项前端测试、Go／转发集成、完整质量门和 Windows 构建通过；原生深浅主题、1920／960、时段和详情验收通过，未调用真实模型。实现提交 `8351157`。
- [TASK-20261017-025](../tasks/completed/2026-10/TASK-20261017-025-fix-agent-update-failure.md)：定位更新前第二次查询失败，增加五分钟服务端目标复用和实际错误解析；保留 WinGet 退出码，真实重试确认商店无适用更新后提供固定官方下载入口。551 项前端测试、完整质量门及 Windows 构建通过，原生后备按钮 `101×32`；Claude 仍为 `2.37337.1.0`，未误报升级。实现提交 `dc169d7`。
- [TASK-20261017-024](../tasks/completed/2026-10/TASK-20261017-024-agent-update-action.md)：发现新版后同一按钮切换「更新」，显式点击后执行固定商店包后台升级，复用进度／互斥／取消并核对实际版本；失败和旧版保留不会误报成功。541 项前端测试、完整质量门和 Windows 构建通过，原生深浅主题确认按钮切换及 `101×32` 稳定尺寸，未实际升级本机软件。实现提交 `e35b294`。
- [TASK-20261017-023](../tasks/completed/2026-10/TASK-20261017-023-agent-update-check.md)：Claude Code Desktop 增加按需官方版本检查，固定加载尺寸并独立显示新版本／暂无／未知／失败，不下载安装包。537 项前端测试、完整质量门、Windows 构建和正常桌面深浅主题／960 窄窗口通过，实测发现 `2.42304.0`；其他产品更新渠道未扩展。实现提交 `8d929da`。
- [TASK-20261017-022](../tasks/completed/2026-10/TASK-20261017-022-remove-config-hints.md)：移除配置底部重启提示与目录刷新说明，清理对应中英文翻译；7 项定向测试、类型／格式检查及原生 36 项配置页面核对通过，开发版已更新。实现提交 `1623511`。
- [TASK-20261017-021](../tasks/completed/2026-10/TASK-20261017-021-config-model-cards.md)：配置和展示共用紧凑模型卡片与网格，配置增加整卡勾选、默认标记、上下文和 [1m] 快筛；隐藏选择与默认模型保留，全选／清空仍作用完整目录。531 项前端测试、完整质量门、Windows 构建及开发版原生宽窄窗口／深浅主题／勾选与筛选核对通过，未应用真实客户端配置。实现提交 `4e21a35`。
- [TASK-20261017-020](../tasks/completed/2026-10/TASK-20261017-020-gateway-action-feedback.md)：后台状态同步与刷新按钮反馈解耦；主按钮／侧栏共享约 650ms 成功反馈、220ms 淡入淡出与慢速圆环，实际请求／缓存立即执行，失败不等待动画。529 项前端测试、完整质量门和 Windows 构建通过；原生双入口采样 362 次，刷新全程不闪且可用，启停可见 622–639ms，尺寸位置不变并恢复原停止状态。实现提交 `1625cba`。
- [TASK-20261017-019](../tasks/completed/2026-10/TASK-20261017-019-connected-model-cards.md)：已接入模型改为紧凑自适应卡片，新增可叠加搜索的 [1m] 精确后缀快筛与显示数量；移除接入配置区的停止提示及孤立透传。完整质量门／525 项前端测试与 Windows 构建通过，开发版原生 1920／2560／960／140% 对应 3／5／2／1 列、单卡不拉伸、深浅主题和筛选验证通过。实现提交 `40af711`。
- [TASK-20261017-018](../tasks/completed/2026-10/TASK-20261017-018-stable-gateway-buttons.md)：网关启停／刷新按钮按全部状态文案预留尺寸，局部限制过渡属性，消除点击时大小变化；中英文延迟操作、522 项前端测试、完整质量门与 Windows 构建通过。开发版原生采样 312 次覆盖全部启停／刷新状态，宽高与相邻水平位置变化均为 0px，网关恢复原停止状态。实现提交 `d10db4e`。
- [TASK-20261017-017](../tasks/completed/2026-10/TASK-20261017-017-agent-detail-model-panel.md)：Agent 详情页左侧安装／接入管理，右侧展示实际受管模型目录并内联配置；自动预览、保存／取消返回列表、搜索／刷新／默认标记、空状态和停用提示，窄容器上下排列。九种客户端读取／版本保护、93 个文件／520 项前端测试、完整质量门及 Windows 构建、开发版原生深浅主题／960×600／140% 验收通过。实现提交 `896b3ee`。
- [TASK-20261017-016](../tasks/completed/2026-10/TASK-20261017-016-routing-view-toggle-position.md)：默认映射视图切换移到右上角模型数量下方，保持右对齐；宽窄窗口／深浅主题／140% 字号无重叠或越界，完整质量门／514 项前端测试及 Windows 构建通过，开发窗口已更新。实现提交 `ab0dadf`。
- [TASK-20261017-015](../tasks/completed/2026-10/TASK-20261017-015-routing-card-grid.md)：默认映射模型／服务商视图使用自适应并排卡片，1920／2560 实测 4／5 列、收起侧栏可到 6 列；筛选不拉伸单卡、宽窄窗口／深浅主题／140% 字号／原生键盘及完整质量门／514 项前端测试通过，开发窗口已更新。实现提交 `1a5adf7`。
- [TASK-20261017-014](../tasks/completed/2026-10/TASK-20261017-014-agent-model-selection.md)：一键配置默认全选，支持模型搜索、逐项选择、全选／清空、已选数量及默认模型；保存选择并在目录刷新／重启后保留，恢复时清除。九种客户端与边界／事务回滚测试、两轮完整质量门／514 项前端测试、Windows 生产构建及最新开发版原生深浅主题／960×600／键盘验收通过，未改写用户真实客户端配置。实现提交 `e698738`。
- [TASK-20261017-013](../tasks/completed/2026-10/TASK-20261017-013-update-menu-about-resources.md)：检查更新独立一级分类，关于页新增官网／开源仓库／免责／使用／隐私五项待配置占位；底部间距移入滚动内容，消除边框上方提前截断。完整强制质量门／511 项前端测试、最终 Windows 构建、开发版与隔离生产版原生深浅主题／960×600／140% 验收通过，四次底部间距均为 1px 边框，开发窗口已更新。实现提交 `ab69094`。
- [TASK-20261017-012](../tasks/completed/2026-10/TASK-20261017-012-settings-sidebar-layout.md)：设置窗口改为通用／请求与日志／数据存储／关于四分类，默认页紧凑展示启动、关闭与字号；存储按面板宽度适配。508 项前端测试、质量门各阶段、Windows 生产构建及原生深浅主题／960×600／140% 字号／草稿和键盘验收通过；Task 指纹扫描使用强制构建完成，开发窗口已更新。实现提交 `e608438`。
- [TASK-20261017-011](../tasks/completed/2026-10/TASK-20261017-011-settings-about-dialog.md)：设置／关于合并到侧栏“折叠”下方，通过模糊背景悬浮窗口切换页签；保留草稿、工作页面、旧链接和关闭焦点。完整质量门／507 项前端测试、原生深浅主题／960×600／滚动及三种关闭方式验收通过，开发版已更新。实现提交 `4bbd7bc`。
- [TASK-20261017-010](../tasks/completed/2026-10/TASK-20261017-010-responsive-agent-card-grid.md)：Agent 卡片使用内容区宽度驱动的自适应网格，实测 1440／1920／2560 为 3／4／5 列，侧栏收起继续增列。16 个原生布局场景无横向越界、末行等宽，深浅主题／最小窗口／详情返回及完整质量门／500 项前端测试通过。实现提交 `df5ef3f`。
- [TASK-20261017-009](../tasks/completed/2026-10/TASK-20261017-009-harness-desktop-detection.md)：兼容 Harness Desktop 带版本名称／空发布者的 NSIS 安装记录，正确识别 `D:/DSH` 的 `0.2.0-rc.2`，原生已安装状态与实际打开验证通过。完整质量门／500 项前端测试及后端边界回归通过，开发版已重建。实现提交 `8f2d06f`。
- [TASK-20261017-008](../tasks/completed/2026-10/TASK-20261017-008-unify-agent-client-cards.md)：七个产品统一为分组卡片、15 个软件入口分别展示安装／接入状态，共用详情并保留原入口可见焦点。完整质量门／500 项前端测试、原生十组导航和返回焦点、深浅主题／960×600 验收通过；开发版已更新。实现提交 `b4d3657`。
- [TASK-20261017-007](../tasks/completed/2026-10/TASK-20261017-007-kilo-qwen-mimo-code-clients.md)：接入 Kilo／Qwen／MiMo Code 本机模型配置、独立 Key、预览／备份恢复与软件入口；MiMo CLI／国内桌面版／国际桌面版同一卡片独立检测和打开。完整质量门／491 项前端测试、三个实际 CLI 的 SSE／工具／思考续接与恢复、原生两版状态／深浅主题／960×600 验收通过；实际桌面对话与 Qwen 后台记忆边界已注明。实现提交 `c58d931`。
- [TASK-20261017-006](../tasks/completed/2026-10/TASK-20261017-006-harness-and-opencode-clients.md)：接入 OpenCode CLI／Desktop 共享配置、Harness Web／Desktop 独立 profile，支持 Key、模型目录、预览／备份恢复、检测与固定打开入口。完整质量门／484 项前端测试、真实 Harness／OpenCode CLI 隔离 SSE／工具／思考续接及原生三个预览、深浅主题／960×600 验证通过；实际 Desktop 界面调用待验收。实现提交 `a49f234`。
- [TASK-20261017-005](../tasks/completed/2026-10/TASK-20261017-005-group-claude-client-entries.md)：Claude Code CLI／Desktop 合并为同一张入口卡片，各自保留安装／接入状态、详情导航与返回焦点。完整质量门／479 项前端测试、原生深浅主题及 960×600 验收通过；实现提交 `fc1fa01`。
- [TASK-20261017-004](../tasks/completed/2026-10/TASK-20261017-004-google-account-resources-and-agent-models.md)：Gemini 项目资源移入对应 API Key 卡片／列表；六款 Antigravity 订阅模型接入 Agent 三协议目录与同步入口。完整质量门／476 项前端测试、原生深浅主题／960×600、Opus／Sonnet／GPT-OSS 真实 Responses 及 Gemini／Sonnet 两轮工具续接通过。实现提交 `dc11eca`。
- [TASK-20261017-003](../tasks/completed/2026-10/TASK-20261017-003-unified-model-routing-and-labels.md)：River NVIDIA／GLM 短名称、Flash 与直连 DeepSeek 共用优先级、DeepSeek 普通／1M 双选及旧 ID／规则／菜单默认兼容；迁移 030 保留已有逻辑偏好。完整质量门／474 项前端测试及当前开发窗口归组验收通过；实现提交 `88714b7`。
- [TASK-20261017-002](../tasks/completed/2026-10/TASK-20261017-002-river-provider-icon.md)：补齐 River 官方本地图标，保留品牌底色、比例与圆角尺寸，修复共享入口的通用图标回退。完整质量门／473 项前端测试及当前开发窗口深浅主题验收通过；实现提交 `288c748`。
- [TASK-20261017-001](../tasks/completed/2026-10/TASK-20261017-001-river-builtin-provider.md)：River 第十一家内置服务商，三款官方模型、账号目录同步、路由、原生 Chat／Responses 和 Messages 文本工具转换。完整质量门／472 项前端测试与隔离原生窗口验收通过；实现提交 `ad8ada2`。真实 Key、图片及长窗口仍待验证。
- [TASK-20261016-009](../tasks/completed/2026-10/TASK-20261016-009-google-subscription-quota.md)：Google Antigravity 真实分组额度、重置时间、共享缓存与可选模型浮层；真实只读查询返回两组四窗口／6 个型号，区分 3 个 Gemini Chat 适配与 3 个第三方待接入型号。完整质量门／469 项前端测试及开发窗口验收通过，未发送推理。实现提交 `662361b`。
- [TASK-20261016-008](../tasks/completed/2026-10/TASK-20261016-008-google-subscription-label.md)：修复 Google 提供商与配额卡片误标 ChatGPT / Codex，提供商／账号标签共用品牌选择，未知类型使用中性订阅标签。完整质量门／456 项前端测试及实际提供商页标签核对通过。实现提交 `0c5c10e`。
- [TASK-20261016-007](../tasks/completed/2026-10/TASK-20261016-007-google-antigravity-subscription.md)：独立 Google / Antigravity 订阅登录、DPAPI 凭证、真实模型发现、文本／工具 Chat JSON/SSE、路由与用量。完整质量门／452 项前端测试通过，协作真实授权后发现 14 个模型，固定账号调用 Gemini 2.5 Flash 返回 HTTP 200（输入 6／输出 1 Token），开发窗口视觉核对通过。实现提交 `80e6ba8`；官方剩余额度、其他协议及高级模型／长窗口仍待验证。
- [TASK-20261016-006](../tasks/completed/2026-10/TASK-20261016-006-claude-cli-model-picker.md) 修复 Claude CLI 只配置默认档位、未发布完整模型菜单；补齐显式菜单与受管刷新，保留加密备份和外部编辑保护。完整质量门／450 项前端测试、原生预览应用及 Claude Code 2.1.292 实际 18 模型菜单验证通过。实现提交 `c1ccced`；原 CLI 重启后生效，未发送上游推理请求。
- [TASK-20261016-005](../tasks/completed/2026-10/TASK-20261016-005-kimi-default-order-and-model-dedup.md) Kimi 普通／Code 订阅 Key × 国内／海外、默认计费／地区顺序与六款逻辑模型去重，旧配置／Claude ID 兼容、真实身份保留，订阅未知额度独立展示。完整质量门／449 项前端测试、原生三协议／流式集成及正常桌面设置／表单／深浅主题／960×600 验收通过。实现提交 `4337082`；真实订阅 Key／套餐及长窗口待验证。
- [TASK-20261016-004](../tasks/completed/2026-10/TASK-20261016-004-stepfun-default-billing-order.md) 阶跃星辰账号设置支持 Step Plan／API Key 默认顺序与同名模型去重，复用 MiMo 设置交互及候选筛选，偏好独立；旧通道／Claude ID／固定账号兼容。完整质量门／444 项前端测试、三协议集成及正常桌面保存／深浅主题／960×600 验收通过。实现提交 `6bbcc8e`。
- [TASK-20261016-003](../tasks/completed/2026-10/TASK-20261016-003-mimo-default-billing-order.md) MiMo 设置保存 Token Plan／API Key 默认使用顺序，同名模型统一发布；保留固定账号、服务商顺序、旧通道及 Claude 上下文 ID 兼容，失败不跨通道重试。完整质量门／443 项前端测试、三协议网关集成及正常桌面持久值／深浅主题／960×600 验收通过。实现提交 `90fdeb0`。
- [TASK-20261016-002](../tasks/completed/2026-10/TASK-20261016-002-mimo-account-settings.md) 小米 MiMo 账号页增加与 OpenAI 共用的设置入口和局部空面板；完整质量门／439 项前端测试及原生深浅主题、960×600 和关闭／焦点检查通过，开发窗口已更新。实现提交 `2b94ac0`。
- [TASK-20261015-010](../tasks/completed/2026-10/TASK-20261015-010-mimo-provider-access-info.md) 小米外层提供商卡片补充 Token Plan 入口和三集群 OpenAI／Anthropic 基础地址、个人／团队 Key 及模型范围，明确按量默认入口和探测范围；浮层不撑高卡片，账号表单共用地区常量。完整质量门／439 项前端测试及原生深浅主题最小窗口、布局和焦点检查通过。实现提交 `19ffc59`。
- [TASK-20261015-009](../tasks/completed/2026-10/TASK-20261015-009-sidebar-link-drag.md) 关闭侧栏链接／品牌图片默认拖放及导航文字选中，修复误拖出现标题／本地 URL 拖影；点击和键盘导航保持可用。完整质量门／433 项前端测试及原生展开／收起拖动验证通过。实现提交 `8461b1a`。
- [TASK-20261015-008](../tasks/completed/2026-10/TASK-20261015-008-agent-config-success-toast.md) 客户端配置保存成功改为弹窗顶部悬浮通知，5 秒收起、可手动关闭、悬停／聚焦暂停，脱离正文滚动且不改变保存状态。完整质量门／431 项前端测试、960×600 原生深浅主题与滚动验收通过；只写临时 Codex 验收夹具。实现提交 `2dfe07a`。
- [TASK-20261015-007](../tasks/completed/2026-10/TASK-20261015-007-mimo-token-plan.md) 小米 MiMo 普通／Token Plan、个人／团队 Key 与中国／新加坡／欧洲集群，账号单个／批量／编辑、原生三协议、目录／通道路由和当次计费归属。完整质量门／428 项前端测试通过。实现提交 `f5b0591`；官方剩余 Credits、真实套餐 Key／长窗口和原生桌面显示待验收。
- [TASK-20261015-006](../tasks/completed/2026-10/TASK-20261015-006-kimi-balance.md) Kimi 国内／海外普通 API 官方可用、代金券与现金余额，账号卡片／列表及配额展示、仪表盘资源分类，复用版本隔离和共享缓存。完整质量门／415 项前端测试通过。实现提交 `e4958db`；真实 Key／原生桌面显示待验收，Code 订阅额度未接入。
- [TASK-20261015-005](../tasks/completed/2026-10/TASK-20261015-005-subscription-login-dialog-ui.md) ChatGPT 登录弹窗品牌标题、授权方式卡片、固定操作区和状态面板，移除过时转发提示；完整质量门／408 项前端测试、原生深浅主题和 960×600 最小窗口通过，未触发真实授权。实现提交 `4086f19`。
- [TASK-20261015-004](../tasks/completed/2026-10/TASK-20261015-004-minimax-api-implementation.md) MiniMax 国内／海外 × 按量／订阅账号、原生文本三协议／思考／函数工具／SSE、目录与隔离路由、当次用量及官方订阅窗口；完整质量门／407 项前端测试、实际开发与隔离原生深浅主题通过。实现提交 `0014521`；普通余额、高级 Responses 工具及真实 Key／长窗口仍待验证。
- [TASK-20261015-003](../tasks/completed/2026-10/TASK-20261015-003-minimax-api-plan.md) MiniMax 国内／海外 × 按量／订阅接入规划，采用账号级选项和通道隔离；核对现行 `.cn` 域名、原生三协议、模型发现及订阅额度入口，保留旧域名／套餐和资源契约待验证项。规划提交 `199867a`，接入代码尚未实施。
- [TASK-20261015-002](../tasks/completed/2026-10/TASK-20261015-002-remove-agent-config-intro.md) 移除一键配置弹窗的两段通用说明及中英文孤立翻译，将可访问描述关联到现有重启提示；原生窗口和完整质量门／401 项前端测试通过。实现提交 `34f855f`。
- [TASK-20261014-017](../tasks/completed/2026-10/TASK-20261014-017-kimi-api-implementation.md) Kimi 四款现役模型、国内／海外账号配置、模型同步与地区路由、原生思考／工具／SSE／用量；K3 三协议、K2.7 Code／K2.6 Chat／Messages、高速版 Chat。完整质量门／401 项前端测试及原生深浅主题通过。实现提交 `a20b0ab`，真实 Key／长窗口待验证。
- [TASK-20261014-016](../tasks/completed/2026-10/TASK-20261014-016-stepfun-api-implementation.md) 阶跃星辰国内／海外 × 按量 API／Step Plan 四组合、账号选项、隔离路由、原生三协议及普通余额；国内人民币／海外币种待确认，完整质量门／397 项前端测试及原生深浅主题通过。实现提交 `77b11d5`，真实 Key／长窗口和 Step Plan 剩余查询待验证。
- [TASK-20261014-015](../tasks/completed/2026-10/TASK-20261014-015-stepfun-api-plan.md) 阶跃星辰国内／海外 × 按量 API／Step Plan 四组合规划，明确账号级选项、计费池隔离、原生三协议及余额／Credit 边界；官方资料和文档检查通过。规划提交 `3f3212d`，接入代码尚未实施。
- [TASK-20261014-014](../tasks/completed/2026-10/TASK-20261014-014-consolidate-worktrees.md) 最新 main 统一到原 OmniProxy 目录，清理六个附加工作树，保留 Git 历史／18 个分支／独有资料及 OmniMail-win；正常桌面开发版从唯一目录启动，构建、原生界面、热更新和健康接口验收通过。整理记录提交 `7e80c35`。
- [TASK-20261014-013](../tasks/completed/2026-10/TASK-20261014-013-provider-model-popover.md) 提供商模型列表改为浮层，保持当前与相邻卡片高度；移除小米两个 V2.5 旧模型，main 原生深浅主题／960 与 1717 px 及完整质量门／392 项前端测试通过。实现提交 `ac9d340`。
- [TASK-20261014-012](../tasks/completed/2026-10/TASK-20261014-012-accounts-overview-full-width.md) 账号总览弹性等宽网格，宽屏五列两行并填满可用宽度；窄窗口／字号缩放／末行对齐／原生窗口及完整质量门通过，详情连续列宽保持原样。实现提交 `6070f83`。

- [TASK-20261014-011](../tasks/completed/2026-10/TASK-20261014-011-xiaomi-mimo-api.md) 小米 MiMo 普通 API Key、五个对话模型、账号目录同步及原生三协议／SSE／思考／函数调用；完整质量门／386 项前端测试通过，合入 main 并正常桌面启动核对。实现提交 `184af39`；真实 Key 调用待验证。

- [TASK-20261014-008](../tasks/completed/2026-10/TASK-20261014-008-claude-desktop-shared-config.md) 修复共享目录选择与重新读取恢复基准；正常桌面启动开发版避开 Codex 文件重定向，真实文件更新为 3001／10 模型，Claude 重启后 Code／连接 healthy 已验收，最终 main 完整质量门通过。main 修复提交 `fa69dc6`。
- [TASK-20261014-007](../tasks/completed/2026-10/TASK-20261014-007-merge-agent-scrollbars-main.md) 滚动条优化合入本地 main，保留既有 Atria／Gemini 实现并统一任务编号；合并后完整质量门／384 项前端测试通过。合并提交 `b47dfa6`。
- [TASK-20261014-006](../tasks/completed/2026-10/TASK-20261014-006-agent-config-scrollbars.md) 一键配置弹窗正文与模型目录统一细圆角悬停滚动条，去掉系统箭头、固定占位；完整质量门和深浅主题原生显隐／独立滚动／拖动验收通过。实现提交 `b078db0`。
- [TASK-20261014-005](../tasks/completed/2026-10/TASK-20261014-005-merge-main-and-restart-dev.md) Gemini 与 Atria 图标合入本地 main，保留双方配额界面并消除任务编号冲突；完整质量门／384 项前端测试通过，已重新运行正常 task dev，原生图标和 Gemini 资源模块验收通过，3001 网关恢复运行。合并提交 `1311430`。
- [TASK-20261014-004](../tasks/completed/2026-10/TASK-20261014-004-atria-provider-icon.md) 补充 Atria 官方本地图标，识别已有官方 API 地址的自定义配置，统一提供商／账号／配额页面；完整质量门与深浅主题原生验收通过，Atria 额度查询维持未接入。实现提交 `b76af6a`。
- [TASK-20261014-003](../tasks/completed/2026-10/TASK-20261014-003-gemini-api-quota-implementation.md)：先重建最新开发环境，完成 Gemini Chat JSON/SSE、官方模型限制、用量和项目资源观察；真实 Flash-Lite 小请求、原生窗口及完整质量门／371 项前端测试通过。官方剩余资源与 Agent 桥接保留后续。实现提交 `bf050a2`。

- [TASK-20261014-002](../tasks/completed/2026-10/TASK-20261014-002-gemini-api-quota-plan.md)：Gemini API、用量、项目共享限流与官方额度的四阶段规划；明确只读 Cloud 授权、预付余额入口与 Agent 签名桥接边界；P1/P2 落地见 TASK-20261014-003。规划提交 `efb4972`。
- [TASK-20261014-001](../tasks/completed/2026-10/TASK-20261014-001-merge-atria-and-gpt-context.md)：Atria 与 GPT 长上下文两分支合入 main；保留预设目录与账号确认能力，冲突已解决，合并后完整质量门／369 项前端测试／生产构建通过。合并提交 `7dce1b0`，真实 Atria Key 调用仍待验收。
- [TASK-20261013-017](../tasks/completed/2026-10/TASK-20261013-017-atria-builtin-provider.md)：Atria 第十家内置提供商、原生三协议 HTTP／SSE、预设目录／路由与用量统计；分支质量门、369 项前端测试及隔离原生验收通过。实现提交 `015cd6a`，真实 Atria Key 调用尚未验证。
- [TASK-20261013-016](../tasks/completed/2026-10/TASK-20261013-016-gpt-subscription-long-context.md) 六款 GPT 900019 输入 token 实测通过、按授权版本保存 1M、补充 GPT-6.1 Sol；原生九项菜单已保存生效，DeepSeek 实际 1M、GPT 独立 850K 压缩阈值与完整质量门通过。Terra 过载／429 未确认，原生旧缓存的自动刷新仍有限制。实现提交 `cbd7176`。
- [TASK-20261013-015](../tasks/completed/2026-10/TASK-20261013-015-claude-desktop-context-picker.md) DeepSeek 默认仅 1M、旧默认升级与原生长上下文字段；菜单仅两个 DeepSeek 1M 选项，原生实际回复显示 49.4K / 1M，CLI 默认及完整质量门通过。实现提交 `7b02540`。
- [TASK-20261013-014](../tasks/completed/2026-10/TASK-20261013-014-deepseek-claude-context-and-requests.md) DeepSeek Claude Code 普通／1M 选项、beta Messages 与 system 提醒兼容，正文容量适配；真实四组合、默认工具、开发网关和完整质量门通过，Desktop 目录已更新。实现提交 `06a3378`。
- [TASK-20261013-013](../tasks/completed/2026-10/TASK-20261013-013-continuous-account-card-width.md) 账号详情与总览采用连续列宽，消除窗口拉宽跨断点时卡片突然缩小；37,914 次浏览器尺寸检查、原生窗口验收与完整质量门通过。实现提交 `6a5726d`。
- [TASK-20261013-012](../tasks/completed/2026-10/TASK-20261013-012-popover-scrollbars.md) 重置卡和 OpenAI 设置使用细圆角悬停滚动条，保留占位、默认隐藏、淡入淡出；完整质量门与深浅主题显隐／布局／拖拽原生验收通过。实现提交 `cfe1a8b`。
- [TASK-20261013-011](../tasks/completed/2026-10/TASK-20261013-011-openai-settings-popover.md) OpenAI 设置改为局部面板，自动激活开关直接持久保存生效，移除二次确认；完整质量门、隔离原生保存及深浅主题／最小窗口开发验收通过。实现提交 `f91ca15`。
- [TASK-20261013-010](../tasks/completed/2026-10/TASK-20261013-010-reset-credits-popover.md) 重置卡改为入口下方局部面板、取消整页遮罩、保留确认／核对及关闭保护；完整质量门与深浅主题／最小窗口原生验收通过。实现提交 `91fbea0`。
- [TASK-20261013-009](../tasks/completed/2026-10/TASK-20261013-009-codex-quota-auto-activation.md) 自动激活 Codex 额度窗口：默认关闭、明确保存授权、原账号最小消息、复查与周期持久去重；完整质量门与原生验收通过，真实设置保持关闭。实现提交 `3084778`。
- [TASK-20261013-008](../tasks/completed/2026-10/TASK-20261013-008-codex-websocket-settings.md) OpenAI 账号设置新增网关级 Codex WebSocket 开关，默认开启、持久保存、动态生效，保留客户端身份；完整质量门与原生验收通过。实现提交 `50b309c`。
- [TASK-20261013-007](../tasks/completed/2026-10/TASK-20261013-007-model-provider-priorities.md) 同名模型服务商优先级排序、旧偏好兼容迁移及配置弹窗；完整质量门、三服务商原生真实保存与开发窗口验收通过。实现提交 `baa1621`。
- [TASK-20261013-006](../tasks/completed/2026-10/TASK-20261013-006-routing-model-provider-views.md) 路由默认映射与模型目录增加模型／服务商双向视图，移除指定目录说明；完整质量门、深浅主题与最小窗口原生验收通过，开发窗口已更新。实现提交 `dda694d`。
- [TASK-20261013-005](../tasks/completed/2026-10/TASK-20261013-005-upgrade-wails-beta28.md) Wails Go／JS／CLI 统一升级 beta.28，CI 固定同版；完整质量门通过，原生“关于”页显示 beta.28，开发版保持运行。实现提交 `d4848c3`。
- [TASK-20261013-004](../tasks/completed/2026-10/TASK-20261013-004-integrate-app-icons.md) C「钴蓝汇聚」已接入桌面／任务栏、托盘及标题栏／侧栏／favicon；10 个 ICO 尺寸、完整质量门和原生验收通过，开发版保持运行。实现提交 `a001b14`。
- [TASK-20261013-003](../tasks/completed/2026-10/TASK-20261013-003-app-icon-design.md) 参考微软／Google／Adobe，完成三款图标提案、多尺寸 ICO 与深浅预览；用户选定 C「钴蓝汇聚」，接入见 TASK-20261013-004。设计提交 `119d24d`。
- [TASK-20261013-002](../tasks/completed/2026-10/TASK-20261013-002-sync-main-fix-dev-startup.md) 文档提交 `fdfd29e`、本地 main 快进同步及开发启动等待修复 `1ecb6bb`；完整质量门与普通 task dev 原生验收通过。
- [TASK-20261012-007](../tasks/completed/2026-10/TASK-20261012-007-commit-current-implementation.md) 按用户要求只提交当前代码快照：`44fdbc4`；537 个代码文件，文档保留工作区，实际对话 400 尚未修改。
- [TASK-20261012-006](../tasks/completed/2026-10/TASK-20261012-006-claude-desktop-gateway-activation.md) Claude Code Desktop 一键启用 3001 网关、原生请求兼容、稳定模型映射与实际 Code 免登录／无配置提醒验收；完整检查通过，未混合提交既有工作区改动。
- [TASK-20261012-005](../tasks/completed/2026-10/TASK-20261012-005-claude-desktop-detection-and-write.md) Claude 新旧包名检测、加密目录写入兼容与 Code 入口（补录）
- [TASK-20261012-004](../tasks/completed/2026-10/TASK-20261012-004-agent-configuration-reread.md) 重装后重新读取配置、保留新设置与加密备份历史（补录）
- [TASK-20261012-003](../tasks/completed/2026-10/TASK-20261012-003-agent-installation-progress.md) 下载和安装真实进度、阶段与终态核对（补录）
- [TASK-20261012-002](../tasks/completed/2026-10/TASK-20261012-002-agent-cards-and-installation.md) 本地 Agent 品牌卡片、详情配置与固定客户端安装（补录）
- TASK-20261012-001 Claude Code Desktop 显示名称统一（既有记录）

- TASK-20261011-001 路由页四个选项卡、移除顶栏说明、导航与状态保留及原生验收

- TASK-20261010-006 默认模型自动映射、每个模型服务商优先选择与实际请求／目录一致

- TASK-20261010-005 每个页面独立记录和恢复主内容滚动位置，兼容异步内容与历史导航

- TASK-20261010-004 统一模型目录、按客户端格式自动配置与目录更新／恢复

- TASK-20261010-003 配额卡片资源状态移到 API Key／套餐同行右侧

- TASK-20261010-002 网关停止时允许本地 Agent 配置，保留模型校验与调用前启动提示

- TASK-20261009-019 网关公共控制栏、四选项卡、路由定位、延迟加载与切换状态保留

- TASK-20261009-018 稳定网关卡片收展、按钮移动与详情排版，消除侧栏动画跳动

- TASK-20261009-017 重建仪表盘运行总览、独立时间桶统计、趋势／异常／资源／接入与原生验收

- TASK-20261009-016 提供商电源启停按钮，统一账号样式与深浅主题

- TASK-20261009-015 重启标准开发环境并原生确认新配额页，恢复网关及窗口状态

- TASK-20261009-014 配额页全局额度／余额概况、分组筛选、共享缓存与受控刷新

- TASK-20261009-013 标题栏语言入口仅显示图标，与主题按钮尺寸统一

- TASK-20261009-012 语言按钮点击展开中英文浮层菜单、选择标记与键盘操作

- TASK-20261009-011 语言选择移到标题栏主题按钮左侧，移除侧栏入口

- TASK-20261009-010 侧栏网关运行状态、端口、账号总数与共享启停控制

- TASK-20261009-009 全部 9 处下拉选框统一 Radix 主题菜单、空值／表单／键盘及边缘布局

- TASK-20261009-008 每个提供商／模型的独立 Token 累计、历史回填与用量页分组模型表

- TASK-20261009-007 代理输入／输出 Token 累计、账号删除保留历史、请求／日志关联、保留设置与 Team 双身份校验

- TASK-20261009-006 本地 Agent 配置与原会话保留、ChatGPT／DeepSeek 模型同步、Responses／Messages／WebSocket 转发

- TASK-20261009-005 API Key 状态同行右对齐、余额刷新旋转与全局字号设置

- TASK-20261009-004 DeepSeek 真实余额查询、精确金额／币种明细与刷新

- TASK-20261009-003 额度后台刷新保留内容、稳定布局与信息更新动画

- TASK-20261009-002 Codex 重置卡数量／详情、使用确认与持久化幂等核对

- TASK-20261009-001 额度剩余百分比、精简重置提示与全局 OpenAI 设置弹窗

- TASK-20261008-010 Codex 订阅真实额度查询、进度条／重置计时、紧凑时间与 OpenAI 空设置弹窗

- TASK-20261008-009 收起侧栏选中背景、图标居中与覆盖滚动轨道

- TASK-20261008-008 订阅账号 ID、首尾缩略提示与账号电源启停按钮

- TASK-20261008-007 订阅账号邮箱标题、套餐配色、图标操作与全局悬浮提示

- TASK-20261008-006 Codex 授权会话恢复、读取失败保留授权与真实账号登录验证

- TASK-20261008-005 ChatGPT / Codex 订阅账号授权与生命周期管理（推理待接入）

- TASK-20261008-004 实时运行日志页、筛选与安全导出

- TASK-20261008-003 Codex 与 Claude 客户端接入预览（协议待实现）

- TASK-20261008-002 大屏账号与提供商卡片最多四列

- TASK-20261008-001 滚动条与窗口边缘缩放区域分离

- TASK-20261007-005 精确匹配模型路由与管理页面

- TASK-20261007-004 DeepSeek 网关最小调用闭环（真实账号认证待验证）

- TASK-20261007-003 编辑账号名称与 API Key

- TASK-20261007-002 网关页面与接入准备（代理后端待接入）

- TASK-20261007-001 账号详情卡片与列表切换

- TASK-20261006-004 账号自动命名、批量添加与删除确认弹窗

- TASK-20261006-003 账号卡片固定高度与删除图标

- TASK-20261006-002 标题栏双击最大化与还原

- TASK-20260928-010 账号卡片滚动、厂商详情页与全局内容宽度

- TASK-20260928-009 使用弹窗添加提供商账号

- TASK-20260928-008 账号页面与 API Key 账号管理

- TASK-20260928-007 精简提供商页面说明文案

- TASK-20260928-006 测试结果悬浮提示
- TASK-20260928-005 使用真实提供商品牌图标
- TASK-20260928-004 内置提供商默认启用与自定义提供商
- TASK-20260928-003 九家提供商预设与配置管理
- TASK-20260928-002 Windows 凭证存储基础设施
- TASK-20260928-001 修复主界面滚动布局与滚动条交互
- TASK-20260926-008 开机启动与关闭到托盘设置
- TASK-20260926-007 按参考稿优化存储设置页面
- TASK-20260926-006 设置页数据存储占用图与完整目录统计
- TASK-20260926-005 为侧栏文字增加逐字收展动画
- TASK-20260926-004 修复侧栏收展时图标位移与垂直跳动
- TASK-20260926-003 恢复收缩侧栏的展开按钮并居中图标
- TASK-20260926-002 修复侧边栏展开时短暂出现滚动条
- TASK-20260926-001 自绘标题栏与亮暗模式
- TASK-20260924-007 About page (version, runtime info, update check)
- TASK-20260924-006 Settings page: data storage management
- TASK-20260924-005 Task Record workflow
- TASK-20260924-004 Migrate i18n to i18next + react-i18n
- TASK-20260924-003 Frontend i18n (Chinese/English)
- TASK-20260924-002 State file/function size limits in coding rules
- TASK-20260924-001 Project initialization foundation

## Known Issues

- Dashboard, Settings, About, Providers, Accounts, Quota, Gateway, and Routing have live Wails data.
  Gateway supports local DeepSeek text Chat Completions (JSON/SSE), lifecycle
  controls and configuration checks. Other feature pages remain
  placeholders until their backends land. See `docs/product/GATEWAY.md`.
- Routing persists exact model aliases and optional fixed accounts, previews
  configuration without reading credentials, and dynamically rewrites gateway
  model names and discovery. Targets currently support DeepSeek only.
- Nine built-in providers are enabled by default and can be switched off;
  custom OpenAI-compatible endpoints can be added. API Key accounts are stored
  locally; DeepSeek request forwarding is implemented. Other provider adapters
  are pending. OpenAI ChatGPT / Codex subscription login now supports browser
  and device authorization, isolated accounts, refresh and logout; subscription
  inference remains pending. Real user authorization and persisted account
  identity / plan have been verified.
  Per-account subscription quotas show official remaining percentages and
  reset times; the quota page groups subscription quotas and DeepSeek balances
  with shared caches and controlled refresh. Quota history remains pending.
  See `docs/product/SUBSCRIPTION.md`.
- Gateway uses one enabled DeepSeek account per request; scheduler, retries,
  failover, Token Plan authentication and balance queries are pending. Current
  live verification reached DeepSeek but returned HTTP 401; the user chose to
  configure a valid key and verify real responses later.
- Provider model names are curated examples rather than account-specific live
  results. The Test action checks network reachability and latency without
  authenticating or invoking a model.
- Logs displays bounded structured runtime records with batched Wails updates,
  filtering, pause/follow controls, copy and JSONL export. Historical log-file
  search remains pending. See `docs/product/LOGS.md`.
- Single instance is enforced per profile in `main()` before the configuration,
  database, migrations and logger are opened: a later launch signals the running
  instance, which shows and focuses its window, and the duplicate process exits
  0 without touching shared state. See TASK-20261111-001.
- Proxy HTTP integration tests cover the core flow with isolated providers;
  full desktop E2E (Playwright) remains pending.

## Next Steps

已完成自动验证：[Codex WebSocket 握手超时修复计划](PLAN-20261024-codex-websocket-handshake.md)，实际结果以 [TASK-20261024-019](../tasks/completed/2026-10/TASK-20261024-019-codex-websocket-handshake-repair.md) 为准；计划编写历史见 TASK-20261024-018。真实账号的 CLI／Desktop 实机握手与开关切换仍待用户验收，不将自动验证视为实机修复完成。

1. Connect Codex subscription inference and the Responses gateway using the
   verified subscription account authorization.
2. Add Claude CLI/Desktop Code protocol support and verify DeepSeek with a
   valid stored key.
3. Account scheduler (eligibility, health, cooldown, retry) and automatic
   failover.
4. Expand request-history and usage capabilities, then historical log search.
