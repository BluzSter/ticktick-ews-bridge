package observability

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/bluzter/ticktick-ews-bridge/internal/application/ports/inbound"
)

func LogWorkerCycleCompleted(ctx context.Context, logger *slog.Logger, result inbound.SyncOnceResult, duration time.Duration, snapshot Snapshot) {
	if logger == nil {
		return
	}

	logger.InfoContext(ctx, "worker cycle completed",
		"duration_ms", duration.Milliseconds(),
		"created", len(result.Created),
		"updated", len(result.Updated),
		"deduplicated", len(result.Deduplicated),
		"deleted", len(result.Deleted),
		"skipped", len(result.Skipped),
		"ambiguous", len(result.Ambiguous),
		"total_runs", snapshot.Runs,
		"failed_runs", snapshot.FailedRuns,
	)
}

func LogWorkerCycleFailed(ctx context.Context, logger *slog.Logger, err error, duration time.Duration, snapshot Snapshot) {
	if logger == nil {
		return
	}

	logger.ErrorContext(ctx, "worker cycle failed",
		"duration_ms", duration.Milliseconds(),
		"error_kind", classifyError(err),
		"error", err,
		"total_runs", snapshot.Runs,
		"failed_runs", snapshot.FailedRuns,
	)
}

func logRetryAttempt(ctx context.Context, logger *slog.Logger, capability string, attempt int, err error) {
	if logger == nil {
		return
	}

	logger.WarnContext(ctx, "retrying outbound operation",
		"capability", capability,
		"attempt", attempt,
		"error_kind", classifyError(err),
		"error", err,
	)
}

func classifyError(err error) string {
	switch {
	case err == nil:
		return "none"
	case errors.Is(err, context.Canceled):
		return "context_canceled"
	case errors.Is(err, context.DeadlineExceeded):
		return "deadline_exceeded"
	}

	text := strings.ToLower(err.Error())
	switch {
	case strings.Contains(text, "ticktick"):
		return "ticktick_failure"
	case strings.Contains(text, "ews"):
		return "ews_failure"
	case strings.Contains(text, "sqlite"), strings.Contains(text, "database"), strings.Contains(text, "sql"):
		return "state_store_failure"
	default:
		return "sync_failure"
	}
}
