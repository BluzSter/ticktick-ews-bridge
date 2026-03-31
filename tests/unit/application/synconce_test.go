package application_test

import (
	"context"
	"testing"

	"github.com/bluzter/ticktick-ews-bridge/internal/application/ports/inbound"
	synconce "github.com/bluzter/ticktick-ews-bridge/internal/application/usecase/synconce"
	domainsync "github.com/bluzter/ticktick-ews-bridge/internal/domain/sync"
)

func TestSyncOnceOrchestratesFindReconcileAndCleanup(t *testing.T) {
	t.Parallel()

	tasks := []domainsync.PlannedTask{
		{ID: "task-1", Title: "One"},
		{ID: "task-2", Title: "Two"},
	}

	lock := &syncLockStub{}
	finder := &plannedTaskFinderStub{tasks: tasks}
	reconciler := &plannedTaskReconcilerStub{
		results: []inbound.SyncOnceResult{
			{Created: []domainsync.Mapping{{TickTickTaskID: "task-1", EWSEventID: "event-1"}}},
			{Skipped: []domainsync.PlannedTask{{ID: "task-2", Title: "Two"}}},
		},
	}
	cleaner := &staleMappingCleanerStub{
		result: inbound.SyncOnceResult{
			Deleted: []domainsync.Mapping{{TickTickTaskID: "task-3", EWSEventID: "event-3"}},
		},
	}

	service := synconce.NewService(lock, finder, reconciler, cleaner)
	result, err := service.SyncOnce(context.Background())
	if err != nil {
		t.Fatalf("expected sync once to succeed, got %v", err)
	}

	if !lock.acquired || !lock.released {
		t.Fatalf("expected lock to be acquired and released, got acquired=%v released=%v", lock.acquired, lock.released)
	}

	if len(reconciler.tasks) != 2 {
		t.Fatalf("expected reconciler to be called for each task, got %d", len(reconciler.tasks))
	}

	if len(cleaner.activeTaskIDs) != 2 {
		t.Fatalf("expected cleaner to receive two active task ids, got %d", len(cleaner.activeTaskIDs))
	}

	if len(result.PlannedTasks) != 2 || len(result.Created) != 1 || len(result.Skipped) != 1 || len(result.Deleted) != 1 {
		t.Fatalf("unexpected aggregated result: %+v", result)
	}
}

func TestSyncOnceAggregatesDeduplicatedAndAmbiguousResults(t *testing.T) {
	t.Parallel()

	tasks := []domainsync.PlannedTask{
		{ID: "task-1", Title: "One"},
		{ID: "task-2", Title: "Two"},
	}

	lock := &syncLockStub{}
	finder := &plannedTaskFinderStub{tasks: tasks}
	reconciler := &plannedTaskReconcilerStub{
		results: []inbound.SyncOnceResult{
			{Deduplicated: []domainsync.Mapping{{TickTickTaskID: "task-1", EWSEventID: "event-1"}}},
			{Ambiguous: []domainsync.PlannedTask{{ID: "task-2", Title: "Two"}}},
		},
	}

	service := synconce.NewService(lock, finder, reconciler, nil)
	result, err := service.SyncOnce(context.Background())
	if err != nil {
		t.Fatalf("expected sync once to succeed, got %v", err)
	}

	if len(result.Deduplicated) != 1 || result.Deduplicated[0].EWSEventID != "event-1" {
		t.Fatalf("expected deduplicated results to be aggregated, got %+v", result)
	}

	if len(result.Ambiguous) != 1 || result.Ambiguous[0].ID != "task-2" {
		t.Fatalf("expected ambiguous results to be aggregated, got %+v", result)
	}
}

type syncLockStub struct {
	acquired bool
	released bool
}

func (s *syncLockStub) Acquire(context.Context) (func() error, error) {
	s.acquired = true
	return func() error {
		s.released = true
		return nil
	}, nil
}

type plannedTaskFinderStub struct {
	tasks []domainsync.PlannedTask
}

func (s *plannedTaskFinderStub) FindPlannedTasks(context.Context) ([]domainsync.PlannedTask, error) {
	return s.tasks, nil
}

type plannedTaskReconcilerStub struct {
	tasks   []domainsync.PlannedTask
	results []inbound.SyncOnceResult
}

func (s *plannedTaskReconcilerStub) ReconcilePlannedTask(_ context.Context, task domainsync.PlannedTask) (inbound.SyncOnceResult, error) {
	s.tasks = append(s.tasks, task)
	return s.results[len(s.tasks)-1], nil
}

type staleMappingCleanerStub struct {
	activeTaskIDs map[string]struct{}
	result        inbound.SyncOnceResult
}

func (s *staleMappingCleanerStub) CleanStaleMappings(_ context.Context, activeTaskIDs map[string]struct{}) (inbound.SyncOnceResult, error) {
	s.activeTaskIDs = activeTaskIDs
	return s.result, nil
}
