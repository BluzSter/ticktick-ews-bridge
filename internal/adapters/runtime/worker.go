package runtime

import (
	"context"
	"log/slog"
	"time"

	"github.com/lmboltenkov/ticktick-ews-bridge/internal/adapters/observability"
	"github.com/lmboltenkov/ticktick-ews-bridge/internal/application/ports/inbound"
)

type WorkerConfig struct {
	Interval time.Duration
	Logger   *slog.Logger
	Metrics  *observability.Metrics
}

type WorkerRunner struct {
	base     inbound.SyncRunner
	interval time.Duration
	logger   *slog.Logger
	metrics  *observability.Metrics
}

func NewWorkerRunner(base inbound.SyncRunner, cfg WorkerConfig) *WorkerRunner {
	metrics := cfg.Metrics
	if metrics == nil {
		metrics = observability.NewMetrics()
	}

	return &WorkerRunner{
		base:     base,
		interval: cfg.Interval,
		logger:   cfg.Logger,
		metrics:  metrics,
	}
}

func (w *WorkerRunner) SyncOnce(ctx context.Context) (inbound.SyncOnceResult, error) {
	return w.base.SyncOnce(ctx)
}

func (w *WorkerRunner) RunWorker(ctx context.Context) error {
	w.runCycle(ctx)

	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			w.runCycle(ctx)
		}
	}
}

func (w *WorkerRunner) runCycle(ctx context.Context) {
	startedAt := time.Now()
	result, err := w.base.SyncOnce(ctx)
	duration := time.Since(startedAt)

	if err != nil {
		w.metrics.RecordFailure(err)
		observability.LogWorkerCycleFailed(ctx, w.logger, err, duration, w.metrics.Snapshot())
		return
	}

	w.metrics.RecordSuccess(result)
	observability.LogWorkerCycleCompleted(ctx, w.logger, result, duration, w.metrics.Snapshot())
}
