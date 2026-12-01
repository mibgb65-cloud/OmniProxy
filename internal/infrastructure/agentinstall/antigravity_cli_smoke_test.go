//go:build windows

package agentinstall

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	catalog "omniproxy/internal/core/modelcatalog"
	"omniproxy/internal/core/proxy"
	"omniproxy/internal/provider/antigravity"
)

type agyTransport func(*http.Request) (*http.Response, error)

func (f agyTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// 可选实机契约：使用隔离配置、假 Key 和假上游，既不读取账号也不消耗真实额度。
func TestInstalledAntigravityCLIThroughMockGateway(t *testing.T) {
	if os.Getenv("OMNIPROXY_AGY_QA") != "1" {
		t.Skip("set OMNIPROXY_AGY_QA=1 to run the installed agy smoke test")
	}
	path, err := AntigravityCLIPath()
	if err != nil {
		t.Fatal(err)
	}
	fakeKey := "fixture-local-access-key"
	var calls, offRoute atomic.Int32
	upstream := antigravity.New(agyTransport(func(r *http.Request) (*http.Response, error) {
		calls.Add(1)
		if !strings.HasSuffix(r.URL.Path, ":streamGenerateContent") || r.Header.Get("Authorization") != "Bearer fixture-subscription-token" {
			t.Error("unexpected upstream protocol or auth")
		}
		body := `data: {"response":{"candidates":[{"content":{"parts":[{"text":"loopback-ok"}]},"finishReason":"STOP"}],"usageMetadata":{"promptTokenCount":9,"candidatesTokenCount":3}}}` + "\n\n"
		return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"text/event-stream"}}, Body: io.NopCloser(strings.NewReader(body))}, nil
	}))
	gateway := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/agy/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer "+fakeKey {
			offRoute.Add(1)
			w.WriteHeader(400)
			return
		}
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, proxy.MaxRequestBytes))
		if err != nil {
			t.Error("cannot read CLI request")
			w.WriteHeader(400)
			return
		}
		req, err := proxy.ParseAntigravityRequest(body)
		if err == nil {
			req.Body, err = proxy.StripClientEffort("antigravity-cli", "chat", req.Body)
		}
		if err == nil {
			err = upstream.Forward(r.Context(), antigravity.Credentials{AccessToken: "fixture-subscription-token", Project: "fixture-project"}, req, func(response proxy.Response) error {
				w.Header().Set("Content-Type", response.ContentType)
				w.WriteHeader(response.StatusCode)
				_, err := io.Copy(w, response.Body)
				return err
			})
		}
		if err != nil {
			t.Errorf("CLI request rejected by Chat adapter: %v", err)
			w.WriteHeader(400)
		}
	}))
	defer gateway.Close()
	home := t.TempDir()
	setup := map[string]string{
		".gemini/antigravity-cli/settings.json": `{"modelProvider":"gemini"}`,
		".gemini/config/config.json":            fmt.Sprintf(`{"models":{"listSource":%q}}`, gateway.URL+"/outside/v1/models?format=antigravity"),
	}
	for rel, value := range setup {
		target := filepath.Join(home, rel)
		if err := os.MkdirAll(filepath.Dir(target), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, []byte(value), 0600); err != nil {
			t.Fatal(err)
		}
	}
	port := gateway.Listener.Addr().(*net.TCPAddr).Port
	parent := []string{"HTTP_PROXY=http://127.0.0.1:1", "HTTPS_PROXY=http://127.0.0.1:1", "NO_PROXY=127.0.0.1"}
	for _, name := range []string{"HOME", "USERPROFILE", "APPDATA", "LOCALAPPDATA", "TEMP", "TMP", "PROGRAMDATA"} {
		parent = append(parent, name+"="+home)
	}
	env, model, err := antigravityCLIConfig(parent, port, []byte(fakeKey), []catalog.Entry{{ID: "gemini-4-neon-low", ProviderKind: "google"}})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	args := append(antigravityCLIArgs(model), "--print", "Reply only loopback-ok.", "--print-timeout", "10s")
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Env, cmd.Dir = env, home
	out, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(out), "loopback-ok") || calls.Load() == 0 || offRoute.Load() != 0 {
		t.Fatalf("agy smoke: err=%v, upstream calls=%d, off-route=%d; output: %.600s", err, calls.Load(), offRoute.Load(), out)
	}
}
