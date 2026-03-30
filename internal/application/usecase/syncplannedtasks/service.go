package syncplannedtasks

import (
	"context"

	"github.com/lmboltenkov/ticktick-ews-bridge/internal/application/ports/inbound"
	ticktickport "github.com/lmboltenkov/ticktick-ews-bridge/internal/application/ports/outbound/ticktick"
)

type Service struct {
	loader ticktickport.PlannedTaskLoader
}

func NewService(loader ticktickport.PlannedTaskLoader) *Service {
	return &Service{loader: loader}
}

func (s *Service) SyncOnce(ctx context.Context) (inbound.SyncOnceResult, error) {
	tasks, err := s.loader.LoadPlannedTasks(ctx)
	if err != nil {
		return inbound.SyncOnceResult{}, err
	}

	return inbound.SyncOnceResult{
		PlannedTasks: tasks,
	}, nil
}

func (s *Service) RunWorker(context.Context) error {
	return nil
}
