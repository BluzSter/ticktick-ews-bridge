package healthcheck

import (
	"context"
	"fmt"

	"github.com/bluzter/ticktick-ews-bridge/internal/application/ports/inbound"
	ewsport "github.com/bluzter/ticktick-ews-bridge/internal/application/ports/outbound/ews"
	ticktickport "github.com/bluzter/ticktick-ews-bridge/internal/application/ports/outbound/ticktick"
)

type Service struct {
	ticktick ticktickport.ConnectivityChecker
	ews      ewsport.ConnectivityChecker
}

func NewService(ticktick ticktickport.ConnectivityChecker, ews ewsport.ConnectivityChecker) *Service {
	return &Service{
		ticktick: ticktick,
		ews:      ews,
	}
}

func (s *Service) RunHealthcheck(ctx context.Context) error {
	if s.ticktick == nil {
		return fmt.Errorf("ticktick healthcheck dependency is required")
	}

	if s.ews == nil {
		return fmt.Errorf("ews healthcheck dependency is required")
	}

	if err := s.ticktick.CheckConnection(ctx); err != nil {
		return fmt.Errorf("ticktick healthcheck failed: %w", err)
	}

	if err := s.ews.CheckConnection(ctx); err != nil {
		return fmt.Errorf("ews healthcheck failed: %w", err)
	}

	return nil
}

var _ inbound.HealthcheckRunner = (*Service)(nil)
