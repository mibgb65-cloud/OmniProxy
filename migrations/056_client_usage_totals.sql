-- 按已鉴权的客户端累计用量，不随请求明细淘汰。仅从启用后开始记录。
CREATE TABLE usage_client_totals (
    client_id       TEXT PRIMARY KEY NOT NULL,
    requests        INTEGER NOT NULL DEFAULT 0,
    input_tokens    INTEGER NOT NULL DEFAULT 0,
    output_tokens   INTEGER NOT NULL DEFAULT 0,
    completed_usage INTEGER NOT NULL DEFAULT 0,
    input_known     INTEGER NOT NULL DEFAULT 0,
    output_known    INTEGER NOT NULL DEFAULT 0,
    cached_tokens   INTEGER NOT NULL DEFAULT 0,
    cached_known    INTEGER NOT NULL DEFAULT 0
);
