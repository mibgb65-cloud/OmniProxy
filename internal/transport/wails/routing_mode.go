package wails

import "context"

// RoutingMode 返回全局路由模式：aggregate 聚合同名模型，independent 按服务商拆开。
func (s *AppService) RoutingMode() (string, error) {
	service, err := s.routingService()
	if err != nil {
		return "", err
	}
	mode, err := service.GetMode(context.Background())
	if err != nil {
		return "", err
	}
	return string(mode), nil
}

// SetRoutingMode 保存全局路由模式；切换后立即刷新受管客户端目录。
func (s *AppService) SetRoutingMode(mode string) (string, error) {
	service, err := s.routingService()
	if err != nil {
		return "", err
	}
	saved, err := service.SetMode(context.Background(), mode)
	if err != nil {
		return "", err
	}
	s.refreshAgentCatalog()
	return string(saved), nil
}

// SetModelEnabled 关闭或重新开启一个客户端可见模型，并刷新受管客户端目录。
func (s *AppService) SetModelEnabled(model string, enabled bool) error {
	service, err := s.routingService()
	if err != nil {
		return err
	}
	if err := service.SetModelEnabled(context.Background(), model, enabled); err != nil {
		return err
	}
	s.refreshAgentCatalog()
	return nil
}
