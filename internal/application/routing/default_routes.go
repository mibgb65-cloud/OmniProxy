package routing

import (
	"context"
	"sort"

	core "omniproxy/internal/core/routing"
)

// DefaultRoutes 读取当前模式下客户端可见模型的初步映射与实际选择。
// 已被关闭的模型仍会返回（Enabled=false），界面据此提供重新开启的入口。
func (s *Service) DefaultRoutes(ctx context.Context) ([]DefaultRoute, error) {
	data, err := s.snapshot(ctx)
	if err != nil {
		return nil, err
	}
	rules, err := s.rules(ctx)
	if err != nil {
		return nil, err
	}
	// 关闭只影响发布与网关接入；界面仍要展示这些行可用哪些服务商。
	available := data
	available.disabled = nil
	items := []DefaultRoute{}
	for _, id := range publishedModelIDs(data) {
		rule, matched := core.Match(id, rules)
		logical, lockedProvider, locked := resolveDecoratedModel(data, id)
		if logical == "" {
			logical = id
		}
		order := data.preferences[logical]
		item := DefaultRoute{
			Model:         id,
			Name:          id,
			Enabled:       !data.disabled[id],
			Locked:        locked && !matched,
			Providers:     []ProviderOption{},
			ProviderOrder: []ProviderPriority{},
			Preview:       evaluate(id, rule, matched, available),
		}
		if len(order) > 0 && !item.Locked {
			item.PreferredProviderID = order[0]
		}
		if !item.Locked {
			for _, model := range data.models {
				if publicModel(data, model.providerID, model.model) == id && model.name != "" {
					item.Name = model.name
					break
				}
			}
		}
		for _, provider := range data.providers {
			if provider.ID == item.PreferredProviderID {
				item.PreferredProviderName = provider.Name
			}
			if item.Locked && provider.ID != lockedProvider.ID {
				continue
			}
			preview := evaluate(id, core.Rule{ProviderID: provider.ID, Model: logical}, true, available)
			if preview.Routable {
				item.Providers = append(item.Providers, ProviderOption{ID: provider.ID, Name: provider.Name, CandidateCount: preview.CandidateCount})
			}
		}
		sort.Slice(item.Providers, func(i, j int) bool { return item.Providers[i].ID < item.Providers[j].ID })
		if !item.Locked {
			for _, providerID := range order {
				priority := ProviderPriority{ID: providerID, Name: providerID}
				for _, provider := range data.providers {
					if provider.ID == providerID {
						priority.Name = provider.Name
						break
					}
				}
				for _, provider := range item.Providers {
					if provider.ID == providerID {
						priority.Available = true
						break
					}
				}
				item.ProviderOrder = append(item.ProviderOrder, priority)
			}
		}
		items = append(items, item)
	}
	return items, nil
}
