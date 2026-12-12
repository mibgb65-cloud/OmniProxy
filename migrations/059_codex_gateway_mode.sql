-- 原有接入保留多服务商范围，切换 Codex 模式不改全局路由或账号轮换偏好。
ALTER TABLE codex_settings ADD COLUMN gateway_mode TEXT NOT NULL DEFAULT 'all'
    CHECK (gateway_mode IN ('official', 'all'));
