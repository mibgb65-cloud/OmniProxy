package gateway

import (
	"context"
	"encoding/json"
	"strings"

	catalog "omniproxy/internal/core/modelcatalog"
	"omniproxy/internal/core/proxy"
)

// applyEffortVariant 把客户端档位换成目录中实际存在的上游变体模型 ID。
//
// Google 系上游用独立型号表达 thinking level（“…-low”）。目录已把这些变体折叠成
// 一行模型 + 档位枚举，因此请求必须换回具体型号，并移除已经表达的档位字段：
// 订阅适配器的生成参数是白名单校验，多余的 reasoning_effort 会被直接拒绝。
//
// 反过来，客户端直接把变体型号当模型发送时（Antigravity 桌面端会这样），型号本身
// 就是档位选择：它会同时带一个档位字段（实测为 low），不能让字段把型号降级。
func (s *Service) applyEffortVariant(ctx context.Context, request proxy.Request) (proxy.Request, error) {
	level := proxy.ReasoningEffort(request.Protocol, request.Body)
	if s.router == nil {
		return request, nil
	}
	// 只有型号长得像变体时才多读一次目录；确认仍以目录里的变体映射为准。
	_, variantShaped := catalog.EffortVariantSuffix(request.Model)
	if level == "" && !variantShaped {
		return request, nil
	}
	entries, err := s.requestCatalog(ctx, request)
	if err != nil {
		// 目录不可用时不改写请求；后面的路由解析仍会给出明确失败码。
		return request, nil
	}
	logical := logicalModelOf(entries, request.Model)
	if _, shaped := catalog.EffortVariantSuffix(logical); shaped {
		variantLevel, confirmed := "", false
		if _, level, ok := catalog.EffortVariantBase(entries, logical); ok {
			variantLevel, confirmed = level, true
		} else if base, level, ok := catalog.EffortVariantBaseName(logical); ok &&
			// 目录折叠需要基础型号存在；上游只发布变体时（Gemini 4 的 …-high／…-xhigh）
			// 改用同族兄弟档位确认：同一前缀下至少两个已知档位，才认定后缀是档位。
			siblingEffortLevels(entries, base) >= 2 {
			variantLevel, confirmed = level, true
		}
		if confirmed {
			// 型号本身已经表达档位：客户端随请求带来的默认档位不能覆盖它，
			// 否则请求明细会显示 low 而上游实际使用 …-high。
			request.Effort = variantLevel
			// 型号已经表达档位：正文里那个档位字段必须移除，否则适配器的白名单会
			// 收到一个与型号矛盾的取值。
			if level != "" {
				body, err := rewriteEffortVariant(request.Protocol, request.Body, request.Model)
				if err != nil {
					return request, err
				}
				request.Body = body
			}
			return request, nil
		}
	}
	if level == "" {
		return request, nil
	}
	for _, entry := range entries {
		if logicalID(entry) != logical && entry.TargetModel != request.Model {
			continue
		}
		variant, ok := catalog.EffortModel(entry, level)
		if !ok {
			return request, nil
		}
		body, err := rewriteEffortVariant(request.Protocol, request.Body, variant)
		if err != nil {
			return request, err
		}
		request.Body, request.Model = body, variant
		return request, nil
	}
	return request, nil
}

// siblingEffortLevels 数出同一基础名前缀下已确认的档位数量。
//
// 只按 ID 后缀计数：同族里存在多个档位变体，说明这个前缀是型号家族、后缀是档位；
// 只有一个后缀时不作判断，避免把恰好以 “-high” 结尾的普通型号当成档位。
func siblingEffortLevels(entries []catalog.Entry, base string) int {
	prefix := base + "-"
	levels := map[string]bool{}
	kind := ""
	for _, entry := range entries {
		logical := logicalID(entry)
		if !strings.HasPrefix(logical, prefix) {
			continue
		}
		level, ok := catalog.EffortVariantSuffix(logical)
		if !ok {
			continue
		}
		if kind == "" {
			kind = entry.ProviderKind
		}
		if entry.ProviderKind != kind {
			continue
		}
		levels[level] = true
	}
	return len(levels)
}

// rewriteEffortVariant 改写模型 ID 并移除档位字段，保留同级的其他配置。
func rewriteEffortVariant(protocol string, body []byte, model string) ([]byte, error) {
	var fields map[string]json.RawMessage
	if json.Unmarshal(body, &fields) != nil {
		return nil, proxy.Failure("invalid_request", 400)
	}
	encoded, _ := json.Marshal(model)
	fields["model"] = encoded
	switch protocol {
	case "messages":
		if err := stripNestedEffort(fields, "output_config"); err != nil {
			return nil, err
		}
	case "responses":
		if err := stripNestedEffort(fields, "reasoning"); err != nil {
			return nil, err
		}
	default:
		delete(fields, "reasoning_effort")
	}
	result, err := json.Marshal(fields)
	if err != nil {
		return nil, proxy.Failure("invalid_request", 400)
	}
	return result, nil
}

func stripNestedEffort(fields map[string]json.RawMessage, key string) error {
	raw, exists := fields[key]
	if !exists || string(raw) == "null" {
		return nil
	}
	var container map[string]json.RawMessage
	if json.Unmarshal(raw, &container) != nil || container == nil {
		return proxy.Failure("invalid_request", 400)
	}
	delete(container, "effort")
	if len(container) == 0 {
		delete(fields, key)
		return nil
	}
	encoded, err := json.Marshal(container)
	if err != nil {
		return proxy.Failure("invalid_request", 400)
	}
	fields[key] = encoded
	return nil
}

// applyLegacyVariant 把目录折叠前的档位变体 ID 还原为基础模型 + 档位。
//
// 折叠只在下次同步模型后生效，用户已保存的选择仍可能指向 “…-low” 这种旧 ID；
// 这里只在路由判定为未知模型后调用，避免给正常请求增加目录读取。
func (s *Service) applyLegacyVariant(ctx context.Context, request proxy.Request) (proxy.Request, bool, error) {
	if s.router == nil {
		return request, false, nil
	}
	entries, err := s.requestCatalog(ctx, request)
	if err != nil {
		return request, false, nil
	}
	entry, level, ok := catalog.EffortVariantBase(entries, request.Model)
	if !ok {
		return request, false, nil
	}
	body, err := setEffortVariantLevel(request.Protocol, request.Body, entry.ID, level)
	if err != nil {
		return request, false, err
	}
	request.Body, request.Model = body, entry.ID
	return request, true, nil
}

// setEffortVariantLevel 改写模型并把该档位写回对应协议的字段。
func setEffortVariantLevel(protocol string, body []byte, model, level string) ([]byte, error) {
	var fields map[string]json.RawMessage
	if json.Unmarshal(body, &fields) != nil {
		return nil, proxy.Failure("invalid_request", 400)
	}
	encodedModel, _ := json.Marshal(model)
	encodedLevel, _ := json.Marshal(level)
	fields["model"] = encodedModel
	switch protocol {
	case "messages":
		container := map[string]json.RawMessage{}
		if raw, exists := fields["output_config"]; exists && string(raw) != "null" {
			if json.Unmarshal(raw, &container) != nil {
				return nil, proxy.Failure("invalid_request", 400)
			}
		}
		container["effort"] = encodedLevel
		fields["output_config"], _ = json.Marshal(container)
	case "responses":
		container := map[string]json.RawMessage{}
		if raw, exists := fields["reasoning"]; exists && string(raw) != "null" {
			if json.Unmarshal(raw, &container) != nil {
				return nil, proxy.Failure("invalid_request", 400)
			}
		}
		container["effort"] = encodedLevel
		fields["reasoning"], _ = json.Marshal(container)
	default:
		fields["reasoning_effort"] = encodedLevel
	}
	result, err := json.Marshal(fields)
	if err != nil {
		return nil, proxy.Failure("invalid_request", 400)
	}
	return result, nil
}
