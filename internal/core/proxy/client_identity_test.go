package proxy

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestClientIdentityBoundaries(t *testing.T) {
	for _, v := range []string{"", "client/1.0 (windows)", strings.Repeat("x", 1024)} {
		if !ValidClientUserAgent(v) {
			t.Fatal("valid identity rejected")
		}
	}
	for _, v := range []string{"client\r\nAuthorization: private", "client\x00", "非ASCII", strings.Repeat("x", 1025)} {
		if ValidClientUserAgent(v) {
			t.Fatal("unsafe identity accepted")
		}
	}
}

type beginObserver struct {
	begun RequestEvent
	calls int
}

func (o *beginObserver) Begin(_ context.Context, e RequestEvent) error {
	o.begun, o.calls = e, o.calls+1
	return nil
}
func (o *beginObserver) Update(context.Context, RequestEvent) error { return nil }
func (o *beginObserver) Finish(context.Context, RequestEvent) error { return nil }

// 接入 Key 识别出的客户端必须随首条记录写入，否则请求无法按 Agent 归属。
func TestServeHTTPPassesAuthorizedClientToAccounting(t *testing.T) {
	observer := &beginObserver{}
	server := New(Options{Port: 0, Models: []string{"gpt-test"}, Observer: observer,
		Authorize: func(_ context.Context, key string) (string, bool) { return "codex", key == "agent-key" },
		Upstream:  upstreamFunc(func(_ context.Context, _ Request, _ func(Response) error) error { return nil })})
	body := strings.NewReader(`{"model":"gpt-test","input":[{"role":"user","content":"hi"}]}`)
	request := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:0/v1/responses", body)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-Api-Key", "agent-key")
	server.ServeHTTP(httptest.NewRecorder(), request)
	if observer.begun.Client != "codex" {
		t.Fatal("authorized client not recorded", observer.begun.Client)
	}
	// 未通过鉴权的请求直接拒绝，不能产生归属错误或空白记录。
	denied := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:0/v1/responses", strings.NewReader(`{"model":"gpt-test","input":[]}`))
	denied.Header.Set("Content-Type", "application/json")
	denied.Header.Set("X-Api-Key", "wrong-key")
	recorder := httptest.NewRecorder()
	server.ServeHTTP(recorder, denied)
	if recorder.Code != http.StatusUnauthorized || observer.calls != 1 {
		t.Fatal("unauthorized request recorded", recorder.Code, observer.calls)
	}
}

// CLI 会读取桌面端的网关配置，两者共用同一接入 Key；首条记录必须按来源标识细化，
// 否则 agy 的请求会被记成桌面端。
func TestServeHTTPAttributesAntigravityRuntimesByUserAgent(t *testing.T) {
	body := `{"model":"gemini-4-neon-high","messages":[{"role":"user","content":"hi"}],"stream":false}`
	for _, test := range []struct {
		userAgent, want string
	}{
		{"antigravity/cli/1.5.21 (aidev_client; os_type=windows; arch=amd64; auth_method=gateway)", "antigravity-cli"},
		{"antigravity/hub/2.30.0 aidev_client; os_type=windows", "antigravity"},
	} {
		observer := &beginObserver{}
		server := New(Options{Port: 0, Models: []string{"gemini-4-neon-high"}, Observer: observer,
			Authorize: func(_ context.Context, key string) (string, bool) { return "antigravity", key == "agent-key" },
			Upstream: upstreamFunc(func(_ context.Context, _ Request, _ func(Response) error) error {
				return nil
			})})
		request := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:0/v1/chat/completions", strings.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		request.Header.Set("X-Api-Key", "agent-key")
		request.Header.Set("User-Agent", test.userAgent)
		server.ServeHTTP(httptest.NewRecorder(), request)
		if observer.calls != 1 || observer.begun.Client != test.want {
			t.Fatalf("user agent %q recorded as %q, want %q", test.userAgent, observer.begun.Client, test.want)
		}
	}
}
