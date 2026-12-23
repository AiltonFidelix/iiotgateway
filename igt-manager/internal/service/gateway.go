package service

import (
	"context"
	"igt-manager/internal/sysctrl"
)

const IGT_GATEWAY_UNIT = "igt-gateway"

type GatewayService struct {
	systemctl sysctrl.SystemCtl
}

func NewGatewayService() *GatewayService {
	return &GatewayService{}
}

func (s *GatewayService) Start(ctx context.Context) error {
	return s.systemctl.Start(ctx, IGT_GATEWAY_UNIT)
}

func (s *GatewayService) Stop(ctx context.Context) error {
	return s.systemctl.Stop(ctx, IGT_GATEWAY_UNIT)
}

func (s *GatewayService) Restart(ctx context.Context) error {
	return s.systemctl.Restart(ctx, IGT_GATEWAY_UNIT)
}

func (s *GatewayService) IsRunning(ctx context.Context) (bool, error) {
	return s.systemctl.IsRunning(ctx, IGT_GATEWAY_UNIT)
}
