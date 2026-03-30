package syncplannedtasks

import (
	"context"
	"time"

	"github.com/lmboltenkov/ticktick-ews-bridge/internal/application/ports/inbound"
	ewsport "github.com/lmboltenkov/ticktick-ews-bridge/internal/application/ports/outbound/ews"
	stateport "github.com/lmboltenkov/ticktick-ews-bridge/internal/application/ports/outbound/state"
	ticktickport "github.com/lmboltenkov/ticktick-ews-bridge/internal/application/ports/outbound/ticktick"
	domainsync "github.com/lmboltenkov/ticktick-ews-bridge/internal/domain/sync"
)

type Service struct {
	loader       ticktickport.PlannedTaskLoader
	ewsUpserter  ewsport.CalendarEventUpserter
	ewsCanceler  ewsport.CalendarEventCanceler
	mappingStore stateport.MappingStore
	syncLock     stateport.SyncLock
	now          func() time.Time
}

func NewService(
	loader ticktickport.PlannedTaskLoader,
	ewsUpserter ewsport.CalendarEventUpserter,
	ewsCanceler ewsport.CalendarEventCanceler,
	mappingStore stateport.MappingStore,
	syncLock stateport.SyncLock,
) *Service {
	return &Service{
		loader:       loader,
		ewsUpserter:  ewsUpserter,
		ewsCanceler:  ewsCanceler,
		mappingStore: mappingStore,
		syncLock:     syncLock,
		now:          time.Now,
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

	tasks, err := s.loader.LoadPlannedTasks(ctx)
	if err != nil {
		return inbound.SyncOnceResult{}, err
	}

	result := inbound.SyncOnceResult{
		PlannedTasks: tasks,
	}

	if s.ewsUpserter == nil || s.mappingStore == nil {
		return result, nil
	}

	for _, task := range tasks {
		now := s.now().UTC()
		mapping, found, err := s.mappingStore.FindByTickTickTaskID(ctx, task.ID)
		if err != nil {
			return inbound.SyncOnceResult{}, err
		}

		checksum := domainsync.PlannedTaskChecksum(task)

		if found && mapping.DeletedAt == nil && mapping.Checksum == checksum {
			mapping.LastSeenAt = now
			if err := s.mappingStore.SaveMapping(ctx, mapping); err != nil {
				return inbound.SyncOnceResult{}, err
			}
			result.Skipped = append(result.Skipped, task)
			continue
		}

		var existing *domainsync.CalendarEventRef
		if found && mapping.DeletedAt == nil {
			existing = &domainsync.CalendarEventRef{
				EventID:   mapping.EWSEventID,
				ChangeKey: mapping.EWSChangeKey,
			}
		}

		eventRef, err := s.ewsUpserter.UpsertCalendarEvent(ctx, task, existing)
		if err != nil {
			return inbound.SyncOnceResult{}, err
		}

		createdAt := now
		if found && !mapping.CreatedAt.IsZero() {
			createdAt = mapping.CreatedAt
		}

		mapping = domainsync.Mapping{
			TickTickTaskID: task.ID,
			EWSEventID:     eventRef.EventID,
			EWSChangeKey:   eventRef.ChangeKey,
			ProjectID:      task.ProjectID,
			Checksum:       checksum,
			LastSeenAt:     now,
			CreatedAt:      createdAt,
			UpdatedAt:      now,
		}

		if err := s.mappingStore.SaveMapping(ctx, mapping); err != nil {
			return inbound.SyncOnceResult{}, err
		}

		if found && existing != nil {
			result.Updated = append(result.Updated, mapping)
			continue
		}

		result.Created = append(result.Created, mapping)
	}

	if s.ewsCanceler == nil {
		return result, nil
	}

	mappings, err := s.mappingStore.ListMappings(ctx)
	if err != nil {
		return inbound.SyncOnceResult{}, err
	}

	scheduledTaskIDs := make(map[string]struct{}, len(tasks))
	for _, task := range tasks {
		scheduledTaskIDs[task.ID] = struct{}{}
	}

	for _, mapping := range mappings {
		if mapping.DeletedAt != nil {
			continue
		}

		if _, found := scheduledTaskIDs[mapping.TickTickTaskID]; found {
			continue
		}

		if err := s.ewsCanceler.CancelCalendarEvent(ctx, domainsync.CalendarEventRef{
			EventID:   mapping.EWSEventID,
			ChangeKey: mapping.EWSChangeKey,
		}); err != nil {
			return inbound.SyncOnceResult{}, err
		}

		deletedAt := s.now().UTC()
		mapping.DeletedAt = &deletedAt
		mapping.UpdatedAt = deletedAt

		if err := s.mappingStore.SaveMapping(ctx, mapping); err != nil {
			return inbound.SyncOnceResult{}, err
		}

		result.Deleted = append(result.Deleted, mapping)
	}

	return result, nil
}

func (s *Service) RunWorker(context.Context) error {
	return nil
}
