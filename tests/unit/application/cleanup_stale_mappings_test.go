package application_test

import (
	"context"
	"testing"
	"time"

	cleanupstalemappings "github.com/bluzter/ticktick-ews-bridge/internal/application/usecase/cleanupstalemappings"
	domainsync "github.com/bluzter/ticktick-ews-bridge/internal/domain/sync"
)

func TestCleanupStaleMappingsCancelsMissingTasksAndMarksMappingsDeleted(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 4, 1, 11, 0, 0, 0, time.UTC)
	stale := domainsync.Mapping{
		TickTickTaskID: "task-2",
		EWSEventID:     "event-2",
		EWSChangeKey:   "ck-2",
		UpdatedAt:      now.Add(-time.Hour),
	}
	active := domainsync.Mapping{
		TickTickTaskID: "task-1",
		EWSEventID:     "event-1",
		EWSChangeKey:   "ck-1",
	}

	lister := &listMappingsStub{mappings: []domainsync.Mapping{active, stale}}
	saver := &saveMappingStub{}
	canceler := &calendarEventCancelerStub{}

	service := cleanupstalemappings.NewService(lister, saver, canceler, func() time.Time { return now })
	result, err := service.CleanStaleMappings(context.Background(), map[string]struct{}{"task-1": {}})
	if err != nil {
		t.Fatalf("expected cleanup to succeed, got %v", err)
	}

	if len(result.Deleted) != 1 || result.Deleted[0].TickTickTaskID != "task-2" {
		t.Fatalf("expected stale mapping to be deleted, got %+v", result)
	}

	if canceler.event.EventID != "event-2" {
		t.Fatalf("expected stale event to be canceled, got %+v", canceler.event)
	}

	if saver.saved.DeletedAt == nil || *saver.saved.DeletedAt != now {
		t.Fatalf("expected saved mapping to be marked deleted at %v, got %+v", now, saver.saved)
	}
}

type listMappingsStub struct {
	mappings []domainsync.Mapping
}

func (s *listMappingsStub) ListMappings(context.Context) ([]domainsync.Mapping, error) {
	return s.mappings, nil
}

type calendarEventCancelerStub struct {
	event domainsync.CalendarEventRef
}

func (s *calendarEventCancelerStub) CancelCalendarEvent(_ context.Context, event domainsync.CalendarEventRef) error {
	s.event = event
	return nil
}
