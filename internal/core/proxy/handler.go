package proxy

import (
	"context"
	"errors"
	"io"
	"mime"
	"net/http"
	"strings"
	"time"

	"omniproxy/internal/core/agentendpoint"
)

// ServeHTTP 只开放固定模型／推理／压缩端点，不提供通用 URL 转发能力。
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
	if !s.allowLocalRequest(r) {
		writeFailure(w, Failure("local_access_only", 403))
		return
	}
	resolved, valid := resolveEntry(r, s.opts.Passthrough != nil)
	if !valid {
		writeFailure(w, Failure("not_found", 404))
		return
	}
	// Codex 入口按 v1 语义透明转发：前缀之后不再有端点白名单。
	fromCodexEntry := false
	if resolved.passthrough && isTransparentPath(resolved.path) {
		client, key, byPrefix, authErr := s.authorizeEntry(r.Context(), r, resolved)
		if authErr != nil {
			writeFailure(w, authErr)
			return
		}
		access := socketAccess{client: client, key: key, prefix: resolved.prefix, byPrefix: byPrefix}
		// 宿主判定不能透明转发时，正文已写回 r.Body，继续走下面的协议流程。
		if s.servePassthrough(w, r, resolved.path, access) {
			return
		}
		fromCodexEntry = true
	}
	path, prefix := resolved.path, resolved.prefix
	if !validModelQuery(path, r.URL.RawQuery) {
		writeFailure(w, Failure("invalid_request", 400))
		return
	}
	client, key, byPrefix, authErr := s.authorizeEntry(r.Context(), r, resolved)
	if authErr != nil {
		writeFailure(w, authErr)
		return
	}
	if client == "" && resolved.passthrough {
		client = "codex"
	}
	if clientAllowed(resolved.clients, agentendpoint.AntigravityCLI) && client != agentendpoint.AntigravityCLI {
		writeFailure(w, Failure("unauthorized", 401))
		return
	}
	if client == agentendpoint.AntigravityCLI && path != "/v1/models" && path != "/v1/chat/completions" {
		writeFailure(w, Failure("not_found", 404))
		return
	}
	var metadata CodexMetadata
	if path == "/v1/responses" || path == "/v1/responses/compact" {
		var err error
		metadata, err = readCodexMetadata(r.Header)
		if err != nil {
			writeFailure(w, err)
			return
		}
	}
	if path == "/v1/responses" && r.Method == http.MethodGet && strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
		if err := s.webSocketPolicy(r.Context()); err != nil {
			writeFailure(w, err)
			return
		}
		s.serveResponsesSocket(w, r, socketAccess{key: key, prefix: prefix, client: client, byPrefix: byPrefix}, metadata)
		return
	}
	if path == "/v1/models" && r.Method == http.MethodGet {
		s.writeModelCatalog(w, r, false, client)
		return
	}
	if path == "/v1/codex-models" && r.Method == http.MethodGet {
		s.writeModelCatalog(w, r, true, client)
		return
	}
	if path != "/v1/chat/completions" && path != "/v1/responses" && path != "/v1/messages" && path != "/v1/responses/compact" {
		writeFailure(w, Failure("not_found", 404))
		return
	}
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeFailure(w, Failure("method_not_allowed", 405))
		return
	}
	protocol := strings.TrimPrefix(path, "/v1/")
	if protocol == "responses/compact" {
		protocol = "responses"
	}
	if protocol == "chat/completions" {
		protocol = "chat"
	}
	contentType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || contentType != "application/json" {
		writeFailure(w, Failure("invalid_content_type", 415))
		return
	}
	if r.Header.Get("Content-Encoding") != "" {
		writeFailure(w, Failure("invalid_content_type", 415))
		return
	}
	if len(r.Header.Values("User-Agent")) > 1 || !ValidClientUserAgent(r.UserAgent()) {
		writeFailure(w, Failure("invalid_request", 400))
		return
	}
	// 在读取正文前占用并发名额，避免大量并行正文绕过上游并发限制占用内存。
	select {
	case s.slots <- struct{}{}:
		defer func() { <-s.slots }()
	default:
		writeFailure(w, Failure("gateway_busy", 429))
		return
	}
	// 正文尚未读取，档位在解析后由 Trace.Update 补写。
	// 首条记录与 passthrough 一样写入细化后的运行形态，否则共用接入 Key 的
	// CLI 与桌面端无法区分。
	trace, err := s.beginTrace(r.Context(), protocol, "http", recordedClient(client, r.Header), "")
	if err != nil {
		writeFailure(w, err)
		return
	}
	w.Header().Set("X-Request-ID", trace.ID())
	writer := &trackedWriter{ResponseWriter: w, trace: trace}
	w = writer
	defer func() { trace.completeLogged(writer.status, writer.code, s.opts.Logger) }()
	controller := http.NewResponseController(w)
	if err := controller.SetReadDeadline(time.Now().Add(15 * time.Second)); err != nil && !errors.Is(err, http.ErrNotSupported) {
		writeFailure(w, Failure("request_read_failed", 400))
		return
	}
	bodyLimit := requestBodyLimit(path)
	if isAntigravityClient(client) {
		bodyLimit = MaxResponsesRequestBytes
	}
	r.Body = http.MaxBytesReader(w, r.Body, int64(bodyLimit))
	body, err := io.ReadAll(r.Body)
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeFailure(w, Failure("request_too_large", 413))
		} else {
			writeFailure(w, Failure("request_read_failed", 400))
		}
		return
	}
	if err := controller.SetReadDeadline(time.Time{}); err != nil && !errors.Is(err, http.ErrNotSupported) {
		writeFailure(w, Failure("request_read_failed", 400))
		return
	}
	body, err = NormalizeClientBody(client, body)
	if err != nil {
		writeFailure(w, err)
		return
	}
	request, err := ParseClientRequest(client, path, body)
	if err != nil {
		writeFailure(w, err)
		return
	}
	request.Trace = trace
	request.Client = client
	request.ClientUserAgent = r.UserAgent()
	request.CodexMetadata = metadata
	request.FromCodexEntry = fromCodexEntry
	if err := trace.Update(r.Context(), request, TargetSnapshot{}); err != nil {
		writeFailure(w, err)
		return
	}
	// 客户端正文只在这里采集一次：路由改写后的正文属于上游请求形态，不再重复保存。
	s.recordRequestContent(r.Context(), trace, request.Body)
	ctx, cancel := context.WithTimeout(r.Context(), s.clientRequestTimeout(client, request))
	defer cancel()
	if router, ok := s.opts.Upstream.(RequestRouter); ok {
		request, err = router.RouteRequest(ctx, request)
		if err != nil {
			writeFailure(w, safeFailure(ctx, err))
			return
		}
		if len(request.Body) > bodyLimit {
			writeFailure(w, Failure("request_too_large", 413))
			return
		}
	}
	// 档位已在路由选型时用掉，转发前必须移除：上游适配器按白名单校验生成参数。
	request.Body, err = StripClientEffort(client, request.Protocol, request.Body)
	if err != nil {
		writeFailure(w, err)
		return
	}
	if !s.supportsModel(request.Model) && request.ProviderID == "" {
		writeFailure(w, Failure("unsupported_model", 400))
		return
	}
	committed := false
	// Antigravity 桌面端的响应头预算只有 60 秒，而上游可能先想几分钟才回第一个分片；
	// 先提交响应头并保活，避免把「上游还在思考」显示成网关无响应。
	var stopStreamHeaders func()
	if needsEarlyStreamHeaders(client, request.Stream) {
		stopStreamHeaders = startStreamHeaderKeeper(w, &committed)
		defer stopStreamHeaders()
	}
	err = s.opts.Upstream.Forward(ctx, request, func(response Response) error {
		if stopStreamHeaders != nil {
			stopStreamHeaders()
		}
		return copyResponse(w, response, request.Stream, &committed, responseProtocol(request))
	})
	if stopStreamHeaders != nil {
		// 失败时也先停保活，保证错误响应不与心跳并发写。
		stopStreamHeaders()
	}
	if err != nil && !committed {
		writeFailure(w, safeFailure(ctx, err))
	}
	if err != nil {
		writer.code = safeFailure(ctx, err).(*Error).Code
	}
	// 已发送响应头后无法改写 HTTP 状态；中断连接，让客户端明确感知未完成的响应。
	if err != nil && committed {
		panic(http.ErrAbortHandler)
	}
}
