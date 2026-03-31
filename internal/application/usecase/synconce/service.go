package synconce

import (
	"context"

	"github.com/bluzter/ticktick-ews-bridge/internal/application/ports/inbound"
	stateport "github.com/bluzter/ticktick-ews-bridge/internal/application/ports/outbound/state"
)

type Service struct {
	syncLock   stateport.SyncLock
	finder     inbound.PlannedTaskFinder
	reconciler inbound.PlannedTaskReconciler
	cleaner    inbound.StaleMappingCleaner
}

func NewService(
	syncLock stateport.SyncLock,
	finder inbound.PlannedTaskFinder,
	reconciler inbound.PlannedTaskReconciler,
	cleaner inbound.StaleMappingCleaner,
) *Service {
	return &Service{
		syncLock:   syncLock,
		finder:     finder,
		reconciler: reconciler,
		cleaner:    cleaner,
	}
}

func (s *Service) SyncOnce(ctx context.Context) (inbound.SyncOnceResult, error) {
	if s.syncLock != nil {
		release, err := s.syncLock.Acquire(ctx)
		if err != nil {
			return inbound.SyncOnceResult{}, err
		}

		defer func() {
			_ = release()
		}()
	}

	tasks, err := s.finder.FindPlannedTasks(ctx)
	if err != nil {
		return inbound.SyncOnceResult{}, err
	}

	result := inbound.SyncOnceResult{
		PlannedTasks: tasks,
	}
	activeTaskIDs := make(map[string]struct{}, len(tasks))
	for _, task := range tasks {
		activeTaskIDs[task.ID] = struct{}{}

		if s.reconciler == nil {
			continue
		}

		reconcileResult, err := s.reconciler.ReconcilePlannedTask(ctx, task)
		if err != nil {
			return inbound.SyncOnceResult{}, err
		}

		result.Created = append(result.Created, reconcileResult.Created...)
		result.Updated = append(result.Updated, reconcileResult.Updated...)
		result.Deduplicated = append(result.Deduplicated, reconcileResult.Deduplicated...)
		result.Skipped = append(result.Skipped, reconcileResult.Skipped...)
		result.Ambiguous = append(result.Ambiguous, reconcileResult.Ambiguous...)
	}

	if s.cleaner == nil {
		return result, nil
	}

	cleanupResult, err := s.cleaner.CleanStaleMappings(ctx, activeTaskIDs)
	if err != nil {
		return inbound.SyncOnceResult{}, err
	}

	result.Deleted = append(result.Deleted, cleanupResult.Deleted...)
	return result, nil
}

func (s *Service) RunWorker(context.Context) error {
	return nil
}

var _ inbound.SyncRunner = (*Service)(nil)
