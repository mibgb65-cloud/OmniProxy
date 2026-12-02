-- 路由模式：aggregate 把不同服务商的同名模型聚合成一个客户端可见模型；
-- independent 让每个服务商的模型各自成为一行，客户端可见 ID 带服务商名。
CREATE TABLE routing_settings (
    id   INTEGER PRIMARY KEY CHECK (id = 1),
    mode TEXT NOT NULL DEFAULT 'aggregate' CHECK (mode IN ('aggregate', 'independent'))
);

INSERT INTO routing_settings (id, mode) VALUES (1, 'aggregate');

-- 只保存被关闭的客户端可见模型 ID；删除行即恢复默认开启。
-- 键就是客户端可见的模型 ID，因此聚合模式的 ID 与独立模式的装饰 ID 各自独立保存。
CREATE TABLE model_exposure (
    model      TEXT PRIMARY KEY CHECK (length(model) BETWEEN 1 AND 128),
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);
