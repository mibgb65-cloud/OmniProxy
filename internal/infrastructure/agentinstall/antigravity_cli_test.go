package agentinstall

import (
	"slices"
	"testing"

	catalog "omniproxy/internal/core/modelcatalog"
)

func TestAntigravityCLILaunchConfigIsSessionScoped(t *testing.T) {
	parent := []string{"Path=test", "agy_llm_gateway_headers=custom", "AGY_LLM_GATEWAY_URL=https://example.invalid"}
	entries := []catalog.Entry{
		{ID: "deepseek-model", ProviderKind: "deepseek"},
		{ID: "gemini-4-neon", ProviderKind: "google", Metadata: catalog.Metadata{IsDefault: true}},
		{ID: "gemini-flash-lite", ProviderKind: "google"},
		{ID: "invalid,model", ProviderKind: "google"},
	}
	env, model, err := antigravityCLIConfig(parent, 3891, []byte("fixture-key"), entries)
	want := []string{
		"Path=test", "AGY_LLM_GATEWAY_URL=http://127.0.0.1:3891/agy", "AGY_LLM_GATEWAY_API_KEY=fixture-key",
		"AGY_LLM_GATEWAY_WIRE_PROTOCOL=openai", "AGY_LLM_GATEWAY_MODELS=gemini-4-neon,gemini-flash-lite",
		"AGY_LLM_GATEWAY_TIER_PRO=gemini-4-neon", "AGY_LLM_GATEWAY_TIER_FLASH=gemini-4-neon",
		"AGY_LLM_GATEWAY_TIER_FLASH_LITE=gemini-flash-lite",
	}
	if err != nil || model != "gemini-4-neon" || !slices.Equal(env, want) || parent[1] != "agy_llm_gateway_headers=custom" {
		t.Fatalf("launch configuration mismatch: %v", err)
	}
	if args := antigravityCLIArgs(model); !slices.Equal(args, []string{"--settings", `{"modelProvider":""}`, "--model", model}) {
		t.Fatal("invalid session flags")
	}
	if _, _, err := antigravityCLIConfig(nil, 3891, []byte("fixture-key"), entries[:1]); err != ErrAGYModels {
		t.Fatal("non-Google catalog accepted", err)
	}
}
