package gateway

import (
	"context"

	"omniproxy/internal/core/agentendpoint"
	catalog "omniproxy/internal/core/modelcatalog"
	"omniproxy/internal/core/proxy"
	"omniproxy/internal/provider/deepseek"
)

func (s *Service) AntigravityCLICatalog(ctx context.Context) ([]catalog.Entry, error) {
	source, ok := s.router.(interface {
		AntigravityCLICatalog(context.Context) ([]catalog.Entry, error)
	})
	if !ok {
		return nil, proxy.Failure("model_catalog_unavailable", 503)
	}
	return source.AntigravityCLICatalog(ctx)
}

// AntigravityCatalog 是 Antigravity 桌面端看到的目录：只有 Google 通道且用原始模型 ID。
// 未实现作用域目录的上游退回全局目录（仍由 AntigravityJSON 过滤 Google）。
func (s *Service) AntigravityCatalog(ctx context.Context) ([]catalog.Entry, error) {
	if source, ok := s.router.(interface {
		AntigravityCatalog(context.Context) ([]catalog.Entry, error)
	}); ok {
		return source.AntigravityCatalog(ctx)
	}
	return s.Catalog(ctx)
}

func (s *Service) requestCatalog(ctx context.Context, request proxy.Request) ([]catalog.Entry, error) {
	if request.Client == agentendpoint.AntigravityCLI {
		return s.AntigravityCLICatalog(ctx)
	}
	if request.Client == agentendpoint.AntigravityDesktop {
		return s.AntigravityCatalog(ctx)
	}
	return s.Catalog(ctx)
}

// Catalog 只读取可解析的模型配置，网关停止时仍可用于客户端接入。
func (s *Service) Catalog(ctx context.Context) ([]catalog.Entry, error) {
	if source, ok := s.router.(interface {
		Catalog(context.Context) ([]catalog.Entry, error)
	}); ok {
		return source.Catalog(ctx)
	}
	ids, err := s.AvailableModels(ctx)
	if err != nil {
		return nil, err
	}
	entries := make([]catalog.Entry, 0, len(ids))
	for _, id := range ids {
		entry := catalog.Entry{ID: id, Name: id, Metadata: deepseek.ModelMetadata(id)}
		if entry.Metadata.ContextWindow != nil {
			entry.ProviderKind = "deepseek"
		}
		entries = append(entries, entry)
	}
	return catalog.Normalize(entries)
}
