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

func (s *Service) requestCatalog(ctx context.Context, request proxy.Request) ([]catalog.Entry, error) {
	if request.Client == agentendpoint.AntigravityCLI {
		return s.AntigravityCLICatalog(ctx)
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
