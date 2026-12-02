package routing

import (
	"context"
	"fmt"
	"slices"
	"time"

	core "omniproxy/internal/core/routing"
)

const maxDisabledModels = 1000

// disabledModels 返回被关闭的客户端可见模型 ID；缺少记录表示默认开启。
func (s *Service) disabledModels(ctx context.Context) (map[string]bool, error) {
	if s.db == nil {
		return nil, fmt.Errorf("routing: configuration unavailable")
	}
	rows, err := s.db.QueryContext(ctx, `SELECT model FROM model_exposure ORDER BY model COLLATE BINARY LIMIT ?`, maxDisabledModels+1)
	if err != nil {
		return nil, fmt.Errorf("routing: configuration unavailable")
	}
	defer rows.Close()
	items := make(map[string]bool)
	for rows.Next() {
		var model string
		if rows.Scan(&model) != nil || !core.ValidModel(model) {
			return nil, fmt.Errorf("routing: configuration unavailable")
		}
		items[model] = true
	}
	if rows.Err() != nil {
		return nil, fmt.Errorf("routing: configuration unavailable")
	}
	if len(items) > maxDisabledModels {
		return nil, ErrLimitReached
	}
	return items, nil
}

// SetModelEnabled 关闭或重新开启一个客户端可见模型。
//
// 只记录被关闭的 ID，开启就是删除记录；键是客户端可见模型 ID，因此聚合模式的
// 裸模型名与独立模式的装饰模型名各自独立保存。只接受当前模式下确实会发布的 ID，
// 避免写入无法再解析的历史字符串。
func (s *Service) SetModelEnabled(ctx context.Context, model string, enabled bool) error {
	if !core.ValidModel(model) {
		return ErrInvalidInput
	}
	data, err := s.snapshot(ctx)
	if err != nil {
		return err
	}
	if !slices.Contains(publishedModelIDs(data), model) {
		return ErrInvalidInput
	}
	if enabled {
		if _, err := s.db.ExecContext(ctx, `DELETE FROM model_exposure WHERE model=?`, model); err != nil {
			return fmt.Errorf("routing: save failed")
		}
		return nil
	}
	var count, existing int
	if s.db.QueryRowContext(ctx, `SELECT COUNT(*),COUNT(CASE WHEN model=? THEN 1 END) FROM model_exposure`, model).Scan(&count, &existing) != nil {
		return fmt.Errorf("routing: save failed")
	}
	if count >= maxDisabledModels && existing == 0 {
		return ErrLimitReached
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if _, err := s.db.ExecContext(ctx, `INSERT INTO model_exposure(model,created_at,updated_at) VALUES(?,?,?) ON CONFLICT(model) DO UPDATE SET updated_at=excluded.updated_at`, model, now, now); err != nil {
		return fmt.Errorf("routing: save failed")
	}
	return nil
}
