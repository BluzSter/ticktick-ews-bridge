package application_test

import (
	"context"
	"testing"
	"time"

	reconcileplannedtask "github.com/bluzter/ticktick-ews-bridge/internal/application/usecase/reconcileplannedtask"
	domainsync "github.com/bluzter/ticktick-ews-bridge/internal/domain/sync"
)

func TestReconcilePlannedTaskSkipsUnchangedActiveMappingWhenEWSRefExists(t *testing.T) {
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
	resolver := &calendarEventRefResolverStub{
		ref:   domainsync.CalendarEventRef{EventID: "event-1", ChangeKey: "ck-2"},
		found: true,
	}
	upserter := &calendarEventUpserterStub{}

	service := reconcileplannedtask.NewService(finder, saver, nil, resolver, upserter, func() time.Time { return now })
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

	if resolver.calls != 1 {
		t.Fatalf("expected EWS ref resolver to be called once, got %d", resolver.calls)
	}

	if saver.saved.TickTickTaskID != task.ID || saver.saved.LastSeenAt != now {
		t.Fatalf("expected saved mapping with refreshed last seen at, got %+v", saver.saved)
	}

	if saver.saved.EWSChangeKey != "ck-2" {
		t.Fatalf("expected refreshed change key to be stored, got %+v", saver.saved)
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

	service := reconcileplannedtask.NewService(finder, saver, nil, nil, upserter, func() time.Time { return now })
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

func TestReconcilePlannedTaskRelinksTier1Candidate(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 4, 1, 10, 0, 0, 0, time.UTC)
	task := domainsync.PlannedTask{
		ID:          "task-1",
		ProjectID:   "project-1",
		Title:       "Prepare roadmap",
		Description: "Draft Q2 milestones",
		StartAt:     time.Date(2026, 3, 31, 9, 0, 0, 0, time.FixedZone("MSK", 3*60*60)),
		DueAt:       time.Date(2026, 3, 31, 10, 0, 0, 0, time.FixedZone("MSK", 3*60*60)),
	}

	finder := &mappingByTaskIDStub{}
	saver := &saveMappingStub{}
	candidateFinder := &calendarEventCandidateFinderStub{
		candidates: []domainsync.CalendarEventCandidate{
			{
				EventID:     "ews-event-1",
				ChangeKey:   "change-key-1",
				Title:       "Prepare roadmap",
				Description: "Draft Q2 milestones",
				StartAt:     task.StartAt,
				DueAt:       task.DueAt,
			},
		},
	}
	upserter := &calendarEventUpserterStub{
		ref: domainsync.CalendarEventRef{EventID: "ews-event-1", ChangeKey: "change-key-2"},
	}

	service := reconcileplannedtask.NewService(finder, saver, candidateFinder, nil, upserter, func() time.Time { return now })
	result, err := service.ReconcilePlannedTask(context.Background(), task)
	if err != nil {
		t.Fatalf("expected reconcile to succeed, got %v", err)
	}

	if len(result.Deduplicated) != 1 || result.Deduplicated[0].EWSEventID != "ews-event-1" {
		t.Fatalf("expected relink to surface as deduplicated mapping, got %+v", result)
	}

	if candidateFinder.calls != 1 {
		t.Fatalf("expected candidate lookup to run once, got %d", candidateFinder.calls)
	}

	if upserter.calls != 1 || upserter.existing == nil || upserter.existing.EventID != "ews-event-1" {
		t.Fatalf("expected update path to reuse candidate event, got calls=%d existing=%+v", upserter.calls, upserter.existing)
	}
}

func TestReconcilePlannedTaskRelinksTier2Candidate(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 4, 1, 10, 0, 0, 0, time.UTC)
	task := domainsync.PlannedTask{
		ID:          "task-1",
		ProjectID:   "project-1",
		Title:       "Prepare roadmap",
		Description: "Draft Q2 milestones",
		StartAt:     time.Date(2026, 3, 31, 9, 0, 0, 0, time.FixedZone("MSK", 3*60*60)),
	}

	finder := &mappingByTaskIDStub{}
	saver := &saveMappingStub{}
	candidateFinder := &calendarEventCandidateFinderStub{
		candidates: []domainsync.CalendarEventCandidate{
			{
				EventID:     "ews-event-1",
				ChangeKey:   "change-key-1",
				Title:       " Prepare   roadmap ",
				Description: "Draft Q2 milestones",
				StartAt:     task.StartAt,
			},
		},
	}
	upserter := &calendarEventUpserterStub{
		ref: domainsync.CalendarEventRef{EventID: "ews-event-1", ChangeKey: "change-key-2"},
	}

	service := reconcileplannedtask.NewService(finder, saver, candidateFinder, nil, upserter, func() time.Time { return now })
	result, err := service.ReconcilePlannedTask(context.Background(), task)
	if err != nil {
		t.Fatalf("expected reconcile to succeed, got %v", err)
	}

	if len(result.Deduplicated) != 1 || result.Deduplicated[0].EWSEventID != "ews-event-1" {
		t.Fatalf("expected tier 2 relink to surface as deduplicated mapping, got %+v", result)
	}
}

func TestReconcilePlannedTaskSkipsLookupWhenActiveMappingExists(t *testing.T) {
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
	resolver := &calendarEventRefResolverStub{
		ref:   domainsync.CalendarEventRef{EventID: "event-1", ChangeKey: "ck-1"},
		found: true,
	}
	candidateFinder := &calendarEventCandidateFinderStub{
		candidates: []domainsync.CalendarEventCandidate{
			{
				EventID:   "ews-event-2",
				ChangeKey: "ck-2",
				Title:     "Prepare roadmap",
			},
		},
	}
	upserter := &calendarEventUpserterStub{}

	service := reconcileplannedtask.NewService(finder, saver, candidateFinder, resolver, upserter, func() time.Time { return now })
	result, err := service.ReconcilePlannedTask(context.Background(), task)
	if err != nil {
		t.Fatalf("expected reconcile to succeed, got %v", err)
	}

	if len(result.Skipped) != 1 {
		t.Fatalf("expected unchanged active mapping to stay skipped, got %+v", result)
	}

	if candidateFinder.calls != 0 {
		t.Fatalf("expected active mapping to bypass candidate lookup, got %d calls", candidateFinder.calls)
	}
}

func TestReconcilePlannedTaskRepairsUnchangedActiveMappingWhenEWSRefMissing(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 4, 1, 10, 0, 0, 0, time.UTC)
	task := domainsync.PlannedTask{
		ID:          "task-1",
		ProjectID:   "project-1",
		Title:       "Prepare roadmap",
		Description: "Draft Q2 milestones",
		StartAt:     time.Date(2026, 3, 31, 9, 0, 0, 0, time.FixedZone("MSK", 3*60*60)),
		DueAt:       time.Date(2026, 3, 31, 10, 0, 0, 0, time.FixedZone("MSK", 3*60*60)),
	}
	existing := domainsync.Mapping{
		TickTickTaskID: task.ID,
		EWSEventID:     "missing-event",
		EWSChangeKey:   "stale-key",
		ProjectID:      task.ProjectID,
		Checksum:       domainsync.PlannedTaskChecksum(task),
		CreatedAt:      now.Add(-time.Hour),
		UpdatedAt:      now.Add(-time.Hour),
	}

	finder := &mappingByTaskIDStub{mapping: existing, found: true}
	saver := &saveMappingStub{}
	resolver := &calendarEventRefResolverStub{}
	candidateFinder := &calendarEventCandidateFinderStub{}
	upserter := &calendarEventUpserterStub{
		ref: domainsync.CalendarEventRef{EventID: "ews-created", ChangeKey: "change-key-created"},
	}

	service := reconcileplannedtask.NewService(finder, saver, candidateFinder, resolver, upserter, func() time.Time { return now })
	result, err := service.ReconcilePlannedTask(context.Background(), task)
	if err != nil {
		t.Fatalf("expected reconcile to succeed, got %v", err)
	}

	if len(result.Created) != 1 || result.Created[0].EWSEventID != "ews-created" {
		t.Fatalf("expected missing EWS ref to fall back to create, got %+v", result)
	}

	if resolver.calls != 1 {
		t.Fatalf("expected resolver to verify existing EWS ref once, got %d", resolver.calls)
	}

	if candidateFinder.calls != 1 {
		t.Fatalf("expected missing EWS ref to trigger candidate lookup, got %d", candidateFinder.calls)
	}

	if upserter.existing != nil {
		t.Fatalf("expected missing EWS ref to avoid stale update path, got %+v", upserter.existing)
	}
}

func TestReconcilePlannedTaskCreatesWhenNoStrongCandidateExists(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 4, 1, 10, 0, 0, 0, time.UTC)
	task := domainsync.PlannedTask{
		ID:          "task-1",
		ProjectID:   "project-1",
		Title:       "Prepare roadmap",
		Description: "Draft Q2 milestones",
		StartAt:     time.Date(2026, 3, 31, 9, 0, 0, 0, time.FixedZone("MSK", 3*60*60)),
		DueAt:       time.Date(2026, 3, 31, 10, 0, 0, 0, time.FixedZone("MSK", 3*60*60)),
	}

	finder := &mappingByTaskIDStub{}
	saver := &saveMappingStub{}
	candidateFinder := &calendarEventCandidateFinderStub{
		candidates: []domainsync.CalendarEventCandidate{
			{
				EventID:     "ews-event-1",
				ChangeKey:   "change-key-1",
				Title:       "Prepare roadmap",
				Description: "Different body",
				StartAt:     task.StartAt.Add(30 * time.Minute),
				DueAt:       task.DueAt.Add(30 * time.Minute),
			},
		},
	}
	upserter := &calendarEventUpserterStub{
		ref: domainsync.CalendarEventRef{EventID: "ews-created", ChangeKey: "change-key-created"},
	}

	service := reconcileplannedtask.NewService(finder, saver, candidateFinder, nil, upserter, func() time.Time { return now })
	result, err := service.ReconcilePlannedTask(context.Background(), task)
	if err != nil {
		t.Fatalf("expected reconcile to succeed, got %v", err)
	}

	if len(result.Created) != 1 || result.Created[0].EWSEventID != "ews-created" {
		t.Fatalf("expected create fallback when no strong candidate exists, got %+v", result)
	}

	if upserter.existing != nil {
		t.Fatalf("expected create fallback to call Upsert without existing event, got %+v", upserter.existing)
	}
}

func TestReconcilePlannedTaskMarksTaskAmbiguousWhenMultipleStrongCandidatesExist(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 4, 1, 10, 0, 0, 0, time.UTC)
	task := domainsync.PlannedTask{
		ID:          "task-1",
		ProjectID:   "project-1",
		Title:       "Prepare roadmap",
		Description: "Draft Q2 milestones",
		StartAt:     time.Date(2026, 3, 31, 9, 0, 0, 0, time.FixedZone("MSK", 3*60*60)),
		DueAt:       time.Date(2026, 3, 31, 10, 0, 0, 0, time.FixedZone("MSK", 3*60*60)),
	}

	finder := &mappingByTaskIDStub{}
	saver := &saveMappingStub{}
	candidateFinder := &calendarEventCandidateFinderStub{
		candidates: []domainsync.CalendarEventCandidate{
			{
				EventID:     "ews-event-1",
				ChangeKey:   "change-key-1",
				Title:       "Prepare roadmap",
				Description: "Draft Q2 milestones",
				StartAt:     task.StartAt,
				DueAt:       task.DueAt,
			},
			{
				EventID:     "ews-event-2",
				ChangeKey:   "change-key-2",
				Title:       "Prepare roadmap",
				Description: "Draft Q2 milestones",
				StartAt:     task.StartAt,
				DueAt:       task.DueAt,
			},
		},
	}
	upserter := &calendarEventUpserterStub{}

	service := reconcileplannedtask.NewService(finder, saver, candidateFinder, nil, upserter, func() time.Time { return now })
	result, err := service.ReconcilePlannedTask(context.Background(), task)
	if err != nil {
		t.Fatalf("expected reconcile to succeed, got %v", err)
	}

	if len(result.Ambiguous) != 1 || result.Ambiguous[0].ID != task.ID {
		t.Fatalf("expected ambiguous task result, got %+v", result)
	}

	if upserter.calls != 0 {
		t.Fatalf("expected ambiguous match set to skip EWS mutation, got %d upsert calls", upserter.calls)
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
	calls    int
	ref      domainsync.CalendarEventRef
	existing *domainsync.CalendarEventRef
}

func (s *calendarEventUpserterStub) UpsertCalendarEvent(_ context.Context, _ domainsync.PlannedTask, existing *domainsync.CalendarEventRef) (domainsync.CalendarEventRef, error) {
	s.calls++
	s.existing = existing
	return s.ref, nil
}

type calendarEventCandidateFinderStub struct {
	candidates []domainsync.CalendarEventCandidate
	calls      int
}

func (s *calendarEventCandidateFinderStub) FindCalendarEventCandidates(context.Context, time.Time, time.Time) ([]domainsync.CalendarEventCandidate, error) {
	s.calls++
	return s.candidates, nil
}

type calendarEventRefResolverStub struct {
	ref   domainsync.CalendarEventRef
	found bool
	calls int
}

func (s *calendarEventRefResolverStub) ResolveCalendarEventRef(context.Context, string) (domainsync.CalendarEventRef, bool, error) {
	s.calls++
	return s.ref, s.found, nil
}
