package cleanupstalemappings

import (
	"context"
	"time"

	"github.com/bluzter/ticktick-ews-bridge/internal/application/ports/inbound"
	ewsport "github.com/bluzter/ticktick-ews-bridge/internal/application/ports/outbound/ews"
	stateport "github.com/bluzter/ticktick-ews-bridge/internal/application/ports/outbound/state"
	domainsync "github.com/bluzter/ticktick-ews-bridge/internal/domain/sync"
)

type Service struct {
	mappingLister stateport.ListMappings
	mappingSaver  stateport.SaveMapping
	ewsCanceler   ewsport.CalendarEventCanceler
	now           func() time.Time
}

func NewService(
	mappingLister stateport.ListMappings,
	mappingSaver stateport.SaveMapping,
	ewsCanceler ewsport.CalendarEventCanceler,
	now func() time.Time,
) *Service {
	if now == nil {
		now = time.Now
	}

	return &Service{
		mappingLister: mappingLister,
		mappingSaver:  mappingSaver,
		ewsCanceler:   ewsCanceler,
		now:           now,
	}
}

func (s *Service) CleanStaleMappings(ctx context.Context, activeTaskIDs map[string]struct{}) (inbound.SyncOnceResult, error) {
	mappings, err := s.mappingLister.ListMappings(ctx)
	if err != nil {
		return inbound.SyncOnceResult{}, err
	}

	result := inbound.SyncOnceResult{}
	for _, mapping := range mappings {
		if mapping.DeletedAt != nil {
			continue
		}

		if _, found := activeTaskIDs[mapping.TickTickTaskID]; found {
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

		if err := s.mappingSaver.SaveMapping(ctx, mapping); err != nil {
			return inbound.SyncOnceResult{}, err
		}

		result.Deleted = append(result.Deleted, mapping)
	}

	return result, nil
}

var _ inbound.StaleMappingCleaner = (*Service)(nil)
