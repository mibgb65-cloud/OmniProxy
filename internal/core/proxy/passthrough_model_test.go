package proxy

import (
	"encoding/json"
	"strings"
	"testing"
)

// 独立路由模式发布的是 “模型(服务商)”。透明转发必须把它换成上游型号，其余字段保持原样。
func TestRewritePassthroughModelOnlyChangesTopLevelModel(t *testing.T) {
	body := []byte(`{"model":"gpt-6.2-sol(OpenAI)","stream":true,"service_tier":"priority","reasoning":{"effort":"xhigh"},"include":["reasoning.encrypted_content"],"input":[{"role":"user","content":"hi"}]}`)
	rewritten, changed := rewritePassthroughModel(body, "gpt-6.2-sol")
	if !changed {
		t.Fatal("decorated model not rewritten")
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(rewritten, &fields) != nil {
		t.Fatal("rewritten body unreadable")
	}
	var model string
	if json.Unmarshal(fields["model"], &model) != nil || model != "gpt-6.2-sol" {
		t.Fatalf("model = %q", model)
	}
	for _, key := range []string{"stream", "service_tier", "reasoning", "include", "input"} {
		if string(fields[key]) != string(mustField(t, body, key)) {
			t.Fatalf("field %q changed: %s", key, fields[key])
		}
	}

	// 型号一致、没有 model、非 JSON：一律不改写，保持透明转发的原有语义。
	for _, test := range []struct {
		name, body, model string
	}{
		{"same", `{"model":"gpt-6.2-sol","input":[]}`, "gpt-6.2-sol"},
		{"missing", `{"input":[]}`, "gpt-6.2-sol"},
		{"not-json", `not json`, "gpt-6.2-sol"},
		{"no-upstream", `{"model":"gpt-6.2-sol(OpenAI)"}`, ""},
	} {
		if updated, changed := rewritePassthroughModel([]byte(test.body), test.model); changed || string(updated) != test.body {
			t.Fatalf("%s: body rewritten unexpectedly", test.name)
		}
	}
}

func mustField(t *testing.T, body []byte, key string) json.RawMessage {
	t.Helper()
	var fields map[string]json.RawMessage
	if json.Unmarshal(body, &fields) != nil {
		t.Fatal("fixture unreadable")
	}
	return fields[key]
}

// ClearBytes 清空正文副本后不影响已返回的改写结果。
func TestRewritePassthroughModelKeepsOtherFieldsAfterCopy(t *testing.T) {
	body := []byte(`{"model":"a(Google)","messages":[{"role":"user","content":"keep"}]}`)
	rewritten, changed := rewritePassthroughModel(body, "a")
	if !changed || !strings.Contains(string(rewritten), `"keep"`) {
		t.Fatalf("unexpected rewrite: %s %t", rewritten, changed)
	}
}
