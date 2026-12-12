package agentconfig

import (
	"slices"

	catalog "omniproxy/internal/core/modelcatalog"
)

func upgradeClientDefault(client string, entries []catalog.Entry, selected string) string {
	if client == "codex" {
		return codexSelection(entries, selected)
	}
	return upgradeClaudeDefault(entries, selected)
}

// codexSelection 兼容旧版独立模式写入的官方后缀，以及聚合模式下只有一个来源的旧型号。
// 同名第三方不猜测服务商，已存的多选范围也不能因此扩大。
func codexSelection(entries []catalog.Entry, selected string) string {
	if selected == "" {
		return ""
	}
	match := ""
	for _, entry := range entries {
		if entry.ID == selected {
			return selected
		}
		if entry.Alias {
			continue
		}
		if entry.ProviderKind == "openai" && (selected == entry.ID+"(OpenAI)" || selected == entry.ID+"("+entry.ProviderID+")") {
			return entry.ID
		}
		if entry.LogicalID == selected || (entry.ProviderKind == "river" && entry.TargetModel == selected) {
			if match != "" {
				return selected
			}
			match = entry.ID
		}
	}
	if match != "" {
		return match
	}
	// 沿用旧目录的 River 原始型号和兼容别名迁移。
	return upgradeClaudeDefault(entries, selected)
}

// refreshCodexDefault 让本地及远程目录都使用当前范围内的默认型号。
// 去掉装饰时保留已有档位，真正替换型号时清理旧档位。
func refreshCodexDefault(body []byte, values map[string]any, entries []catalog.Entry) ([]byte, error) {
	original, _ := values["model"].(string)
	selected := codexSelection(entries, original)
	present := slices.ContainsFunc(entries, func(entry catalog.Entry) bool { return entry.ID == selected })
	if !present && len(entries) > 0 {
		selected = entries[0].ID
	}
	if selected == original {
		return body, nil
	}
	provider, _ := values["model_provider"].(string)
	if provider == "" {
		provider = "openai"
	}
	fields := map[string]string{"model": quote(selected)}
	if !present {
		fields["model_reasoning_effort"] = ""
	}
	return patchTOML(body, provider, fields)
}
