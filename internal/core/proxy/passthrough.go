package proxy

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"time"

	"omniproxy/internal/core/routing"
)

// maxPassthroughAttempts 是单次透明转发的账号尝试上限，与 v1 同类设置对齐。
const maxPassthroughAttempts = 3

// servePassthrough 按 v1 语义透明转发：路径、头部与正文原样，状态码原样回传。
//
// 返回 false 表示宿主判定这次请求不能按字节透明转发：正文已经写回 r.Body，
// 调用方必须继续走协议入口的处理流程。
func (s *Server) servePassthrough(w http.ResponseWriter, r *http.Request, path string, access socketAccess) bool {
	if socketUpgradeRequested(r) {
		s.servePassthroughSocket(w, r, path, access)
		return true
	}
	body, ok := s.readPassthroughBody(w, r)
	if !ok {
		return true
	}
	request := PassthroughRequest{
		Method: r.Method, Path: path, Query: r.URL.RawQuery,
		Client: access.client, Header: cloneHeader(r.Header), Body: body,
	}
	if isPassthroughProtocolPath(path) && !s.transparentPassthrough(r.Context(), request) {
		// 正文不能被清零：调用方还要把它当作协议正文继续解析。
		r.Body = io.NopCloser(bytes.NewReader(body))
		return false
	}
	defer clearBytes(body)
	session, err := s.opts.Passthrough.OpenPassthrough(r.Context(), request)
	if err != nil {
		writeFailure(w, safeFailure(r.Context(), err))
		return true
	}
	protocol := passthroughProtocol(path)
	// 正文只改写顶层 model（见 forwardPassthrough），档位仍只旁路解析；
	// 压缩或非 JSON 正文按未指定处理。
	trace, err := s.beginTrace(r.Context(), protocol, "http", recordedClient(access.client, r.Header), ReasoningEffort(protocol, body))
	if err != nil {
		writeFailure(w, err)
		return true
	}
	w.Header().Set("X-Request-ID", trace.ID())
	// 保存客户端正文副本；发往上游时只有顶层 model 会被换成路由后的型号。
	s.recordRequestContent(r.Context(), trace, body)
	status, code := s.forwardPassthrough(w, r, request, session, trace)
	trace.completeLogged(status, code, s.opts.Logger)
	return true
}

// transparentPassthrough 询问宿主能否按字节透明转发；未安装策略时保持原行为。
func (s *Server) transparentPassthrough(ctx context.Context, request PassthroughRequest) bool {
	policy, ok := s.opts.Passthrough.(TransparentPolicy)
	if !ok {
		return true
	}
	return policy.Transparent(ctx, request)
}

// isPassthroughProtocolPath 只让真正的协议端点参与「改走协议入口」的判定：
// 模型目录、分析事件等路径没有可路由的模型，必须保持透明转发。
func isPassthroughProtocolPath(path string) bool {
	switch path {
	case "/v1/responses", "/v1/responses/compact":
		return true
	default:
		return false
	}
}

// readPassthroughBody 只做容量保护，不解压也不解析：压缩正文按原编码转发。
func (s *Server) readPassthroughBody(w http.ResponseWriter, r *http.Request) ([]byte, bool) {
	body, err := io.ReadAll(io.LimitReader(r.Body, MaxPassthroughBytes+1))
	if err != nil {
		writeFailure(w, Failure("request_read_failed", 400))
		return nil, false
	}
	if len(body) > MaxPassthroughBytes {
		writeFailure(w, Failure("request_too_large", 413))
		return nil, false
	}
	return body, true
}

// forwardPassthrough 顺序尝试候选账号；只有宿主判定为明确拒绝才换号。
// 执行前额度拒绝可能被 HTTP 200／429 包装在首事件里，必须在写给客户端之前判定。
func (s *Server) forwardPassthrough(w http.ResponseWriter, r *http.Request, request PassthroughRequest, session PassthroughSession, trace *Trace) (int, string) {
	ctx := r.Context()
	var lastStatus int
	var lastErr error
	var quotaRejection *PassthroughOutcome
	for attempt := 0; attempt < maxPassthroughAttempts; attempt++ {
		target, err := session.Next(ctx)
		if err != nil {
			return s.failPassthrough(w, ctx, lastStatus, lastErr, quotaRejection)
		}
		// 透明转发的其余字节保持原样，只把顶层 model 换成路由后的上游型号：
		// 独立路由模式的客户端可见 ID（“模型(服务商)”）或自定义别名不能直接发给上游。
		// 压缩正文无法安全改写，保持原样转发。
		if attempt == 0 && request.Header.Get("Content-Encoding") == "" {
			if updated, changed := rewritePassthroughModel(request.Body, target.Model); changed {
				request.Body = updated
			}
		}
		attemptRequest := Request{Model: target.Model, Stream: true, Effort: target.Effort}
		// 尝试独立记账：被拒绝的账号不能把父记录的归属改写成自己。
		if beginErr := trace.BeginAttempt(ctx, attemptRequest, target.Snapshot); beginErr != nil {
			clearAttemptHeaders(target.Header)
			session.Done(ctx, target, PassthroughOutcome{})
			writeFailure(w, beginErr)
			return http.StatusServiceUnavailable, "accounting_unavailable"
		}
		resp, err := s.sendPassthrough(ctx, request, target)
		clearAttemptHeaders(target.Header)
		if err != nil {
			_ = trace.EndAttempt(http.StatusBadGateway, "upstream_unavailable")
			session.Done(ctx, target, PassthroughOutcome{})
			lastErr, quotaRejection = err, nil
			continue
		}
		outcome := PassthroughOutcome{StatusCode: resp.StatusCode, RetryAfter: resp.Header.Get("Retry-After")}
		if reset, rejected := inspectPassthroughQuota(resp, time.Now()); rejected {
			// 这段字节是执行前拒绝，不能交付给客户端；按真实重置时间冷却后换号。
			_ = resp.Body.Close()
			outcome.UpstreamQuotaRejected, outcome.QuotaResetAt = true, reset
			_ = trace.EndAttempt(resp.StatusCode, "upstream_quota_exhausted")
			session.Done(ctx, target, outcome)
			lastStatus, lastErr, quotaRejection = resp.StatusCode, nil, &outcome
			if session.Switchable() {
				continue
			}
			break
		}
		if !session.Retryable(target, resp.StatusCode) {
			trace.observeStatus(resp.StatusCode)
			if bindErr := trace.Update(ctx, attemptRequest, target.Snapshot); bindErr != nil {
				_ = resp.Body.Close()
				code := finishPassthroughAttempt(trace, http.StatusServiceUnavailable, "accounting_unavailable")
				session.Done(ctx, target, outcome)
				writeFailure(w, bindErr)
				return http.StatusServiceUnavailable, code
			}
			session.Done(ctx, target, outcome)
			// usage 事务只接受进行中的尝试；必须读完正文后再收尾，否则用量会整笔回滚。
			status, code := s.writePassthroughResponse(w, r, trace, resp, request.Path)
			return status, finishPassthroughAttempt(trace, status, code)
		}
		_ = trace.EndAttempt(resp.StatusCode, "upstream_rejected_request")
		session.Done(ctx, target, outcome)
		lastStatus, lastErr, quotaRejection = resp.StatusCode, nil, nil
		_ = resp.Body.Close()
	}
	return s.failPassthrough(w, ctx, lastStatus, lastErr, quotaRejection)
}

// finishPassthroughAttempt 让记账收尾失败可见，但不追加正文或覆盖真实的取消／流中断原因。
func finishPassthroughAttempt(trace *Trace, status int, code string) string {
	if err := trace.EndAttempt(status, code); err != nil {
		trace.markAccountingFailure()
		if code == "" {
			return "accounting_unavailable"
		}
	}
	return code
}

// failPassthrough 复刻 v1：保留最后一次上游状态码，否则返回网关失败码。
// 全部候选都在执行前被额度拒绝时，客户端统一收到受控 429；请求明细保留真实上游状态码。
func (s *Server) failPassthrough(w http.ResponseWriter, ctx context.Context, lastStatus int, err error, rejected *PassthroughOutcome) (int, string) {
	if rejected != nil {
		writeFailure(w, &Error{Code: "upstream_quota_exhausted", StatusCode: http.StatusTooManyRequests, RetryAfter: quotaRetryAfter(rejected.QuotaResetAt, time.Now())})
		return rejected.StatusCode, "upstream_quota_exhausted"
	}
	if lastStatus != 0 {
		http.Error(w, http.StatusText(lastStatus), lastStatus)
		return lastStatus, "upstream_rejected_request"
	}
	failure, ok := safeFailure(ctx, err).(*Error)
	if !ok {
		failure = &Error{Code: "upstream_unavailable", StatusCode: http.StatusBadGateway}
	}
	writeFailure(w, failure)
	return failure.StatusCode, failure.Code
}

// quotaRetryAfter 把重置时间换算成受控的 Retry-After 秒数；未知或越界时留空。
func quotaRetryAfter(reset time.Time, now time.Time) string {
	if !reset.After(now) {
		return ""
	}
	seconds := int((reset.Sub(now) + time.Second - 1) / time.Second)
	if seconds < 1 || seconds > 86400 {
		return ""
	}
	return strconv.Itoa(seconds)
}

// clearBytes 抹掉正文副本中的请求内容。
func clearBytes(body []byte) {
	for index := range body {
		body[index] = 0
	}
}

// rewritePassthroughModel 只改写透明转发正文的顶层 model。
//
// Codex 的模型目录来自网关：模型独立模式下发布的是 “模型(服务商)”，自定义别名也可能
// 指向别的上游型号；这些 ID 不是上游认识的型号，按字节原样转发会被上游以 400 拒绝。
// 这里只替换 model，其余字段（工具、include、service_tier 等）保持 JSON 语义不变；
// 非 JSON、缺少 model 或型号本来一致时原样返回。
func rewritePassthroughModel(body []byte, model string) ([]byte, bool) {
	if model == "" {
		return body, false
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(body, &fields) != nil || fields == nil {
		return body, false
	}
	var current string
	if json.Unmarshal(fields["model"], &current) != nil || current == model {
		return body, false
	}
	rewritten, err := routing.RewriteModel(body, model)
	if err != nil {
		return body, false
	}
	return rewritten, true
}

// socketUpgradeRequested 只认 Upgrade: websocket，与客户端实际协商一致。
func socketUpgradeRequested(r *http.Request) bool {
	return hasToken(r.Header.Get("Connection"), "upgrade") && equalFoldToken(r.Header.Get("Upgrade"), "websocket")
}
