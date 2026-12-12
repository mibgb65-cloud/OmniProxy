package routing

import (
	"context"
	"fmt"

	"omniproxy/internal/application/account"
	"omniproxy/internal/application/provider"
	core "omniproxy/internal/core/routing"
)

type snapshot struct {
	providers    []provider.Configuration
	accounts     []account.Item
	models       []discoveredModel
	preferences  map[string][]string
	mimoSettings MiMoSettings
	stepSettings StepFunSettings
	kimiSettings KimiSettings
	// mode 与 disabled 决定客户端可见的模型 ID 集合；零值按聚合模式、全部开启处理。
	mode     Mode
	disabled map[string]bool
	// 各客户端可独立选择是否按服务商拆分，全局 mode 仍决定模型开关的键。
	decorate  bool
	codexMode CodexMode
}

func (s *Service) snapshot(ctx context.Context) (snapshot, error) {
	if s.providers == nil || s.accounts == nil {
		return snapshot{}, fmt.Errorf("routing: configuration unavailable")
	}
	providers, err := s.providers.List(ctx)
	if err != nil {
		return snapshot{}, fmt.Errorf("routing: configuration unavailable")
	}
	accounts, err := s.accounts.List(ctx)
	if err != nil {
		return snapshot{}, fmt.Errorf("routing: configuration unavailable")
	}
	models, err := s.discovered(ctx)
	if err != nil {
		return snapshot{}, fmt.Errorf("routing: configuration unavailable")
	}
	preferences, err := s.preferences(ctx)
	if err != nil {
		return snapshot{}, err
	}
	mimoSettings, err := s.GetMiMoSettings(ctx)
	if err != nil {
		return snapshot{}, err
	}
	stepSettings, err := s.GetStepFunSettings(ctx)
	if err != nil {
		return snapshot{}, err
	}
	kimiSettings, err := s.GetKimiSettings(ctx)
	if err != nil {
		return snapshot{}, err
	}
	mode, err := s.GetMode(ctx)
	if err != nil {
		return snapshot{}, err
	}
	disabled, err := s.disabledModels(ctx)
	if err != nil {
		return snapshot{}, err
	}
	return snapshot{
		providers: providers, accounts: accounts, models: models, preferences: preferences,
		mimoSettings: mimoSettings, stepSettings: stepSettings, kimiSettings: kimiSettings,
		mode: mode, disabled: disabled, decorate: mode == ModeIndependent,
	}, nil
}

// List 读取配置和实时诊断，不读取凭证；删除目标后规则仍可编辑修复。
func (s *Service) List(ctx context.Context) ([]Item, error) {
	rules, err := s.rules(ctx)
	if err != nil {
		return nil, err
	}
	data, err := s.snapshot(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]Item, 0, len(rules))
	for _, rule := range rules {
		preview := evaluate(rule.Alias, rule, true, data)
		accountName := ""
		for _, account := range data.accounts {
			if account.ID == rule.AccountID {
				accountName = account.Name
				break
			}
		}
		items = append(items, Item{Rule: rule, ProviderName: preview.ProviderName, AccountName: accountName, ErrorCode: preview.ErrorCode})
	}
	return items, nil
}

// Resolve 与实际网关使用同一规则，结果只基于元数据，不保证认证或额度。
func (s *Service) Resolve(ctx context.Context, model string) (Preview, error) {
	if !core.ValidModel(model) {
		return Preview{}, ErrInvalidInput
	}
	rules, err := s.rules(ctx)
	if err != nil {
		return Preview{}, err
	}
	data, err := s.snapshot(ctx)
	if err != nil {
		return Preview{}, err
	}
	rule, matched := matchRoute(model, rules, data)
	return evaluate(model, rule, matched, data), nil
}

// Aliases 只公布已启用且配置可解析的别名，原始模型由网关保留。
func (s *Service) Aliases(ctx context.Context) ([]string, error) {
	items, err := s.List(ctx)
	if err != nil {
		return nil, err
	}
	aliases := make([]string, 0)
	for _, item := range items {
		if item.Rule.Enabled && item.ErrorCode == "" {
			aliases = append(aliases, item.Rule.Alias)
		}
	}
	return aliases, nil
}

// evaluate 把一个客户端可见模型 ID 解析到服务商与账号。
//
// 独立模式的 ID 自带服务商，解析后固定该服务商；聚合模式按同名模型的服务商顺序选择。
// 被关闭的模型不再可路由，返回明确的 model_disabled。
func evaluate(id string, rule core.Rule, matched bool, data snapshot) Preview {
	logical, locked, decorated := id, provider.Configuration{}, false
	if !matched && data.decorate {
		base, item, found := resolveDecoratedModel(data, id)
		if !found {
			if data.codexMode == CodexOfficial {
				return Preview{InputModel: id, Model: id, ErrorCode: "unsupported_model"}
			}
			// 独立模式不发布裸模型名，避免客户端把它误当成另一个模型。
			return Preview{InputModel: id, Model: id, ErrorCode: "model_provider_required"}
		}
		logical, locked, decorated = base, item, true
	}
	exposureID := id
	if data.codexMode != "" && decorated {
		if data.mode == ModeAggregate {
			exposureID = logical
		} else if locked.Kind == "openai" {
			exposureID = decoratedModelName(logical, locked)
		}
	}
	if !matched && data.disabledFor(exposureID) {
		return Preview{InputModel: id, Model: logical, ErrorCode: "model_disabled"}
	}
	result := Preview{InputModel: id, Model: logical, Matched: matched, Locked: decorated}
	var providerOrder []string
	allowed := make(map[string]bool)
	if matched {
		result.RuleID, result.Model, result.ProviderID = rule.ID, rule.Model, rule.ProviderID
		found := false
		for _, provider := range data.providers {
			if provider.ID != rule.ProviderID {
				continue
			}
			found = true
			result.ProviderName = provider.Name
			if !supportedProvider(provider.Kind) {
				result.ErrorCode = "adapter_unavailable"
				return result
			}
			if !provider.Enabled {
				result.ErrorCode = "provider_disabled"
				return result
			}
			allowed[provider.ID] = true
			break
		}
		if !found {
			result.ErrorCode = "provider_missing"
			return result
		}
		if !targetSupports(data, rule.ProviderID, rule.AccountID, rule.Model) {
			result.ErrorCode = "unsupported_model"
			return result
		}
	} else if decorated {
		if !locked.Enabled {
			result.ErrorCode = "provider_disabled"
			return result
		}
		allowed[locked.ID] = true
	} else {
		providerOrder = data.preferences[logical]
		if len(providerOrder) > 0 {
			result.PreferredProviderID = providerOrder[0]
		}
		for _, provider := range data.providers {
			if provider.Enabled && targetSupports(data, provider.ID, "", logical) {
				allowed[provider.ID] = true
			}
		}
		if len(allowed) == 0 {
			result.ErrorCode = "unsupported_model"
			if supportedModel(logical) {
				result.ErrorCode = "no_enabled_deepseek_provider"
			}
			return result
		}
	}
	accounts := make([]core.Account, 0, len(data.accounts))
	for _, account := range data.accounts {
		accounts = append(accounts, core.Account{ID: account.ID, ProviderID: account.ProviderID, CreatedAt: account.CreatedAt, Enabled: account.Enabled && eligible(data, account, result.Model)})
	}
	prioritizeBillingAccounts(data, accounts, allowed, rule.AccountID)
	prioritizeKimiRegion(data, accounts, allowed, rule.AccountID)
	if minimaxAmbiguous(data, allowed, result.Model, rule.AccountID) {
		result.ErrorCode = "ambiguous_minimax_pool"
		return result
	}
	selected, count, code := core.SelectPrioritizedAccount(accounts, allowed, rule.AccountID, providerOrder)
	result.CandidateCount, result.ErrorCode = count, code
	if code != "" {
		return result
	}
	result.AccountID, result.ProviderID, result.Routable = selected.ID, selected.ProviderID, true
	// 优先级按逻辑型号选择服务商，选定后再还原对应上游 ID，避免跨厂商误发模型名。
	result.Model = upstreamModel(data, selected.ProviderID, result.Model)
	result.PreferenceApplied = result.PreferredProviderID != "" && result.PreferredProviderID == selected.ProviderID
	for index, id := range providerOrder {
		if id == selected.ProviderID {
			result.ProviderPriority = index + 1
			break
		}
	}
	for _, provider := range data.providers {
		if provider.ID == selected.ProviderID {
			result.ProviderName = provider.Name
			break
		}
	}
	for _, account := range data.accounts {
		if account.ID == selected.ID {
			result.AccountName = account.Name
			result.AccountUpdatedAt = account.UpdatedAt
			break
		}
	}
	return result
}
