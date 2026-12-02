package routing

import (
	"context"
	"errors"
)

// Mode 是全局路由模式。
type Mode string

const (
	// ModeAggregate 把不同服务商的同名模型聚合成一个客户端可见模型，由网关在服务商间切换。
	ModeAggregate Mode = "aggregate"
	// ModeIndependent 让每个服务商的模型各自成为一行，客户端可见 ID 带 `(服务商名)`。
	ModeIndependent Mode = "independent"
)

func validMode(mode Mode) bool { return mode == ModeAggregate || mode == ModeIndependent }

// GetMode 读取全局路由模式；缺失或损坏时明确失败，不静默退回某个模式。
func (s *Service) GetMode(ctx context.Context) (Mode, error) {
	var mode string
	if s.db == nil || s.db.QueryRowContext(ctx, `SELECT mode FROM routing_settings WHERE id=1`).Scan(&mode) != nil || !validMode(Mode(mode)) {
		return "", errors.New("routing: settings_unavailable")
	}
	return Mode(mode), nil
}

// SetMode 保存全局路由模式；下一次解析与目录刷新立即使用新模式。
func (s *Service) SetMode(ctx context.Context, mode string) (Mode, error) {
	if !validMode(Mode(mode)) {
		return "", ErrInvalidInput
	}
	if s.db == nil {
		return "", errors.New("routing: settings_unavailable")
	}
	result, err := s.db.ExecContext(ctx, `UPDATE routing_settings SET mode=? WHERE id=1`, mode)
	if err != nil {
		return "", errors.New("routing: save failed")
	}
	count, err := result.RowsAffected()
	if err != nil || count != 1 {
		return "", errors.New("routing: save failed")
	}
	return s.GetMode(ctx)
}
