# TASK-20261217-001: 修复 agy 新版体积超过上限导致 Google 订阅登录报客户端不兼容

## Status

Completed

## Created

2026-12-17 20:15（Asia/Singapore）

## Request

> 截图：账号 → Google 账号 →「登录 Google AI 订阅」弹窗报错
> 「无法识别本机 Antigravity 客户端配置，请检查官方组件版本。」
> 用户确认：「需要你进行修复这个问题」。

## Goal

本机已安装的官方 `agy`（1.5.31）能被 `InstalledOAuthConfig()` 正常识别，
Google AI 订阅登录不再因组件体积上限被误判为 `client_incompatible`。

## Background

本机只读核对：

- `agy.exe` 位于 `C:\Users\mimanchi\AppData\Local\agy\bin\agy.exe`，版本 `1.5.31`，
  大小 `308,200,680` 字节（约 293.9 MiB）。
- 二进制内包含预期的 `desktopClientID`，且包含指纹
  `1d2f041093fd95aa8995a038c711d50a7960da09a505381c09a745d6ad0ecc60` 对应的
  `GOCSPX-…` 客户端密钥。
- `internal/provider/antigravity/oauth_config.go` 的 `InstalledOAuthConfig()` 在扫描前
  以 `info.Size() > 256<<20` 直接返回 `client_incompatible`；`readOAuthConfig()` 的
  读取循环同样以 256 MiB 为界。新版官方 `agy` 体积已超过该上限。

## Scope

- 调整 `internal/provider/antigravity/oauth_config.go` 的组件大小上限与读取边界，
  使其覆盖当前官方 `agy` 体积，同时保留有界读取。
- 补充/运行针对真实已安装组件的验证。
- 更新 `docs/product/GOOGLE_SUBSCRIPTION.md` 中关于已验证版本与有界读取的说明。
- 更新任务记录并提交。

## Out of Scope

- 不改变 OAuth 客户端 ID、配置指纹校验或授权流程。
- 不自动安装或升级 `agy`。
- 不处理界面文案或其他 Antigravity 功能。

## Existing Behavior

`agy` 体积超过 256 MiB 时，登录在读取 OAuth 配置前即失败，界面显示
「无法识别本机 Antigravity 客户端配置，请检查官方组件版本。」

## Expected Behavior

`agy 1.5.31` 等新版官方组件体积在放宽后的上限内时，能够扫描并识别出预期的
客户端 ID 与密钥指纹；配置不匹配或缺失时仍返回 `client_incompatible`。

---

# Analysis

## Related Modules

- `internal/provider/antigravity/oauth_config.go`
- `internal/provider/antigravity/client_test.go`

## Dependencies

N/A

## Risks

- 上限放宽会增加首次登录时读取二进制文件的字节数（约 294 MiB，顺序只读一次），
  仍保留有界扫描与 1 GiB 硬上限。
- 指纹校验不变，不会接受非预期客户端配置。

---

# Implementation Plan

1. 在 `oauth_config.go` 引入命名常量作为组件大小与扫描上限（1 GiB），替换两处 256 MiB。
2. 用 `OMNIPROXY_TEST_AGY_CONFIG=1` 针对本机 `agy 1.5.31` 验证识别成功。
3. 更新 `GOOGLE_SUBSCRIPTION.md` 相关描述。
4. 运行 `task verify`，填写任务记录并提交。

---

# Progress

- 2026-12-17 20:16 定位根因：`agy 1.5.31` 体积 308,200,680 字节超过旧 256 MiB 上限；
  二进制内的客户端 ID 与配置指纹均与代码一致。
- 2026-12-17 20:18 引入 `minInstalledComponentBytes`／`maxInstalledComponentBytes`
  （1 GiB）替换两处 256 MiB，并补充体积边界测试；本机 `OMNIPROXY_TEST_AGY_CONFIG=1`
  组件识别测试通过。
- 2026-12-17 20:22 `task verify` EXIT=0（前端 165 文件／1017 项、Go 全部包、Windows 构建）。

---

# Implementation Result

## Changes

实际完成：

- `internal/provider/antigravity/oauth_config.go`：新增
  `minInstalledComponentBytes = 1024`、`maxInstalledComponentBytes = 1 << 30` 与
  `validInstalledComponentSize()`；`InstalledOAuthConfig()` 的大小校验和
  `readOAuthConfig()` 的有界扫描统一使用新上限。客户端 ID 与配置指纹校验不变。
- `internal/provider/antigravity/client_test.go`：补充体积边界用例（256 MiB+1 与当前
  308,200,680 字节应接受，1 GiB+1 与过小文件应拒绝）。
- `docs/product/GOOGLE_SUBSCRIPTION.md`：更新已验证 `agy` 版本为 1.5.31、读取上限
  1 GiB，并记录本次验证。

## Files Changed

- `internal/provider/antigravity/oauth_config.go`
- `internal/provider/antigravity/client_test.go`
- `docs/product/GOOGLE_SUBSCRIPTION.md`

## Technical Notes

- 指纹 `1d2f0410…` 对应的 `GOCSPX-…` 在 `agy 1.5.31` 中仍然存在，问题仅是体积上限，
  因此不需要修改客户端 ID 或指纹。
- 首次登录会顺序只读约 294 MiB 的 `agy` 二进制，仍保留 1 GiB 硬上限，不执行程序。

---

# Verification

## Tests

- [x] Unit Tests（`go test ./internal/provider/antigravity -run TestOAuthConfigBoundariesAndInstalledComponent`，含 `OMNIPROXY_TEST_AGY_CONFIG=1` 真机组件识别）
- [ ] Integration Tests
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
OMNIPROXY_TEST_AGY_CONFIG=1 go test ./internal/provider/antigravity -run TestOAuthConfigBoundariesAndInstalledComponent -v
PASS

task verify
EXIT=0（前端 165 文件／1017 项测试、Go 全部包、Windows production 构建）
```

未执行真实 Google 账号授权流程，仅验证本机组件配置可被识别。

---

# Documentation

检查是否更新：

- [x] PRD（`docs/product/GOOGLE_SUBSCRIPTION.md`）
- [ ] Architecture
- [ ] Tech Stack
- [ ] Coding Rules
- [ ] Testing
- [ ] Build
- [ ] ADR
- [ ] CURRENT

---

# Deviations

None.

---

# Git

## Commit

```text
e816b728d fix(provider): accept current agy component size for OAuth config
```

---

# Result

`agy 1.5.31` 的 OAuth 桌面客户端配置现在可被 OmniProxy 正常识别，不再因超过
256 MiB 体积上限报 `client_incompatible`。

---

# Completed

2026-12-17 20:32
