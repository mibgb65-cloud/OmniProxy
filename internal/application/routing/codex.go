package routing

import (
	"context"
	"errors"
	"slices"

	"omniproxy/internal/application/account"
	"omniproxy/internal/application/provider"
	catalog "omniproxy/internal/core/modelcatalog"
	core "omniproxy/internal/core/routing"
)

// CodexMode 限定 Codex CLI 和桌面端共用的模型目录与路由范围。
type CodexMode string

const (
	// CodexOfficial 只使用已登录的 Codex 账号。
	CodexOfficial CodexMode = "official"
	// CodexAll 允许多服务商，OpenAI 保留原名。
	CodexAll CodexMode = "all"
)

func (m CodexMode) valid() bool { return m == CodexOfficial || m == CodexAll }

// GetCodexMode 读取持久设置，读取失败时不能扩大可用范围。
func (s *Service) GetCodexMode(ctx context.Context) (CodexMode, error) {
	var mode CodexMode
	if s.db == nil || s.db.QueryRowContext(ctx, `SELECT gateway_mode FROM codex_settings WHERE id=1`).Scan(&mode) != nil || !mode.valid() {
		return "", errors.New("routing: settings_unavailable")
	}
	return mode, nil
}

// SetCodexMode 只改变 Codex 的模型范围，保留账号页的轮换设置。
func (s *Service) SetCodexMode(ctx context.Context, mode CodexMode) error {
	if !mode.valid() {
		return ErrInvalidInput
	}
	if s.db == nil {
		return errors.New("routing: settings_unavailable")
	}
	result, err := s.db.ExecContext(ctx, `UPDATE codex_settings SET gateway_mode=? WHERE id=1`, mode)
	if err != nil {
		return errors.New("routing: save failed")
	}
	if count, err := result.RowsAffected(); err != nil || count != 1 {
		return errors.New("routing: save failed")
	}
	return nil
}

func (s *Service) codexSnapshot(ctx context.Context) (snapshot, []core.Rule, error) {
	mode, err := s.GetCodexMode(ctx)
	if err != nil {
		return snapshot{}, nil, err
	}
	data, err := s.snapshot(ctx)
	if err != nil {
		return snapshot{}, nil, err
	}
	// Codex 的原名始终指向 OpenAI。同名第三方各自发布，保留全局模式供模型开关查找。
	data.codexMode, data.decorate = mode, true
	if mode == CodexAll {
		rules, err := s.rules(ctx)
		if err != nil {
			return snapshot{}, nil, err
		}
		// 旧的同名别名不能把官方型号改送其他服务商或固定到某个账号。
		rules = slices.DeleteFunc(rules, func(rule core.Rule) bool {
			_, native := data.codexNative(rule.Alias)
			return native
		})
		return data, rules, nil
	}
	data.providers = slices.DeleteFunc(slices.Clone(data.providers), func(p provider.Configuration) bool {
		return p.Kind != "openai" || !p.Enabled
	})
	allowed := make(map[string]bool)
	data.accounts = slices.DeleteFunc(slices.Clone(data.accounts), func(a account.Item) bool {
		if !a.Enabled || !codexLogin(a) || !slices.ContainsFunc(data.providers, func(p provider.Configuration) bool { return p.ID == a.ProviderID }) {
			return true
		}
		allowed[a.ID] = true
		return false
	})
	data.models = slices.DeleteFunc(data.models, func(m discoveredModel) bool { return !allowed[m.accountID] })
	data.preferences = nil
	return data, nil, nil
}

func (data snapshot) codexNative(model string) (provider.Configuration, bool) {
	if data.codexMode != "" {
		for _, item := range data.providers {
			if item.Kind == "openai" && targetSupports(data, item.ID, "", model) {
				return item, true
			}
		}
	}
	return provider.Configuration{}, false
}

// CodexCatalog 与 ResolveCodex 使用同一份范围和模型身份规则。
func (s *Service) CodexCatalog(ctx context.Context) ([]catalog.Entry, error) {
	data, rules, err := s.codexSnapshot(ctx)
	if err != nil {
		return nil, err
	}
	entries, err := catalogEntries(data, rules, false)
	if err != nil {
		return nil, err
	}
	return catalog.ForProtocol(entries, "responses"), nil
}

// ResolveCodex 兼容已保存的旧装饰名及聚合模式下的第三方原名。
func (s *Service) ResolveCodex(ctx context.Context, model string) (Plan, error) {
	if !core.ValidModel(model) {
		return Plan{}, ErrInvalidInput
	}
	data, rules, err := s.codexSnapshot(ctx)
	if err != nil {
		return Plan{}, err
	}
	if data.codexMode == CodexAll && data.mode == ModeAggregate {
		if _, _, found := resolveDecoratedModel(data, model); !found {
			data.decorate = false
		}
	}
	return resolvePlan(model, rules, data), nil
}
