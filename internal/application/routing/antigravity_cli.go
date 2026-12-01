package routing

import (
	"context"
	"slices"

	"omniproxy/internal/application/account"
	"omniproxy/internal/application/provider"
	catalog "omniproxy/internal/core/modelcatalog"
	core "omniproxy/internal/core/routing"
)

// CLI 的目录与推理共用同一范围：只用 Google 订阅原生目录，不让全局别名把流量改到其他通道。
func (s *Service) antigravityCLISnapshot(ctx context.Context) (snapshot, error) {
	data, err := s.snapshot(ctx)
	if err != nil {
		return snapshot{}, err
	}
	data.providers = slices.DeleteFunc(slices.Clone(data.providers), func(p provider.Configuration) bool {
		return p.Kind != "google" || !p.Enabled
	})
	providers := make(map[string]bool, len(data.providers))
	for _, p := range data.providers {
		providers[p.ID] = true
	}
	data.accounts = slices.DeleteFunc(slices.Clone(data.accounts), func(a account.Item) bool {
		return !providers[a.ProviderID] || a.AuthMethod != account.AuthSubscription || !a.Enabled
	})
	accounts := make(map[string]bool, len(data.accounts))
	for _, a := range data.accounts {
		accounts[a.ID] = true
	}
	data.models = slices.DeleteFunc(data.models, func(m discoveredModel) bool {
		return !accounts[m.accountID]
	})
	data.preferences = nil
	return data, nil
}

func (s *Service) AntigravityCLICatalog(ctx context.Context) ([]catalog.Entry, error) {
	data, err := s.antigravityCLISnapshot(ctx)
	if err != nil {
		return nil, err
	}
	return catalogEntries(data, nil, false)
}

func (s *Service) ResolveAntigravityCLI(ctx context.Context, model string) (Plan, error) {
	if !core.ValidModel(model) {
		return Plan{}, ErrInvalidInput
	}
	data, err := s.antigravityCLISnapshot(ctx)
	if err != nil {
		return Plan{}, err
	}
	return resolvePlan(model, nil, data), nil
}
