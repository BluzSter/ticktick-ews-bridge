package observability_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/bluzter/ticktick-ews-bridge/internal/adapters/observability"
	ewsport "github.com/bluzter/ticktick-ews-bridge/internal/application/ports/outbound/ews"
	ticktickport "github.com/bluzter/ticktick-ews-bridge/internal/application/ports/outbound/ticktick"
	domainsync "github.com/bluzter/ticktick-ews-bridge/internal/domain/sync"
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

func TestRetryingCalendarEventCandidateFinderRetriesTransientFailure(t *testing.T) {
	t.Parallel()

	finder := &retryCandidateFinderStub{
		results: []retryCandidateFinderResult{
			{err: errors.New("temporary ews failure")},
			{candidates: []domainsync.CalendarEventCandidate{{EventID: "event-1", ChangeKey: "ck-1"}}},
		},
	}

	retrying := observability.NewRetryingCalendarEventCandidateFinder(finder, observability.RetryConfig{
		Attempts: 3,
		Logger:   slog.New(slog.NewJSONHandler(io.Discard, nil)),
		Sleep:    func(context.Context, int) error { return nil },
	})

	candidates, err := retrying.FindCalendarEventCandidates(
		context.Background(),
		time.Date(2026, 3, 31, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC),
	)
	if err != nil {
		t.Fatalf("expected retrying candidate finder to succeed, got %v", err)
	}

	if len(candidates) != 1 || candidates[0].EventID != "event-1" {
		t.Fatalf("expected candidate to be returned after retry, got %+v", candidates)
	}

	if finder.calls != 2 {
		t.Fatalf("expected candidate finder to be called twice, got %d", finder.calls)
	}
}

func TestRetryingCalendarEventRefResolverRetriesTransientFailure(t *testing.T) {
	t.Parallel()

	resolver := &retryResolverStub{
		results: []retryResolverResult{
			{err: errors.New("temporary ews failure")},
			{ref: domainsync.CalendarEventRef{EventID: "event-1", ChangeKey: "ck-2"}, found: true},
		},
	}

	retrying := observability.NewRetryingCalendarEventRefResolver(resolver, observability.RetryConfig{
		Attempts: 3,
		Logger:   slog.New(slog.NewJSONHandler(io.Discard, nil)),
		Sleep:    func(context.Context, int) error { return nil },
	})

	ref, found, err := retrying.ResolveCalendarEventRef(context.Background(), "event-1")
	if err != nil {
		t.Fatalf("expected retrying resolver to succeed, got %v", err)
	}

	if !found || ref.ChangeKey != "ck-2" {
		t.Fatalf("expected resolved ref after retry, got found=%v ref=%+v", found, ref)
	}

	if resolver.calls != 2 {
		t.Fatalf("expected resolver to be called twice, got %d", resolver.calls)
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

type retryCandidateFinderStub struct {
	results []retryCandidateFinderResult
	calls   int
}

type retryCandidateFinderResult struct {
	candidates []domainsync.CalendarEventCandidate
	err        error
}

func (s *retryCandidateFinderStub) FindCalendarEventCandidates(context.Context, time.Time, time.Time) ([]domainsync.CalendarEventCandidate, error) {
	current := s.results[s.calls]
	s.calls++
	return current.candidates, current.err
}

var _ ewsport.CalendarEventCandidateFinder = (*retryCandidateFinderStub)(nil)

type retryResolverStub struct {
	results []retryResolverResult
	calls   int
}

type retryResolverResult struct {
	ref   domainsync.CalendarEventRef
	found bool
	err   error
}

func (s *retryResolverStub) ResolveCalendarEventRef(context.Context, string) (domainsync.CalendarEventRef, bool, error) {
	current := s.results[s.calls]
	s.calls++
	return current.ref, current.found, current.err
}

var _ ewsport.CalendarEventRefResolver = (*retryResolverStub)(nil)
