# TASK-20261224-001: 跨电脑加密迁移包（导出与导入）

## Status

Completed

## Created

2026-12-24 15:53

## Request

用户希望在新电脑安装 OmniProxy 后整体迁移账号、登录态与配置，不想逐个重新登录。
用户确认的方案：

- 导出单个口令加密迁移包；默认一起迁移用量/请求历史，请求正文默认不带（可勾选）。
- 新电脑导入默认「合并、跳过重复账号」。
- 接受口令加密的单文件方案。

## Goal

在旧电脑导出单个口令加密的迁移包，在新电脑导入后账号、凭证与配置继续可用，
无需逐个重新登录；Codex 隔离订阅账号转换为网关自管登录，不依赖新电脑的
Codex CLI/keyring。

## Background

- 账号凭证全部通过当前 Windows 用户范围的 DPAPI 保存在数据目录 `credentials/`，
  换机或换用户无法解密（ADR-002）。
- Codex 隔离订阅登录的令牌在 Windows 凭据管理器 / `%LOCALAPPDATA%/OmniProxy-CodexAuth/`
  下按本机路径哈希定位，不在数据目录内。
- 客户端配置备份（`agent_backups` 等）与 `applied_hash` 绑定本机路径，不应迁移。
- 已有 `legacyimport` 与 `agentconfig` 的加密备份模式可复用；`filippo.io/age`
  已是现有依赖，可提供口令加密（scrypt）。

## Scope

- 新增 `internal/application/migration`：导出/导入迁移包、口令校验、流式 tar + age 加密、
  逐表逻辑快照、账号凭证解密/重新保护、Codex 隔离登录转换、重复账号跳过。
- 迁移范围：providers、accounts 与全部账号凭证、配置表（路由/模型偏好/设置/代理等）、
  受管客户端接入 Key（不含客户端配置备份与已应用状态）、用量与请求历史（默认包含）、
  请求正文（可选，默认不包含）。
- Wails 绑定：导出（原生保存对话框）、选择迁移包、预览、导入。
- 前端「设置 → 存储」页新增迁移卡片（中英文 i18n）与组件测试。
- 新 ADR 与产品/架构文档、任务记录、`CURRENT.md` 更新。

## Out of Scope

- 不迁移日志、缓存、更新包、`app.json` 本机数据目录、客户端配置备份/已应用状态。
- 不做云同步或自动后台迁移。
- 不迁移订阅额度显示快照、重置操作记录、自动激活观察等临时运行状态。
- 不修改旧电脑上的任何数据或客户端配置。

## Existing Behavior

- 仅能通过复制数据目录尝试迁移，但 DPAPI 密文换机后无法解密；Codex 隔离登录令牌
  位于本机缓存/凭据管理器，复制无效。
- 账号需要在新电脑逐个重新创建或重新登录。

## Expected Behavior

- 旧电脑输入口令（至少 12 个字符）导出单个 `.omnimigrate` 文件；导出结果报告账号数、
  跳过数与警告，不泄露密钥到日志或界面。
- 新电脑选择文件、输入口令预览：显示账号数、重复/可导入数量、历史是否包含、包来源版本。
- 确认导入后：新机器用 DPAPI 重新加密保存凭证；重复账号（API Key 指纹或官方账号 ID）
  跳过且不覆盖；配置合并导入；目标已有用量历史时跳过历史导入并说明。
- Codex 隔离订阅账号导入为 `codex_auth_json` 网关自管账号，导入后无需再登录。
- 导入失败可重试；失败回滚新建的凭据文件与数据库事务。
- 请求正文默认不导出；勾选后随包迁移。

---

# Analysis

## Related Modules

- `internal/infrastructure/credential`（DPAPI 凭据存储）
- `internal/application/account`（账号元数据与各认证类型凭证读取）
- `internal/application/legacyimport`（预览/确认/逐项结果模式）
- `internal/application/agentconfig`（`agent_connections` 接入 Key）
- `internal/infrastructure/codex`（隔离登录读取 `UseClientAuth`）
- `internal/provider/{antigravity,workbuddyai,dumate}`（凭证结构校验）
- `internal/transport/wails`（原生文件对话框与绑定）
- `frontend/src/features/settings`、`frontend/src/services`、`frontend/src/i18n`

## Dependencies

- 无新增依赖：使用现有 `filippo.io/age`、标准库 `archive/tar`、`database/sql`。

## Risks

- 迁移包内含等价明文凭证，必须口令加密、内存处理、不写临时明文、不记日志。
- 新机器 `credential_ref` 改变会影响 `account_catalog_versions`，需要把导入的
  `account_models` 版本重绑到新引用。
- 两台机器同时使用同一订阅账号可能因 refresh token 轮换互相顶掉，需在界面提示。
- 跨应用版本导入需按列名交集和包版本校验，避免旧/新 schema 导致失败。

---

# Implementation Plan

1. 新增 `internal/application/migration`：
   - `manifest.go`：格式/版本、导出选项、预览/结果类型、口令校验。
   - `export.go`：一致性读事务、tar + age 流式写入、逐表 NDJSON、账号凭证导出与
     Codex 隔离登录转换、跳过/警告报告。
   - `import.go`：读取清单、重复账号检测、凭据重新保护、配置与历史导入、失败回滚。
   - `tables.go`：迁移表白名单、导入顺序与特殊表处理。
2. Wails 绑定与原生保存/打开对话框；导入成功后触发目录同步与客户端目录刷新。
3. 前端迁移卡片、服务与查询失效、中英文文案与组件测试。
4. 单元/集成测试：口令错误、重复跳过、凭证重保护、Codex 隔离转换、历史跳过、
   请求正文开关、回滚与恶意/损坏包边界。
5. 新增 ADR-033、产品与架构文档、`CURRENT.md`；运行 `task verify` 并提交。

---

# Progress

- 2026-12-24 15:53：建立任务记录，完成现有凭证/订阅/导入与前端绑定分析。
- 2026-12-24 16:00：实现 `application/migration` 导出/预览/导入、逐表逻辑快照、凭证重新保护与回滚。
- 2026-12-24 16:10：接入 Wails 绑定与原生保存/打开对话框，补充跨 profile DPAPI 集成测试。
- 2026-12-24 16:15：重新生成绑定，新增前端迁移卡片、服务、中英文文案与组件测试。
- 2026-12-24 16:19：`task verify` 通过（EXIT=0）；随后修正未用函数与若干清理细节并复测通过。

---

# Implementation Result

## Changes

- 新增 `internal/application/migration`：
  - `Export`：一致性逐表读取，写入 `age`（scrypt 口令）加密的长度前缀分帧流；清单、providers、
    账号（含解密后的凭证与 Codex 隔离订阅转换）、受管客户端接入 Key、配置表、用量历史与可选请求正文。
  - `Preview`：只解密清单与账号元数据，按目标身份统计可导入／重复／ID 冲突／不支持，并提示目标是否已有历史。
  - `Import`：单事务按主键合并配置，按身份跳过重复账号，使用目标机器 `credential.Store.Put` 重新保护凭证；
    `account_models` 版本重绑到新凭据引用；目标已有用量历史时跳过历史导入；失败回滚并清理新建凭据文件。
- Wails 绑定：`ExportMigration`、`SelectMigrationFile`、`PreviewMigrationPackage`、`ImportMigrationPackage`，
  原生保存／打开 `.omnimigrate` 对话框；导入成功后触发目录与客户端目录刷新。
- 前端：设置 → 数据存储新增「迁移到新电脑」卡片（导出表单、导入预览/确认表单、状态与错误映射），
  新增 `services/migration.ts`、`use-migration.ts` 与中英文 i18n 模块。
- 文档：新增 ADR-033、`docs/product/MIGRATION.md`，更新 OVERVIEW、PRD、PRIVACY、ADR 索引与 CURRENT。

## Files Changed

- `internal/application/migration/*.go`（实现与测试）
- `internal/transport/wails/migration.go`、`migration_events.go`、`migration_windows_test.go`、`app.go`
- `frontend/src/features/settings/migration-*.tsx`、`use-migration.ts`、`migration-card.test.tsx`
- `frontend/src/services/migration.ts`、`frontend/src/i18n/locales/migration-{zh,en}.ts`
- `frontend/bindings/omniproxy/internal/application/migration/*`、`transport/wails/appservice.ts`
- `docs/decisions/ADR-033-cross-device-migration-package.md`、`docs/product/MIGRATION.md` 等文档

## Technical Notes

- 包内不含明文临时文件：`age.Encrypt` 直接写入同目录临时文件，关闭并同步后再重命名。
- 单连接 SQLite 下导出账号时先关闭账号元数据游标，再调用账号服务读取凭证，避免游标占用连接导致阻塞。
- 重复账号按 API Key 指纹（provider + key 的 SHA-256）或官方账号 ID 判定；重复导入时路由 `account_id` 重映射到已有账号。
- `proxy_settings` 密码在重新导入相同值时复用原引用，避免重复写凭据；替换时提交后清理旧引用。
- 不迁移日志、缓存、更新包、`app.json`、`agent_backups`/`agent_catalog_backups`/`agent_backup_history`/`agent_desktop_activation`
  及额度快照、重置操作记录等临时运行状态。

---

# Verification

## Tests

- [x] Unit Tests
- [x] Integration Tests
- [ ] E2E Tests

## Quality Checks

- [x] Format
- [x] Lint
- [x] Type Check
- [x] Test
- [x] Build
- [x] Verify

## Verification Result

```text
task verify
PASS (EXIT=0)
format:check  gofmt / prettier 通过
lint          go vet / staticcheck / eslint 通过
typecheck     tsc --noEmit 通过
test          Go 全包通过；前端 167 files / 1024 tests passed
build         wails3 Windows production 构建通过
```

定向测试：`go test ./internal/application/migration ./internal/transport/wails -run 'Migration|Passphrase|Preview|Import|Export|CodexIsolated' -count=1`
与 `pnpm vitest run src/features/settings/migration-card.test.tsx src/i18n/i18n.test.ts` 均通过。

---

# Documentation

- [x] PRD（`docs/product/PRD.md`）
- [x] Architecture（`docs/architecture/OVERVIEW.md`）
- [ ] Tech Stack
- [ ] Coding Rules
- [ ] Testing
- [ ] Build
- [x] ADR（ADR-033、`docs/decisions/README.md`）
- [x] CURRENT（`docs/plans/CURRENT.md`）
- [x] 产品说明 `docs/product/MIGRATION.md`、`PRIVACY.md`

---

# Deviations

- 原计划：使用 `tar` 包裹流式记录。
- 实际方案：使用长度前缀分帧流（清单／段落／行）包裹在 `age` 加密流中。
- 改变原因：`tar` 需要预先知道每个条目大小，大体积请求正文需要整表缓冲；分帧流可逐行写入，
  ADR-033 已同步为分帧描述。

---

# Git

## Commit

```text
d144f3077 feat(migration): add encrypted cross-device migration package
```

---

# Result

已实现跨电脑迁移包：旧电脑口令加密导出账号凭证、配置、客户端接入 Key、用量与请求历史（请求正文可选），
新电脑预览后合并导入并重新用本机 DPAPI 保护凭证；重复账号跳过、Codex 隔离订阅转为网关自管、
历史冲突跳过与失败回滚均有测试覆盖，`task verify` 通过。

---

# Completed

2026-12-24 16:27
