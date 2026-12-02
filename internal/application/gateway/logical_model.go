package gateway

import (
	catalog "omniproxy/internal/core/modelcatalog"
)

// logicalID 返回目录条目的逻辑模型 ID。
//
// 独立路由模式把客户端可见 ID 装饰成 “模型(服务商)”，而家族与档位只由模型本身
// 表达（…-high／…-low），因此所有前缀／后缀判断都必须按逻辑 ID 进行，改写目标
// 仍使用条目自己的 ID，才能把请求固定到对应服务商。
func logicalID(entry catalog.Entry) string {
	if entry.LogicalID != "" {
		return entry.LogicalID
	}
	return entry.ID
}

// logicalModelOf 把客户端发来的可见 ID 换成目录里的逻辑模型 ID；未知 ID 原样返回。
func logicalModelOf(entries []catalog.Entry, model string) string {
	for _, entry := range entries {
		if entry.ID == model {
			return logicalID(entry)
		}
	}
	return model
}
