-- Antigravity CLI 不再单独累计用量：CLI 请求本来就在 request_records 与
-- usage_totals／usage_buckets 里，这张只覆盖 CLI 的台账与用量页卡片是重复记录。
-- 迁移 056 保持原样（只追加迁移），这里删除不再使用的表。
DROP TABLE IF EXISTS usage_client_totals;
