// Package gateway 协调账号凭证、提供商适配器和独立代理核心。
package gateway

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"omniproxy/internal/application/account"
	"omniproxy/internal/application/provider"
	"omniproxy/internal/core/proxy"
	core "omniproxy/internal/core/routing"
	"omniproxy/internal/core/syncgate"
	"omniproxy/internal/provider/antigravity"
	"omniproxy/internal/provider/atria"
	"omniproxy/internal/provider/chatgpt"
	"omniproxy/internal/provider/deepseek"
	"omniproxy/internal/provider/dumate"
	"omniproxy/internal/provider/google"
	"omniproxy/internal/provider/howtofix"
	"omniproxy/internal/provider/kimi"
	"omniproxy/internal/provider/mimo"
	"omniproxy/internal/provider/minimax"
	"omniproxy/internal/provider/openai"
	"omniproxy/internal/provider/oxionai"
	"omniproxy/internal/provider/river"
	"omniproxy/internal/provider/stepfun"
	"omniproxy/internal/provider/workbuddyai"
)

// ProviderReader 只读取已保存的提供商，不修改其他功能的配置。
type ProviderReader interface {
	List(context.Context) ([]provider.Configuration, error)
}

// AccountAccess 只在回调内使用已有凭证，不向调用方返回完整密钥。
type AccountAccess interface {
	List(context.Context) ([]account.Item, error)
	UseAPIKey(context.Context, string, func([]byte) error) error
	// UseDuMateCredentials 只在回调内解密 Cookie 登录态。
	UseDuMateCredentials(context.Context, string, func(account.Item, dumate.Credentials) error) error
}

// Info 包含运行快照和本版实际支持的协议。
type Info struct {
	Runtime               proxy.Status `json:"runtime"`
	Models                []string     `json:"models"`
	Protocol              string       `json:"protocol"`
	RequestTimeoutSeconds int          `json:"requestTimeoutSeconds"`
}

// Service 复用账号与提供商服务，不持有或缓存明文密钥。
type Service struct {
	codexCredentials  syncgate.Gate
	failover          *failoverState
	failoverEnabled   func(context.Context) (bool, error)
	rotationMode      func(context.Context) (string, error)
	riverRotationMode func(context.Context) (string, error)
	// googleSettings 读取 Google 订阅账号的轮换方式与档位偏好。
	googleSettings func(context.Context) (GoogleSettings, error)
	rotation       rotationState
	server         *proxy.Server
	providers      ProviderReader
	accounts       AccountAccess
	client         *deepseek.Client
	log            *slog.Logger
	timeout        time.Duration
	router         Router
	subscription   SubscriptionAccess
	// upstreamBase 读取 Codex 透明转发的上游基址；nil 时用默认官方端点。
	upstreamBase    func(context.Context) (string, error)
	chatgpt         *chatgpt.Client
	openAI          *openai.Client
	atria           *atria.Client
	river           *river.Client
	oxionai         *oxionai.Client
	howtofix        *howtofix.Client
	google          *google.Client
	mimo            *mimo.Client
	stepfun         *stepfun.Client
	kimi            *kimi.Client
	minimax         *minimax.Client
	googleResources GoogleResourceObserver
	googleAuth      GoogleSubscriptionAccess
	// googleQuota 是 Google 订阅的额度预筛；nil 时只看运行期冷却。
	googleQuota GoogleQuotaGate
	// googlePrompt 读取「Google 订阅按原文发送 system prompt」的用户设置；nil 时打散。
	googlePrompt func() bool
	antigravity  *antigravity.Client
	// DuMate 的 token 缓存与 HTTP 客户端跨请求复用，避免每条消息重新换取 token。
	dumateTokens  *dumate.TokenCache
	dumateConsole *dumate.Console
	dumateClient  *dumate.Client
	// WorkBuddy 订阅通道：登录令牌由应用层受控借出，客户端只发固定上游请求。
	// 国际版与国内版的站点、指纹与 Messages 能力不同，按 kind 各用一个客户端。
	workbuddyMu   sync.Mutex
	workbuddy     map[string]*workbuddyai.Client
	workbuddyAuth WorkBuddySubscriptionAccess
}

// New 创建尚未启动的网关；测试可注入本机上游传输与临时数据库。
func New(opts proxy.Options, providers ProviderReader, accounts AccountAccess, client *deepseek.Client) *Service {
	if client == nil {
		client = deepseek.New(nil)
	}
	if opts.RequestTimeout <= 0 {
		opts.RequestTimeout = 120 * time.Second
	}
	s := &Service{providers: providers, accounts: accounts, client: client, chatgpt: chatgpt.New(nil), log: opts.Logger, timeout: opts.RequestTimeout}
	s.failover = newFailoverState()
	s.failoverEnabled = opts.FailoverEnabled
	s.openAI = openai.New(nil)
	s.atria = atria.New(nil)
	s.river = river.New(nil)
	s.oxionai = oxionai.New(nil)
	s.howtofix = howtofix.New(nil)
	s.google = google.New(nil)
	s.antigravity = antigravity.New(nil)
	s.mimo = mimo.New(nil)
	s.stepfun = stepfun.New(nil)
	s.kimi = kimi.New(nil)
	s.minimax = minimax.New(nil)
	s.dumateTokens = dumate.NewTokenCache()
	s.dumateConsole = dumate.NewConsole(nil)
	s.dumateClient = dumate.New(nil)
	s.workbuddy = map[string]*workbuddyai.Client{}
	opts.Upstream, opts.Models = s, deepseek.Models()
	// Codex 入口走 v1 形态的透明转发；其余入口仍由 Forward 处理。
	opts.Passthrough = s
	s.server = proxy.New(opts)
	return s
}

// Info 只读取内存运行状态，不进行上游请求。
func (s *Service) Info() Info {
	models, err := s.AvailableModels(context.Background())
	if err != nil {
		models = []string{}
		if s.log != nil {
			s.log.Warn("gateway model catalog unavailable", "module", "gateway", "code", "catalog_unavailable")
		}
	}
	return Info{Runtime: s.server.Status(), Models: models, Protocol: "Chat Completions / Responses / Messages", RequestTimeoutSeconds: int(s.timeout / time.Second)}
}

// RuntimeStatus 不读取模型目录，供仅需要监听地址的启动入口使用。
func (s *Service) RuntimeStatus() proxy.Status { return s.server.Status() }

// Start 启动本机服务，配置不齐全时仍可启动并返回明确的请求错误。
func (s *Service) Start() (Info, error) { _, err := s.server.Start(); return s.Info(), err }

// Stop 关闭监听并取消正在进行的上游调用。
func (s *Service) Stop(ctx context.Context) (Info, error) {
	_, err := s.server.Stop(ctx)
	return s.Info(), err
}

// SetPort 切换监听端口；运行中会先停止再在新端口上恢复监听。
func (s *Service) SetPort(ctx context.Context, port int) (Info, error) {
	_, err := s.server.SetPort(ctx, port)
	return s.Info(), err
}

// OnStatus 将核心状态变更交给桌面适配层，不让 Core 依赖 Wails。
func (s *Service) OnStatus(listener func(proxy.Status)) { s.server.OnStatus(listener) }

// Forward 在响应被接受前按同池计划有限切换；每次调用结束后才进入下一账号。
func (s *Service) Forward(ctx context.Context, request proxy.Request, consume func(proxy.Response) error) error {
	return s.forwardWithFailover(ctx, request, consume)
}

type target struct {
	authMethod string
	mimo       *mimo.Options
	stepfun    *stepfun.Options
	kimi       *kimi.Options
	minimax    *minimax.Options
	updatedAt  string
	snapshot   proxy.TargetSnapshot
	accountID  string
	baseURL    string
	kind       string
}

func (s *Service) selectTarget(ctx context.Context) (target, error) {
	if s.providers == nil || s.accounts == nil {
		return target{}, proxy.Failure("invalid_configuration", 503)
	}
	providers, err := s.providers.List(ctx)
	if err != nil {
		return target{}, proxy.Failure("configuration_unavailable", 503)
	}
	accounts, err := s.accounts.List(ctx)
	if err != nil {
		return target{}, proxy.Failure("configuration_unavailable", 503)
	}
	allowed := make(map[string]bool)
	baseURLs := make(map[string]string)
	for _, provider := range providers {
		if provider.Enabled && provider.Kind == "deepseek" {
			allowed[provider.ID] = true
			baseURLs[provider.ID] = provider.BaseURL
		}
	}
	if len(allowed) == 0 {
		return target{}, proxy.Failure("no_enabled_deepseek_provider", 503)
	}
	candidates := make([]core.Account, 0, len(accounts))
	for _, item := range accounts {
		candidates = append(candidates, core.Account{ID: item.ID, ProviderID: item.ProviderID, CreatedAt: item.CreatedAt, Enabled: item.Enabled})
	}
	selected, _, code := core.SelectAccount(candidates, allowed, "")
	if code != "" {
		if code == "configuration_unavailable" {
			return target{}, proxy.Failure(code, 503)
		}
		return target{}, proxy.Failure("no_enabled_deepseek_account", 503)
	}
	result := target{accountID: selected.ID, baseURL: baseURLs[selected.ProviderID]}
	for _, p := range providers {
		for _, a := range accounts {
			if a.ID == selected.ID && p.ID == selected.ProviderID {
				result.snapshot = snapshotTarget(p, a)
			}
		}
	}
	return result, nil
}
