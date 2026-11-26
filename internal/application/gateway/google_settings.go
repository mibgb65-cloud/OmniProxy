package gateway

import (
	"context"
	"database/sql"

	"omniproxy/internal/core/proxy"
)

// GoogleSettings 是 Google AI 订阅账号的接入设置，不包含凭据或消息内容。
type GoogleSettings struct {
	AccountRotationMode       string `json:"accountRotationMode"`
	PreferredSubscriptionTier string `json:"preferredSubscriptionTier"`
}

const noPreferredGoogleTier = "none"

func validGoogleSettings(value GoogleSettings) bool {
	return validRotationMode(value.AccountRotationMode) && validPreferredGoogleTier(value.PreferredSubscriptionTier)
}

func validPreferredGoogleTier(tier string) bool {
	switch tier {
	case noPreferredGoogleTier, "g1-ultra-tier", "g1-ultra-lite-tier", "g1-pro-tier", "g1-free-tier":
		return true
	default:
		return false
	}
}

// GoogleSettingsService 持久化非敏感开关，不读取或修改账号授权。
type GoogleSettingsService struct{ db *sql.DB }

// NewGoogleSettingsService 创建独立于桌面适配的设置服务。
func NewGoogleSettingsService(db *sql.DB) *GoogleSettingsService {
	return &GoogleSettingsService{db: db}
}

// Read 一次读取同一份设置；缺行或取值不可用时不猜测默认值。
func (s *GoogleSettingsService) Read(ctx context.Context) (GoogleSettings, error) {
	var value GoogleSettings
	if s.db == nil || s.db.QueryRowContext(ctx, `SELECT account_rotation_mode, preferred_subscription_tier FROM google_settings WHERE id=1`).
		Scan(&value.AccountRotationMode, &value.PreferredSubscriptionTier) != nil || !validGoogleSettings(value) {
		return GoogleSettings{}, proxy.Failure("configuration_unavailable", 503)
	}
	return value, nil
}

// SetAccountRotationMode 只更新轮换方式，拒绝未知值。
func (s *GoogleSettingsService) SetAccountRotationMode(ctx context.Context, mode string) (GoogleSettings, error) {
	if !validRotationMode(mode) {
		return GoogleSettings{}, proxy.Failure("invalid_rotation_mode", 400)
	}
	return s.update(ctx, `UPDATE google_settings SET account_rotation_mode=? WHERE id=1`, mode)
}

// SetPreferredSubscriptionTier 只更新订阅档位偏好，不改变账号状态或轮换模式。
func (s *GoogleSettingsService) SetPreferredSubscriptionTier(ctx context.Context, tier string) (GoogleSettings, error) {
	if !validPreferredGoogleTier(tier) {
		return GoogleSettings{}, proxy.Failure("invalid_subscription_tier", 400)
	}
	return s.update(ctx, `UPDATE google_settings SET preferred_subscription_tier=? WHERE id=1`, tier)
}

func (s *GoogleSettingsService) update(ctx context.Context, query, value string) (GoogleSettings, error) {
	if s.db == nil {
		return GoogleSettings{}, proxy.Failure("configuration_unavailable", 503)
	}
	result, err := s.db.ExecContext(ctx, query, value)
	if err != nil {
		return GoogleSettings{}, proxy.Failure("settings_save_failed", 503)
	}
	if count, err := result.RowsAffected(); err != nil || count != 1 {
		return GoogleSettings{}, proxy.Failure("settings_save_failed", 503)
	}
	return s.Read(ctx)
}
