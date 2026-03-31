package observability

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	ewsport "github.com/bluzter/ticktick-ews-bridge/internal/application/ports/outbound/ews"
	ticktickport "github.com/bluzter/ticktick-ews-bridge/internal/application/ports/outbound/ticktick"
	domainsync "github.com/bluzter/ticktick-ews-bridge/internal/domain/sync"
)

type RetryConfig struct {
	Attempts int
	Logger   *slog.Logger
	Sleep    func(context.Context, int) error
}

type RetryingPlannedTaskLoader struct {
	next   ticktickport.PlannedTaskLoader
	config RetryConfig
}

type RetryingCalendarEventUpserter struct {
	next   ewsport.CalendarEventUpserter
	config RetryConfig
}

type RetryingCalendarEventCandidateFinder struct {
	next   ewsport.CalendarEventCandidateFinder
	config RetryConfig
}

type RetryingCalendarEventRefResolver struct {
	next   ewsport.CalendarEventRefResolver
	config RetryConfig
}

type RetryingCalendarEventCanceler struct {
	next   ewsport.CalendarEventCanceler
	config RetryConfig
}

func NewRetryingPlannedTaskLoader(next ticktickport.PlannedTaskLoader, cfg RetryConfig) *RetryingPlannedTaskLoader {
	return &RetryingPlannedTaskLoader{next: next, config: normalizeRetryConfig(cfg)}
}

func NewRetryingCalendarEventUpserter(next ewsport.CalendarEventUpserter, cfg RetryConfig) *RetryingCalendarEventUpserter {
	return &RetryingCalendarEventUpserter{next: next, config: normalizeRetryConfig(cfg)}
}

func NewRetryingCalendarEventCandidateFinder(next ewsport.CalendarEventCandidateFinder, cfg RetryConfig) *RetryingCalendarEventCandidateFinder {
	return &RetryingCalendarEventCandidateFinder{next: next, config: normalizeRetryConfig(cfg)}
}

func NewRetryingCalendarEventRefResolver(next ewsport.CalendarEventRefResolver, cfg RetryConfig) *RetryingCalendarEventRefResolver {
	return &RetryingCalendarEventRefResolver{next: next, config: normalizeRetryConfig(cfg)}
}

func NewRetryingCalendarEventCanceler(next ewsport.CalendarEventCanceler, cfg RetryConfig) *RetryingCalendarEventCanceler {
	return &RetryingCalendarEventCanceler{next: next, config: normalizeRetryConfig(cfg)}
}

func (r *RetryingPlannedTaskLoader) LoadPlannedTasks(ctx context.Context) ([]domainsync.PlannedTask, error) {
	var tasks []domainsync.PlannedTask
	err := retry(ctx, r.config, "ticktick_load_planned_tasks", func() error {
		loaded, err := r.next.LoadPlannedTasks(ctx)
		if err != nil {
			return err
		}
		tasks = loaded
		return nil
	})
	return tasks, err
}

func (r *RetryingCalendarEventUpserter) UpsertCalendarEvent(ctx context.Context, task domainsync.PlannedTask, existing *domainsync.CalendarEventRef) (domainsync.CalendarEventRef, error) {
	var ref domainsync.CalendarEventRef
	err := retry(ctx, r.config, "ews_upsert_calendar_event", func() error {
		updated, err := r.next.UpsertCalendarEvent(ctx, task, existing)
		if err != nil {
			return err
		}
		ref = updated
		return nil
	})
	return ref, err
}

func (r *RetryingCalendarEventCandidateFinder) FindCalendarEventCandidates(ctx context.Context, windowStart time.Time, windowEnd time.Time) ([]domainsync.CalendarEventCandidate, error) {
	var candidates []domainsync.CalendarEventCandidate
	err := retry(ctx, r.config, "ews_find_calendar_event_candidates", func() error {
		found, err := r.next.FindCalendarEventCandidates(ctx, windowStart, windowEnd)
		if err != nil {
			return err
		}
		candidates = found
		return nil
	})
	return candidates, err
}

func (r *RetryingCalendarEventRefResolver) ResolveCalendarEventRef(ctx context.Context, eventID string) (domainsync.CalendarEventRef, bool, error) {
	var (
		ref   domainsync.CalendarEventRef
		found bool
	)
	err := retry(ctx, r.config, "ews_resolve_calendar_event_ref", func() error {
		resolved, exists, err := r.next.ResolveCalendarEventRef(ctx, eventID)
		if err != nil {
			return err
		}
		ref = resolved
		found = exists
		return nil
	})
	return ref, found, err
}

func (r *RetryingCalendarEventCanceler) CancelCalendarEvent(ctx context.Context, event domainsync.CalendarEventRef) error {
	return retry(ctx, r.config, "ews_cancel_calendar_event", func() error {
		return r.next.CancelCalendarEvent(ctx, event)
	})
}

func retry(ctx context.Context, cfg RetryConfig, capability string, operation func() error) error {
	var lastErr error

	for attempt := 1; attempt <= cfg.Attempts; attempt++ {
		if err := operation(); err != nil {
			lastErr = err
			if attempt == cfg.Attempts {
				break
			}

			logRetryAttempt(ctx, cfg.Logger, capability, attempt, err)
			if err := cfg.Sleep(ctx, attempt); err != nil {
				return err
			}
			continue
		}

		return nil
	}

	return fmt.Errorf("%s failed after %d attempts: %w", capability, cfg.Attempts, lastErr)
}

func normalizeRetryConfig(cfg RetryConfig) RetryConfig {
	if cfg.Attempts <= 0 {
		cfg.Attempts = 3
	}

	if cfg.Sleep == nil {
		cfg.Sleep = defaultSleep
	}

	return cfg
}

func defaultSleep(ctx context.Context, attempt int) error {
	timer := time.NewTimer(time.Duration(attempt) * 100 * time.Millisecond)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
