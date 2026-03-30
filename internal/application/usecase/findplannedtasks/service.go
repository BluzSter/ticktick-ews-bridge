package findplannedtasks

import (
	"context"

	"github.com/bluzter/ticktick-ews-bridge/internal/application/ports/inbound"
	ticktickport "github.com/bluzter/ticktick-ews-bridge/internal/application/ports/outbound/ticktick"
	domainsync "github.com/bluzter/ticktick-ews-bridge/internal/domain/sync"
)

type Service struct {
	loader ticktickport.PlannedTaskLoader
}

func NewService(loader ticktickport.PlannedTaskLoader) *Service {
	return &Service{loader: loader}
}

func (s *Service) FindPlannedTasks(ctx context.Context) ([]domainsync.PlannedTask, error) {
	return s.loader.LoadPlannedTasks(ctx)
}

var _ inbound.PlannedTaskFinder = (*Service)(nil)
