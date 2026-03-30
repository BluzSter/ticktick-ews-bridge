package reconcileplannedtask

import (
	"context"
	"time"

	"github.com/bluzter/ticktick-ews-bridge/internal/application/ports/inbound"
	ewsport "github.com/bluzter/ticktick-ews-bridge/internal/application/ports/outbound/ews"
	stateport "github.com/bluzter/ticktick-ews-bridge/internal/application/ports/outbound/state"
	domainsync "github.com/bluzter/ticktick-ews-bridge/internal/domain/sync"
)

type Service struct {
	mappingFinder stateport.FindMappingByTaskID
	mappingSaver  stateport.SaveMapping
	ewsUpserter   ewsport.CalendarEventUpserter
	now           func() time.Time
}

func NewService(
	mappingFinder stateport.FindMappingByTaskID,
	mappingSaver stateport.SaveMapping,
	ewsUpserter ewsport.CalendarEventUpserter,
	now func() time.Time,
) *Service {
	if now == nil {
		now = time.Now
	}

	return &Service{
		mappingFinder: mappingFinder,
		mappingSaver:  mappingSaver,
		ewsUpserter:   ewsUpserter,
		now:           now,
	}
}

func (s *Service) ReconcilePlannedTask(ctx context.Context, task domainsync.PlannedTask) (inbound.SyncOnceResult, error) {
	now := s.now().UTC()
	mapping, found, err := s.mappingFinder.FindByTickTickTaskID(ctx, task.ID)
	if err != nil {
		return inbound.SyncOnceResult{}, err
	}

	checksum := domainsync.PlannedTaskChecksum(task)
	if found && mapping.DeletedAt == nil && mapping.Checksum == checksum {
		mapping.LastSeenAt = now
		if err := s.mappingSaver.SaveMapping(ctx, mapping); err != nil {
			return inbound.SyncOnceResult{}, err
		}

		return inbound.SyncOnceResult{
			Skipped: []domainsync.PlannedTask{task},
		}, nil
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

	if err := s.mappingSaver.SaveMapping(ctx, mapping); err != nil {
		return inbound.SyncOnceResult{}, err
	}

	if found && existing != nil {
		return inbound.SyncOnceResult{
			Updated: []domainsync.Mapping{mapping},
		}, nil
	}

	return inbound.SyncOnceResult{
		Created: []domainsync.Mapping{mapping},
	}, nil
}

var _ inbound.PlannedTaskReconciler = (*Service)(nil)
