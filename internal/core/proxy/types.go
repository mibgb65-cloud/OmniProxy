// Package proxy 实现独立于桌面、数据库和提供商的本机 HTTP 代理。
package proxy

import (
	"context"
	"io"
	"log/slog"
	"time"
)

const (
	MaxRequestBytes = 2 << 20
	// Responses 图片以 Base64 内嵌；使用独立有界容量，不放大普通 Chat Completions。
	MaxResponsesRequestBytes = 16 << 20
	// 首事件会回显工具定义；订阅推断和 Responses 两种传输使用一致的有界容量。
	MaxResponsesEventBytes = 2 << 20
	// 百万上下文的文本及 JSON 编码可能超过 2 MiB，Messages 使用独立的有界容量。
	MaxMessagesRequestBytes = 16 << 20
	// 对齐 Messages 官方的单请求消息上限；工具结果转换后也不能无限膨胀。
	MaxConversationMessages = 100000
	maxResponseBytes        = 8 << 20
	maxStreamBytes          = 32 << 20
)

// Request 保留协议正文；只解析代理需要的模型和流式标志。
type Request struct {
	CodexMetadata CodexMetadata
	// Client 由网关鉴权填入，用于限制专用入口的路由范围。
	Client string
	// Compaction 仅由固定 HTTP 端点设置，不接受正文声明或跨协议伪造。
	Compaction   bool
	Candidates   []AccountCandidate
	FixedAccount bool
	// 仅有界保留真实客户端标识供要求工具身份的上游使用，不包含认证头或进入日志。
	ClientUserAgent  string
	AccountUpdatedAt string
	Trace            *Trace
	Protocol         string
	// 只由网关完成 Messages → Chat 转换后设置，不能从客户端 JSON 赋值。
	ConvertedFromMessages bool
	// FromCodexEntry 只由 Codex 透明入口改走协议处理时设置：客户端按 OpenAI 契约
	// 构造正文，交给其它服务商前需要适配，不能从客户端 JSON 赋值。
	FromCodexEntry bool
	Body           []byte
	Model          string
	// Effort 是本次请求携带的推理档位；空串表示客户端没有指定，不能当成默认值。
	Effort string
	// PromptAsWritten 只由网关按用户设置填入：Google 订阅按原文发送 system prompt，
	// 不打散会被上游拒绝的行。
	PromptAsWritten bool
	// LastCandidate 只由 failover 填入：这是最后一个候选，已记录拒绝的 prompt 仍要发送。
	LastCandidate bool
	Stream        bool
	// 路由目标由受信解析器填入，HTTP 正文不能指定这些字段。
	ProviderID string
	AccountID  string
}

// Response 只允许提供商返回有限的非敏感响应元数据。
type Response struct {
	// 仅固定提供商确认首个完整事件明确拒绝执行时设置，不用于一般流中错误。
	PreExecutionQuotaRejected bool
	QuotaResetAt              time.Time
	// ContentTypeInferred 只标记提供商已验证并补全的缺失类型，不放宽 Core 校验。
	ContentTypeInferred bool
	// 类型推断仅携带固定原因和有界预读大小，禁止携带响应正文或动态错误消息。
	ContentTypeInferenceReason string
	ContentTypeInferenceBytes  int
	StatusCode                 int
	ContentType                string
	RetryAfter                 string
	Body                       io.Reader
}

// Upstream 在 consume 完成前持有响应资源，不能向 Core 暴露凭证。
type Upstream interface {
	Forward(context.Context, Request, func(Response) error) error
}

// RequestRouter 在白名单检查前解析别名；未实现此能力的上游保持原行为。
type RequestRouter interface {
	RouteRequest(context.Context, Request) (Request, error)
}

// ModelCatalog 动态提供已配置别名，不把配置读取失败解释为无模型。
type ModelCatalog interface {
	AvailableModels(context.Context) ([]string, error)
}

// Status 是无敏感数据的运行状态快照。
type Status struct {
	State     string `json:"state"`
	Address   string `json:"address"`
	Port      int    `json:"port"`
	StartedAt string `json:"startedAt"`
	ErrorCode string `json:"errorCode"`
}

// Options 配置代理的资源边界；Port 为 0 时由系统分配，供隔离测试使用。
type Options struct {
	FailoverEnabled  func(context.Context) (bool, error)
	WebSocketAllowed func(context.Context) (bool, error)
	// RecordRequestContent 报告是否保存请求正文；nil 表示不记录。
	RecordRequestContent func(context.Context) (bool, error)
	Observer             RequestObserver
	// Authorize 校验接入 Key，并在通过时返回受管客户端标识；空标识表示无法归属。
	Authorize func(context.Context, string) (string, bool)
	// PrefixAccess 在接入 Key 不可用时判定固定入口前缀是否放行，返回归属客户端。
	// 仅用于无法携带接入 Key 的客户端（Codex 保留官方登录），nil 表示一律不放行。
	PrefixAccess func(context.Context, string) (string, bool)
	// Passthrough 为非 nil 时，Codex 入口按 v1 语义透明转发；nil 保持固定端点流程。
	Passthrough    PassthroughBinding
	Port           int
	RequestTimeout time.Duration
	// SocketHandshakeTimeout 仅约束透明 WebSocket 建连，不限制已建立连接的寿命。
	SocketHandshakeTimeout time.Duration
	MaxConcurrent          int
	Upstream               Upstream
	Models                 []string
	Logger                 *slog.Logger
}

// Error 的 Code 可用于 UI 和协议错误；禁止放入原始上游正文、凭证或请求内容。
type Error struct {
	RetryAfter   string
	Code         string
	StatusCode   int
	imageContent bool
}

func (e *Error) Error() string { return "gateway: " + e.Code }

// Failure 创建安全的边界错误。
func Failure(code string, status int) error { return &Error{Code: code, StatusCode: status} }
