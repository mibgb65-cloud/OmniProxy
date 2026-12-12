package routing

import (
	"sort"
	"strings"
	"unicode"

	"omniproxy/internal/application/provider"
	core "omniproxy/internal/core/routing"
)

// logicalModelIDs 是聚合模式下的客户端可见模型：不同服务商的同名模型共用一行。
func logicalModelIDs(data snapshot) []string {
	seen := make(map[string]bool)
	for _, provider := range data.providers {
		if (provider.Kind == "atria" || provider.Kind == "mimo" || provider.Kind == "river" || provider.Kind == "dumate") && !hasPresetAccount(data, provider.ID) {
			continue
		}
		for _, id := range presetModels(provider.Kind) {
			if provider.Kind == "river" && !riverTargetSupports(data, provider.ID, "", id) {
				continue
			}
			if provider.Kind == "mimo" && !mimoTargetSupports(data, provider.ID, "", id) {
				continue
			}
			seen[publicModel(data, provider.ID, id)] = true
		}
	}
	for _, model := range data.models {
		seen[publicModel(data, model.providerID, model.model)] = true
	}
	for model := range data.preferences {
		seen[model] = true
	}
	ids := make([]string, 0, len(seen))
	for id := range seen {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// providerLabel 生成可嵌入模型名的服务商标签。
//
// 只保留字母、数字、空格与模型名允许的少数分隔符；括号与其它标点替换为空格，
// 这样 `模型(服务商)` 的括号结构始终只有一层，解析不会歧义。
func providerLabel(name, providerID string) string {
	label := strings.Map(func(char rune) rune {
		switch {
		case char >= 'a' && char <= 'z', char >= 'A' && char <= 'Z', char >= '0' && char <= '9':
			return char
		case char == '-', char == '_', char == '.', char == ':', char == '/', char == ' ':
			return char
		case char > unicode.MaxASCII && (unicode.IsLetter(char) || unicode.IsDigit(char)):
			return char
		}
		return ' '
	}, name)
	// 连续空白折叠成一个空格，去掉首尾空白；标签为空时退回提供商 ID。
	if label = strings.Join(strings.Fields(label), " "); label == "" {
		return providerID
	}
	return label
}

// decoratedModelName 返回独立模式下某个（服务商，逻辑模型）的客户端可见 ID。
// 合计超过模型名上限时退回提供商 ID；仍超限时返回空串，表示该行不发布。
func decoratedModelName(model string, item provider.Configuration) string {
	label := providerLabel(item.Name, item.ID)
	if len(model)+len(label)+2 > core.MaxModelLength {
		label = item.ID
	}
	if len(model)+len(label)+2 > core.MaxModelLength {
		return ""
	}
	return model + "(" + label + ")"
}

// disabledFor 报告某个客户端可见模型是否被关闭。
//
// 全局快照直接按行判断。无装饰作用域（Antigravity 通道）发布的是逻辑模型，
// 只有声明该模型的全部服务商都被关闭时才隐藏，避免关闭一个服务商的同名行
// 让另一服务商还能用的模型一起消失。
func (data snapshot) disabledFor(model string) bool {
	if data.disabled[model] {
		return true
	}
	if data.mode != ModeIndependent || data.decorate {
		return false
	}
	providers := declaringProviders(data, model)
	if len(providers) == 0 {
		return false
	}
	for _, item := range providers {
		if !data.disabled[decoratedModelName(model, item)] {
			return false
		}
	}
	return true
}

// declaringProviders 返回已启用、适配器已支持且当前目录声明该逻辑模型的服务商。
func declaringProviders(data snapshot, model string) []provider.Configuration {
	result := make([]provider.Configuration, 0, len(data.providers))
	for _, item := range data.providers {
		if item.Enabled && supportedProvider(item.Kind) && targetSupports(data, item.ID, "", model) {
			result = append(result, item)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result
}

// publishedModelIDs 返回当前模式下客户端可见的模型 ID。
// 独立模式按（服务商，模型）拆行；已被关闭的行仍在此列表中，供界面重新开启。
func publishedModelIDs(data snapshot) []string {
	ids := logicalModelIDs(data)
	if !data.decorate {
		return ids
	}
	result := make([]string, 0, len(ids))
	seen := make(map[string]bool, len(ids))
	for _, model := range ids {
		for _, item := range declaringProviders(data, model) {
			id := decoratedModelName(model, item)
			if data.codexMode != "" && item.Kind == "openai" {
				id = model
			}
			if id != "" && seen[id] {
				// 两个服务商显示名相同：后来者退回提供商 ID，保证每一行仍能唯一定位。
				id = model + "(" + item.ID + ")"
			}
			if id == "" || seen[id] || len(id) > core.MaxModelLength {
				continue
			}
			seen[id] = true
			result = append(result, id)
		}
	}
	return result
}

// resolveDecoratedModel 把独立模式发布的装饰 ID 还原成逻辑模型与固定服务商。
//
// 服务商名可能自带括号，因此按完整的 `(标签)` 后缀精确比较；标签长度不同时取更长的
// 标签，长度相同时取提供商 ID 较小者，与 publishedModelIDs 的碰撞处理保持一致。
// 显示名相同的服务商在生成时会退回 `(提供商 ID)`，这里同样接受这种后缀。
func resolveDecoratedModel(data snapshot, id string) (string, provider.Configuration, bool) {
	if !data.decorate {
		return "", provider.Configuration{}, false
	}
	if item, found := data.codexNative(id); found {
		return id, item, true
	}
	var best provider.Configuration
	bestModel, bestLabel := "", ""
	for _, item := range data.providers {
		if !supportedProvider(item.Kind) {
			continue
		}
		label := providerLabel(item.Name, item.ID)
		if !strings.HasSuffix(id, "("+label+")") {
			continue
		}
		model := strings.TrimSuffix(id, "("+label+")")
		if model == "" || !targetSupports(data, item.ID, "", model) {
			continue
		}
		if bestModel != "" && (len(label) < len(bestLabel) || len(label) == len(bestLabel) && item.ID > best.ID) {
			continue
		}
		best, bestModel, bestLabel = item, model, label
	}
	if bestModel != "" {
		return bestModel, best, true
	}
	// 仅当没有任何显示名匹配时才认提供商 ID 后缀，避免抢走正常的服务商标签。
	for _, item := range data.providers {
		if !supportedProvider(item.Kind) || !strings.HasSuffix(id, "("+item.ID+")") {
			continue
		}
		model := strings.TrimSuffix(id, "("+item.ID+")")
		if model == "" || !targetSupports(data, item.ID, "", model) || bestModel != "" && item.ID > best.ID {
			continue
		}
		best, bestModel = item, model
	}
	if bestModel == "" {
		return "", provider.Configuration{}, false
	}
	return bestModel, best, true
}
