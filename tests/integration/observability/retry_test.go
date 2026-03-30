package observability_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"

	"github.com/lmboltenkov/ticktick-ews-bridge/internal/adapters/observability"
	ewsport "github.com/lmboltenkov/ticktick-ews-bridge/internal/application/ports/outbound/ews"
	ticktickport "github.com/lmboltenkov/ticktick-ews-bridge/internal/application/ports/outbound/ticktick"
	domainsync "github.com/lmboltenkov/ticktick-ews-bridge/internal/domain/sync"
)

func TestRetryingPlannedTaskLoaderRetriesTransientFailure(t *testing.T) {
	t.Parallel()

	loader := &retryLoaderStub{
		results: []retryLoaderResult{
			{err: errors.New("temporary ticktick failure")},
			{tasks: []domainsync.PlannedTask{{ID: "task-1", Title: "Prepare roadmap"}}},
		},
	}

	retrying := observability.NewRetryingPlannedTaskLoader(loader, observability.RetryConfig{
		Attempts: 3,
		Logger:   slog.New(slog.NewJSONHandler(io.Discard, nil)),
		Sleep:    func(context.Context, int) error { return nil },
	})

	tasks, err := retrying.LoadPlannedTasks(context.Background())
	if err != nil {
		t.Fatalf("expected retrying loader to succeed, got %v", err)
	}

	if len(tasks) != 1 {
		t.Fatalf("expected one task after retry, got %d", len(tasks))
	}

	if loader.calls != 2 {
		t.Fatalf("expected loader to be called twice, got %d", loader.calls)
	}
}

func TestRetryingCalendarEventUpserterRetriesTransientFailure(t *testing.T) {
	t.Parallel()

	upserter := &retryUpserterStub{
		results: []retryUpserterResult{
			{err: errors.New("temporary ews failure")},
			{ref: domainsync.CalendarEventRef{EventID: "event-1", ChangeKey: "ck-1"}},
		},
	}

	retrying := observability.NewRetryingCalendarEventUpserter(upserter, observability.RetryConfig{
		Attempts: 3,
		Logger:   slog.New(slog.NewJSONHandler(io.Discard, nil)),
		Sleep:    func(context.Context, int) error { return nil },
	})

	ref, err := retrying.UpsertCalendarEvent(context.Background(), domainsync.PlannedTask{ID: "task-1"}, nil)
	if err != nil {
		t.Fatalf("expected retrying upserter to succeed, got %v", err)
	}

	if ref.EventID != "event-1" {
		t.Fatalf("expected event id event-1, got %q", ref.EventID)
	}

	if upserter.calls != 2 {
		t.Fatalf("expected upserter to be called twice, got %d", upserter.calls)
	}
}

type retryLoaderStub struct {
	results []retryLoaderResult
	calls   int
}

type retryLoaderResult struct {
	tasks []domainsync.PlannedTask
	err   error
}

func (s *retryLoaderStub) LoadPlannedTasks(context.Context) ([]domainsync.PlannedTask, error) {
	current := s.results[s.calls]
	s.calls++
	return current.tasks, current.err
}

var _ ticktickport.PlannedTaskLoader = (*retryLoaderStub)(nil)

type retryUpserterStub struct {
	results []retryUpserterResult
	calls   int
}

type retryUpserterResult struct {
	ref domainsync.CalendarEventRef
	err error
}

func (s *retryUpserterStub) UpsertCalendarEvent(context.Context, domainsync.PlannedTask, *domainsync.CalendarEventRef) (domainsync.CalendarEventRef, error) {
	current := s.results[s.calls]
	s.calls++
	return current.ref, current.err
}

var _ ewsport.CalendarEventUpserter = (*retryUpserterStub)(nil)
