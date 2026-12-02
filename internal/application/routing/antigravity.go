package routing

import (
	"context"
	"slices"
	"strings"

	"omniproxy/internal/application/account"
	"omniproxy/internal/application/provider"
	catalog "omniproxy/internal/core/modelcatalog"
	core "omniproxy/internal/core/routing"
)

// Antigravity 桌面端与 CLI 共用同一条 Google 通道：目录、路由与请求都只看已启用的
// Google 提供商，且不发布服务商装饰 ID。
//
// 桌面端按模型 ID 识别模型与推理档位，带 `(服务商)` 的装饰 ID 会让它把同名档位
// 当成互不相关的模型；CLI 的目录与推理也必须一致。因此这条通道在独立路由模式下
// 仍使用聚合形态的原始 ID。

// antigravitySnapshot 构造 Google 作用域快照；subscriptionOnly 保留 CLI 只使用
// 订阅账号的既有边界。
func (s *Service) antigravitySnapshot(ctx context.Context, subscriptionOnly bool) (snapshot, error) {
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
		if !providers[a.ProviderID] || !a.Enabled {
			return true
		}
		return subscriptionOnly && a.AuthMethod != account.AuthSubscription
	})
	accounts := make(map[string]bool, len(data.accounts))
	for _, a := range data.accounts {
		accounts[a.ID] = true
	}
	data.models = slices.DeleteFunc(data.models, func(m discoveredModel) bool {
		return !accounts[m.accountID]
	})
	data.decorate = false
	return data, nil
}

func (s *Service) AntigravityCLICatalog(ctx context.Context) ([]catalog.Entry, error) {
	data, err := s.antigravitySnapshot(ctx, true)
	if err != nil {
		return nil, err
	}
	return catalogEntries(data, nil, false)
}

func (s *Service) ResolveAntigravityCLI(ctx context.Context, model string) (Plan, error) {
	return s.resolveAntigravityPlan(ctx, model, true, false)
}

// AntigravityCatalog 是 Antigravity 桌面端看到的目录：Google 通道、原始模型 ID。
func (s *Service) AntigravityCatalog(ctx context.Context) ([]catalog.Entry, error) {
	data, err := s.antigravitySnapshot(ctx, false)
	if err != nil {
		return nil, err
	}
	rules, err := s.rules(ctx)
	if err != nil {
		return nil, err
	}
	// 指向非 Google 目标的别名在该作用域里不可路由，catalogEntries 会自动跳过；
	// 指向 Google 的别名继续发布，与聚合模式（桌面端原本的来源）保持一致。
	return catalogEntries(data, rules, false)
}

// ResolveAntigravity 解析 Antigravity 桌面端请求，范围与它看到的目录一致。
func (s *Service) ResolveAntigravity(ctx context.Context, model string) (Plan, error) {
	return s.resolveAntigravityPlan(ctx, model, false, true)
}

// resolveAntigravityPlan 共用作用域构建；withRules 为真时保留指向 Google 的自定义别名。
// CLI 维持既有边界：目录与推理都不经过全局别名。
func (s *Service) resolveAntigravityPlan(ctx context.Context, model string, subscriptionOnly, withRules bool) (Plan, error) {
	if !core.ValidModel(model) {
		return Plan{}, ErrInvalidInput
	}
	data, err := s.antigravitySnapshot(ctx, subscriptionOnly)
	if err != nil {
		return Plan{}, err
	}
	var rules []core.Rule
	if withRules {
		if rules, err = s.rules(ctx); err != nil {
			return Plan{}, err
		}
	}
	return resolvePlan(legacyAntigravityModel(model), rules, data), nil
}

// legacyAntigravityModel 还原旧版本发布给 Antigravity 的装饰 ID。
//
// 独立模式早期版本会把 “模型(服务商)” 写进 Antigravity 目录，客户端因此可能保存了
// 这样的默认模型。通道目录现在只发布原始 ID，但升级后这些旧选择必须继续可用：
// 去掉末尾的括号装饰即可；上游型号本身不含括号，不会误伤。
func legacyAntigravityModel(model string) string {
	if !strings.HasSuffix(model, ")") {
		return model
	}
	index := strings.LastIndex(model, "(")
	if index <= 0 {
		return model
	}
	base := strings.TrimSpace(model[:index])
	if base == "" || !core.ValidModel(base) {
		return model
	}
	return base
}
