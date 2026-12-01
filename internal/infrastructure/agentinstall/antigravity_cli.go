package agentinstall

import (
	"errors"
	"slices"
	"strings"

	"omniproxy/internal/core/agentendpoint"
	catalog "omniproxy/internal/core/modelcatalog"
	"omniproxy/internal/core/routing"
)

var (
	ErrAGYMissing   = errors.New("agent: agy_unavailable")
	ErrAGYModels    = errors.New("agent: no_models")
	ErrAGYLaunch    = errors.New("agent: agy_launch_failed")
	errAGYDirectory = errors.New("agent: agy_invalid_directory")
)

func antigravityCLIArgs(model string) []string {
	// 空值仅覆盖本次会话的 Gemini API 模式；不用改动用户的 settings.json。
	return []string{"--settings", `{"modelProvider":""}`, "--model", model}
}

func antigravityCLIConfig(parent []string, port int, key []byte, entries []catalog.Entry) ([]string, string, error) {
	if port < 1 || port > 65535 || len(key) == 0 {
		return nil, "", ErrAGYLaunch
	}
	models := make([]string, 0, len(entries))
	var preferred, gemini string
	for _, entry := range entries {
		if entry.ProviderKind != "google" || !routing.ValidModel(entry.ID) {
			continue
		}
		models = append(models, entry.ID)
		if strings.HasPrefix(entry.ID, "gemini-") {
			if gemini == "" {
				gemini = entry.ID
			}
			if preferred == "" && entry.Metadata.IsDefault {
				preferred = entry.ID
			}
		}
	}
	if len(models) == 0 {
		return nil, "", ErrAGYModels
	}
	list := strings.Join(models, ",")
	if len(list) > 30000 {
		return nil, "", ErrAGYLaunch
	}
	if gemini == "" {
		gemini = models[0]
	}
	if preferred == "" {
		preferred = gemini
	}
	tier := func(contains, fallback string) string {
		for _, id := range models {
			if strings.HasPrefix(id, "gemini-") && strings.Contains(id, contains) &&
				(contains != "-flash" || !strings.Contains(id, "flash-lite")) {
				return id
			}
		}
		return fallback
	}
	base, _ := agentendpoint.BaseURL(agentendpoint.AntigravityCLI, port)
	// 不继承用户的其他 Enterprise Gateway 地址、内联目录、请求头或代理覆盖。
	env := slices.DeleteFunc(slices.Clone(parent), func(item string) bool {
		name := strings.ToUpper(strings.SplitN(item, "=", 2)[0])
		return strings.HasPrefix(name, "AGY_LLM_GATEWAY_")
	})
	env = append(env,
		"AGY_LLM_GATEWAY_URL="+base,
		"AGY_LLM_GATEWAY_API_KEY="+string(key),
		"AGY_LLM_GATEWAY_WIRE_PROTOCOL=openai",
		"AGY_LLM_GATEWAY_MODELS="+list,
		"AGY_LLM_GATEWAY_TIER_PRO="+tier("-pro", preferred),
		"AGY_LLM_GATEWAY_TIER_FLASH="+tier("-flash", preferred),
		"AGY_LLM_GATEWAY_TIER_FLASH_LITE="+tier("-flash-lite", preferred),
	)
	return env, preferred, nil
}
