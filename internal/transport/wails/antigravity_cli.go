package wails

import (
	"context"
	"errors"
	"time"

	"omniproxy/internal/core/agentendpoint"
	"omniproxy/internal/infrastructure/agentinstall"
)

// AgentLaunchAntigravityCLI 仅在用户选择工作目录后启动交互 CLI，不接管默认登录配置。
func (s *AppService) AgentLaunchAntigravityCLI(english bool) (bool, error) {
	if s.agents == nil || s.gateway == nil {
		return false, errors.New("agent: unavailable")
	}
	if _, err := agentinstall.AntigravityCLIPath(); err != nil {
		return false, err
	}
	if s.gateway.RuntimeStatus().State != "running" {
		return false, errors.New("agent: agy_gateway_stopped")
	}
	title := "选择 Antigravity CLI 工作目录"
	if english {
		title = "Select an Antigravity CLI workspace"
	}
	dir, err := s.SelectDirectory(title)
	if err != nil || dir == "" {
		return false, err
	}
	status := s.gateway.RuntimeStatus()
	if status.State != "running" {
		return false, errors.New("agent: agy_gateway_stopped")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	entries, err := s.gateway.AntigravityCLICatalog(ctx)
	if err != nil {
		return false, errors.New("agent: models_unavailable")
	}
	if len(entries) == 0 {
		return false, agentinstall.ErrAGYModels
	}
	key, err := s.agents.Key(ctx, agentendpoint.AntigravityCLI)
	if err != nil {
		return false, err
	}
	defer clear(key)
	if err := agentinstall.LaunchAntigravityCLI(dir, status.Port, key, entries); err != nil {
		return false, err
	}
	return true, nil
}
