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
	mappingFinder   stateport.FindMappingByTaskID
	mappingSaver    stateport.SaveMapping
	candidateFinder ewsport.CalendarEventCandidateFinder
	eventResolver   ewsport.CalendarEventRefResolver
	ewsUpserter     ewsport.CalendarEventUpserter
	now             func() time.Time
}

func NewService(
	mappingFinder stateport.FindMappingByTaskID,
	mappingSaver stateport.SaveMapping,
	candidateFinder ewsport.CalendarEventCandidateFinder,
	eventResolver ewsport.CalendarEventRefResolver,
	ewsUpserter ewsport.CalendarEventUpserter,
	now func() time.Time,
) *Service {
	if now == nil {
		now = time.Now
	}

	return &Service{
		mappingFinder:   mappingFinder,
		mappingSaver:    mappingSaver,
		candidateFinder: candidateFinder,
		eventResolver:   eventResolver,
		ewsUpserter:     ewsUpserter,
		now:             now,
	}
}

func (s *Service) ReconcilePlannedTask(ctx context.Context, task domainsync.PlannedTask) (inbound.SyncOnceResult, error) {
	now := s.now().UTC()
	mapping, found, err := s.mappingFinder.FindByTickTickTaskID(ctx, task.ID)
	if err != nil {
		return inbound.SyncOnceResult{}, err
	}

	checksum := domainsync.PlannedTaskChecksum(task)
	hasActiveMapping := found && mapping.DeletedAt == nil
	missingExistingEvent := false
	if hasActiveMapping && mapping.Checksum == checksum {
		if s.eventResolver != nil {
			resolved, exists, err := s.eventResolver.ResolveCalendarEventRef(ctx, mapping.EWSEventID)
			if err != nil {
				return inbound.SyncOnceResult{}, err
			}

			if !exists {
				missingExistingEvent = true
			} else if resolved.ChangeKey != "" && resolved.ChangeKey != mapping.EWSChangeKey {
				mapping.EWSChangeKey = resolved.ChangeKey
				mapping.UpdatedAt = now
			}
		}

		if !missingExistingEvent {
			mapping.LastSeenAt = now
			if err := s.mappingSaver.SaveMapping(ctx, mapping); err != nil {
				return inbound.SyncOnceResult{}, err
			}

			return inbound.SyncOnceResult{
				Skipped: []domainsync.PlannedTask{task},
			}, nil
		}
	}

	var existing *domainsync.CalendarEventRef
	if hasActiveMapping && !missingExistingEvent {
		existing = &domainsync.CalendarEventRef{
			EventID:   mapping.EWSEventID,
			ChangeKey: mapping.EWSChangeKey,
		}
	} else if s.candidateFinder != nil {
		windowStart, windowEnd := candidateSearchWindow(task)
		candidates, err := s.candidateFinder.FindCalendarEventCandidates(ctx, windowStart, windowEnd)
		if err != nil {
			return inbound.SyncOnceResult{}, err
		}

		matches := strongMatchCandidates(task, candidates)
		if len(matches) > 1 {
			return inbound.SyncOnceResult{
				Ambiguous: []domainsync.PlannedTask{task},
			}, nil
		}

		if len(matches) == 1 {
			existing = &domainsync.CalendarEventRef{
				EventID:   matches[0].EventID,
				ChangeKey: matches[0].ChangeKey,
			}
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

	if existing != nil && (!found || mapping.DeletedAt != nil) {
		return inbound.SyncOnceResult{
			Deduplicated: []domainsync.Mapping{mapping},
		}, nil
	}

	if existing != nil {
		return inbound.SyncOnceResult{
			Updated: []domainsync.Mapping{mapping},
		}, nil
	}

	return inbound.SyncOnceResult{
		Created: []domainsync.Mapping{mapping},
	}, nil
}

var _ inbound.PlannedTaskReconciler = (*Service)(nil)
