package application_test

import (
	"context"
	"testing"
	"time"

	reconcileplannedtask "github.com/bluzter/ticktick-ews-bridge/internal/application/usecase/reconcileplannedtask"
	domainsync "github.com/bluzter/ticktick-ews-bridge/internal/domain/sync"
)

func TestReconcilePlannedTaskSkipsUnchangedActiveMapping(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 4, 1, 10, 0, 0, 0, time.UTC)
	task := domainsync.PlannedTask{
		ID:        "task-1",
		ProjectID: "project-1",
		Title:     "Prepare roadmap",
	}
	existing := domainsync.Mapping{
		TickTickTaskID: task.ID,
		EWSEventID:     "event-1",
		EWSChangeKey:   "ck-1",
		ProjectID:      task.ProjectID,
		Checksum:       domainsync.PlannedTaskChecksum(task),
		CreatedAt:      now.Add(-time.Hour),
		UpdatedAt:      now.Add(-time.Hour),
	}

	finder := &mappingByTaskIDStub{mapping: existing, found: true}
	saver := &saveMappingStub{}
	upserter := &calendarEventUpserterStub{}

	service := reconcileplannedtask.NewService(finder, saver, upserter, func() time.Time { return now })
	result, err := service.ReconcilePlannedTask(context.Background(), task)
	if err != nil {
		t.Fatalf("expected reconcile to succeed, got %v", err)
	}

	if len(result.Skipped) != 1 || result.Skipped[0].ID != task.ID {
		t.Fatalf("expected skipped task in result, got %+v", result)
	}

	if upserter.calls != 0 {
		t.Fatalf("expected no EWS upsert for unchanged mapping, got %d", upserter.calls)
	}

	if saver.saved.TickTickTaskID != task.ID || saver.saved.LastSeenAt != now {
		t.Fatalf("expected saved mapping with refreshed last seen at, got %+v", saver.saved)
	}
}

func TestReconcilePlannedTaskCreatesMissingMapping(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 4, 1, 10, 0, 0, 0, time.UTC)
	task := domainsync.PlannedTask{
		ID:        "task-1",
		ProjectID: "project-1",
		Title:     "Prepare roadmap",
	}

	finder := &mappingByTaskIDStub{}
	saver := &saveMappingStub{}
	upserter := &calendarEventUpserterStub{
		ref: domainsync.CalendarEventRef{EventID: "event-1", ChangeKey: "ck-1"},
	}

	service := reconcileplannedtask.NewService(finder, saver, upserter, func() time.Time { return now })
	result, err := service.ReconcilePlannedTask(context.Background(), task)
	if err != nil {
		t.Fatalf("expected reconcile to succeed, got %v", err)
	}

	if len(result.Created) != 1 || result.Created[0].TickTickTaskID != task.ID {
		t.Fatalf("expected created mapping in result, got %+v", result)
	}

	if saver.saved.EWSEventID != "event-1" || saver.saved.CreatedAt != now || saver.saved.UpdatedAt != now {
		t.Fatalf("unexpected saved mapping: %+v", saver.saved)
	}
}

type mappingByTaskIDStub struct {
	mapping domainsync.Mapping
	found   bool
}

func (s *mappingByTaskIDStub) FindByTickTickTaskID(context.Context, string) (domainsync.Mapping, bool, error) {
	return s.mapping, s.found, nil
}

type saveMappingStub struct {
	saved domainsync.Mapping
}

func (s *saveMappingStub) SaveMapping(_ context.Context, mapping domainsync.Mapping) error {
	s.saved = mapping
	return nil
}

type calendarEventUpserterStub struct {
	calls int
	ref   domainsync.CalendarEventRef
}

func (s *calendarEventUpserterStub) UpsertCalendarEvent(context.Context, domainsync.PlannedTask, *domainsync.CalendarEventRef) (domainsync.CalendarEventRef, error) {
	s.calls++
	return s.ref, nil
}
