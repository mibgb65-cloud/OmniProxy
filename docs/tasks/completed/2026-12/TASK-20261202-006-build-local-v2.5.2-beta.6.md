# TASK-20261202-006: 构建 v2.5.2-beta.6 本地生产安装包

## Status

Completed

## Created

2026-12-02 19:15（Asia/Singapore）

## Request

用户安装 Beta.5 后反馈：独立路由模式下 Antigravity 客户端无法识别推理强度，并指出 Claude 5.5
型号未接入。修复提交 `887a2622` 后需要新的本地 Beta 覆盖更新包。

## Goal

交付包含 [TASK-20261202-005](../completed/2026-12/TASK-20261202-005-antigravity-effort-and-claude-models.md)
的 Windows amd64 Beta 安装包及 SHA256；不代为安装、启动、打标签、推送或公开发布。

## Scope

- 版本同步为 `2.5.2-beta.6`（应用、前端、Windows 资源）。
- 新增中英发布说明，同步 `v2.5.2` 正式版草稿。
- 运行 `scripts/build-release.ps1`：完整质量门、NSIS 打包、Windows 版本资源与 SHA256 校验。
- 回填任务记录与 `docs/plans/CURRENT.md`。

## Out of Scope

- 不安装、不启动应用；不创建或推送版本标签。
- 未使用真实 Google 账号复放 Claude 5.5 请求（由用户本机验收）。

## Analysis

- 修复提交 `887a2622` 已在 `main`；上游本地更新包为 `v2.5.2-beta.5`。
- 本版本无新增数据库迁移，迁移版本保持 `057`；覆盖安装保留现有数据与路由模式。
- 升级后 Google 订阅目录会在启动时自动重新同步，Claude／GPT-OSS 型号由此进入目录。

---

# Implementation Plan

1. 同步版本为 `2.5.2-beta.6`，补中英发布说明并提交。
2. 运行 `scripts/build-release.ps1` 完成质量门、打包、版本资源与 SHA256 校验。
3. 回填任务记录与看板，提交归档。

---

# Progress

- 已创建任务记录，版本与发布说明提交为 `c9268cc4`。
- `scripts/build-release.ps1` 一次通过：完整质量门、NSIS 打包、Windows 版本资源与发布资产校验。
- `build/windows/info.json` 由脚本重写后带 CRLF，已按仓库规定改回 LF 再提交。

---

# Implementation Result

- 本地 Windows amd64 生产安装包：
  `release-assets/v2.5.2-beta.6/OmniProxy-Setup-v2.5.2-beta.6-windows-amd64.exe`
  （21,703,441 字节），附同名 `.sha256`。安装器未签名（`NotSigned`）。
- SHA256：`ca1c405d92f73997632b38f38ed1267d7b52c9d15176b9b3b785b9b59d756a20`（独立复算一致）。
- 应用与前端版本 `2.5.2-beta.6`，Windows 数字资源 `2.5.2.0`，NSIS 基础版本 `2.5.2`。
- 包含 [TASK-20261202-005](../completed/2026-12/TASK-20261202-005-antigravity-effort-and-claude-models.md)：
  Antigravity 通道原始模型 ID、档位以型号为准、Claude／GPT-OSS 按模型族接入。
- 无新增数据库迁移，迁移版本保持 `057`。

## Local Upgrade

1. 托盘完全退出旧版并备份数据目录，覆盖安装到原程序目录并保留数据位置。
2. 「关于」确认 `2.5.2-beta.6`；Google 账号卡在目录同步后于「网关支持」区看到 Claude 5.5 型号。
3. 完全退出并重启 Antigravity，选择 Claude 或 Gemini 的 `(High)／(Low)／(Medium)` 行，
   在「请求」确认推理档位与模型名一致。
4. 若默认模型仍是旧装饰 ID，重新应用一次「网关 → Antigravity」接入。

---

# Verification

## Tests

- [x] Unit Tests：Go 全量（`task verify` 内）
- [x] Integration Tests：N/A（本任务不新增集成测试）
- [x] E2E Tests：N/A（真实安装与订阅请求由用户本机验收）

## Quality Checks

- [x] Format
- [x] Lint
- [x] Type Check
- [x] Test
- [x] Build
- [x] Verify

## Verification Result

```text
pwsh -File scripts/build-release.ps1 -Version v2.5.2-beta.6 -OutputDirectory release-assets/v2.5.2-beta.6
EXIT=0
```

- 日志 `.gotmp/release-v2.5.2-beta.6.log`：格式检查、`go vet`、`staticcheck`、ESLint（2 条既有警告）、
  类型检查、Go 全量、Vitest `166 passed (166)` / `1016 passed (1016)`、Windows 生产编译、
  NSIS 打包、Windows 版本资源校验、发布资产校验。
- 独立复算安装包 SHA256 与 `.sha256` 一致；安装器状态 `NotSigned`。
- 未运行安装器或应用，未打标签、推送或公开发布。

---

# Documentation

- [x] `docs/releases/v2.5.2-beta.6.md`
- [x] `docs/releases/v2.5.2.md`
- [x] `docs/plans/CURRENT.md`

---

# Deviations

- `scripts/set-release-version.ps1` 重写 `build/windows/info.json` 时产生 CRLF，提交前已改回 LF。

---

# Git

## Commit

```text
887a2622 fix(antigravity): keep original model ids and connect claude/gpt-oss families
c9268cc4 chore(release): prepare v2.5.2-beta.6 local production build
```

---

# Result

本地 Beta.6 安装包已交付，等待用户覆盖更新后确认 Antigravity 推理档位与 Claude 5.5 型号。

---

# Completed

2026-12-02 19:25（Asia/Singapore）

