package routing

import (
	"context"

	catalog "omniproxy/internal/core/modelcatalog"
	core "omniproxy/internal/core/routing"
	"omniproxy/internal/provider/atria"
	"omniproxy/internal/provider/deepseek"
	"omniproxy/internal/provider/dumate"
	"omniproxy/internal/provider/kimi"
	"omniproxy/internal/provider/mimo"
	"omniproxy/internal/provider/minimax"
	"omniproxy/internal/provider/river"
	"omniproxy/internal/provider/stepfun"
	"omniproxy/internal/provider/workbuddyai"
)

// Catalog 使用实际路由决策的账号元数据，不把其他同名模型的能力混入目标。
func (s *Service) Catalog(ctx context.Context) ([]catalog.Entry, error) {
	return s.catalog(ctx, false)
}

// CompatibilityCatalog 仅供旧 Claude 上下文／桌面编码 ID 解析，不重新公布通道重复项。
func (s *Service) CompatibilityCatalog(ctx context.Context) ([]catalog.Entry, error) {
	return s.catalog(ctx, true)
}

func (s *Service) catalog(ctx context.Context, legacyChannels bool) ([]catalog.Entry, error) {
	data, err := s.snapshot(ctx)
	if err != nil {
		return nil, err
	}
	rules, err := s.rules(ctx)
	if err != nil {
		return nil, err
	}
	return catalogEntries(data, rules, legacyChannels)
}

func catalogEntries(data snapshot, rules []core.Rule, legacyChannels bool) ([]catalog.Entry, error) {
	// 客户端可见 ID 随路由模式变化：聚合模式是逻辑模型，独立模式带服务商名。
	ids := publishedModelIDs(data)
	if legacyChannels {
		for _, model := range data.models {
			if publicModel(data, model.providerID, model.model) != model.model {
				ids = append(ids, model.model)
			}
		}
	}
	// MiMo／StepFun 同名模型按设置解析；旧通道只兼容解析，不自动发布副本。
	rules = append(rules, minimaxAliases(data)...)
	if legacyChannels {
		ids = append(ids, "k3", "kimi-for-coding-highspeed")
		rules = append(rules, kimiAliases(data)...)
		rules = append(rules, stepAliases(data)...)
		rules = append(rules, mimoAliases(data)...)
	}
	for _, rule := range rules {
		if rule.Enabled {
			ids = append(ids, rule.Alias)
		}
	}
	entries := []catalog.Entry{}
	seen := map[string]bool{}
	for _, id := range ids {
		if seen[id] {
			continue
		}
		seen[id] = true
		rule, matched := matchRoute(id, rules, data)
		decision := evaluate(id, rule, matched, data)
		if !decision.Routable {
			continue
		}
		entry := catalog.Entry{ID: id, Name: id, TargetModel: decision.Model, ProviderID: decision.ProviderID, Alias: matched}
		// 独立模式发布装饰 ID；路由与档位解析仍以逻辑模型为身份，两者都保留。
		if base, _, ok := resolveDecoratedModel(data, id); ok && base != id {
			entry.LogicalID = base
		}
		entry.Protocols = []string{"chat_completions", "responses", "messages"}
		for _, provider := range data.providers {
			if provider.ID == decision.ProviderID {
				entry.ProviderKind = provider.Kind
			}
		}
		for _, model := range data.models {
			if model.accountID == decision.AccountID && model.model == decision.Model {
				entry.Metadata = model.metadata
				if !matched && model.name != "" {
					entry.Name = model.name
				}
				break
			}
		}
		if matched {
			entry.Metadata.IsDefault = false
		}
		if entry.ProviderKind == "deepseek" && entry.Metadata.ContextWindow == nil {
			// 兼容已同步但尚未保存上下文元数据的旧快照，按实际路由目标补齐。
			entry.Metadata.ContextWindow = deepseek.ModelMetadata(entry.TargetModel).ContextWindow
		}
		if entry.ProviderKind == river.Kind {
			entry.Metadata = river.ModelMetadata(entry.TargetModel)
			if !matched {
				entry.Name = river.ModelName(entry.TargetModel)
			}
		}
		if entry.ProviderKind == atria.Kind {
			entry.Metadata = atria.ModelMetadata(entry.TargetModel)
		}
		if entry.ProviderKind == mimo.Kind {
			entry.Metadata = mimo.ModelMetadata(entry.TargetModel)
		}
		if entry.ProviderKind == "google" {
			entry.Protocols = []string{"chat_completions"}
			for _, a := range data.accounts {
				if a.ID == decision.AccountID && a.AuthMethod == "subscription_login" {
					entry.Protocols = append(entry.Protocols, "responses", "messages")
					break
				}
			}
		}
		if entry.ProviderKind == minimax.Kind {
			entry.Metadata = minimax.ModelMetadata(entry.TargetModel)
		}
		if entry.ProviderKind == kimi.Kind {
			if entry.Metadata.ContextWindow == nil {
				entry.Metadata = kimi.ModelMetadata(entry.TargetModel)
			}
			entry.Protocols = []string{"chat_completions"}
			for _, a := range data.accounts {
				if a.ID == decision.AccountID && a.Kimi != nil {
					if kimi.SupportsAccount(*a.Kimi, entry.TargetModel, "messages") {
						entry.Protocols = append(entry.Protocols, "messages")
					}
					if kimi.SupportsAccount(*a.Kimi, entry.TargetModel, "responses") {
						entry.Protocols = append(entry.Protocols, "responses")
					}
					if a.Kimi.Mode() == "coding" {
						entry.Metadata = kimi.AccountModelMetadata(*a.Kimi, entry.TargetModel)
					}
					break
				}
			}
		}
		if entry.ProviderKind == stepfun.Kind {
			entry.Metadata = stepfun.ModelMetadata(entry.TargetModel)
			entry.Protocols = []string{"chat_completions", "messages"}
			for _, a := range data.accounts {
				if a.ID == decision.AccountID && a.StepFun != nil && stepfun.Supports(*a.StepFun, entry.TargetModel, "responses") {
					entry.Protocols = append(entry.Protocols, "responses")
				}
			}
		}
		if entry.ProviderKind == dumate.Kind {
			// 上游只确认 Chat；Responses 与 Messages 由网关经既有转换链路接入。
			entry.Metadata = dumate.ModelMetadata(entry.TargetModel)
			if !matched {
				entry.Name = dumate.ModelName(entry.TargetModel)
			}
		}
		if entry.ProviderKind == workbuddyai.Kind {
			// 上游确认的只有 Chat；Responses 与 Messages 由网关转换后回包。
			// 目录元数据来自账号自己的 /v3/config，缺失时用静态清单补齐展示名。
			if !matched {
				entry.Name = workbuddyai.ModelName(entry.TargetModel)
			}
			if entry.Metadata.ContextWindow == nil {
				entry.Metadata = workbuddyai.ModelMetadata(entry.TargetModel)
			}
		}
		if decision.Locked && !(data.codexMode != "" && entry.ProviderKind == "openai") {
			// 独立模式的显示名就是带服务商名的客户端可见 ID，避免同名模型难以区分。
			entry.Name = id
		}
		entries = append(entries, entry)
	}
	// 上游用独立型号表达推理档位时折叠回基础模型；同名不同 ID 的条目改用 ID 显示，
	// 避免客户端菜单出现多行完全相同的选项。
	return catalog.Normalize(catalog.UniqueNames(catalog.FoldEffortVariants(entries)))
}
