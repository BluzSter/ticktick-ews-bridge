package component

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/bluzter/ticktick-ews-bridge/internal/adapters/observability"
	runtimeadapter "github.com/bluzter/ticktick-ews-bridge/internal/adapters/runtime"
	"github.com/bluzter/ticktick-ews-bridge/internal/application/ports/inbound"
	"github.com/bluzter/ticktick-ews-bridge/internal/bootstrap"
	bridgeconfig "github.com/bluzter/ticktick-ews-bridge/internal/bootstrap/config"
	domainsync "github.com/bluzter/ticktick-ews-bridge/internal/domain/sync"
)

func TestApplicationWorkerRunsPeriodicSyncAndRecordsMetrics(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	metrics := observability.NewMetrics()
	logBuffer := &bytes.Buffer{}
	logger := slog.New(slog.NewJSONHandler(logBuffer, nil))

	runner := &workerStubRunner{
		results: []workerStubResult{
			{err: errors.New("ticktick transient failure")},
			{result: inbound.SyncOnceResult{
				Deduplicated: []domainsync.Mapping{{TickTickTaskID: "task-1", EWSEventID: "event-1"}},
				Ambiguous:    []domainsync.PlannedTask{{ID: "task-2", Title: "Two"}},
			}},
		},
		cancel: cancel,
	}

	worker := runtimeadapter.NewWorkerRunner(runner, runtimeadapter.WorkerConfig{
		Interval: 10 * time.Millisecond,
		Logger:   logger,
		Metrics:  metrics,
	})

	application, err := bootstrap.NewApplication(bridgeconfig.Config{
		AppEnv:       "test",
		LogLevel:     "debug",
		SQLitePath:   "state.db",
		SyncInterval: 10 * time.Millisecond,
	}, bootstrap.Dependencies{
		Runner: worker,
		Stdout: &bytes.Buffer{},
		Stderr: &bytes.Buffer{},
	})
	if err != nil {
		t.Fatalf("expected application to build, got %v", err)
	}

	if err := application.Run(ctx, []string{"worker"}); err != nil {
		t.Fatalf("expected worker command to stop cleanly on context cancellation, got %v", err)
	}

	snapshot := metrics.Snapshot()
	if snapshot.Runs < 2 {
		t.Fatalf("expected at least two worker cycles, got %d", snapshot.Runs)
	}

	if snapshot.FailedRuns != 1 {
		t.Fatalf("expected one failed worker cycle, got %d", snapshot.FailedRuns)
	}

	if snapshot.Deduplicated != 1 {
		t.Fatalf("expected deduplicated metric to equal one, got %d", snapshot.Deduplicated)
	}

	if snapshot.Ambiguous != 1 {
		t.Fatalf("expected ambiguous metric to equal one, got %d", snapshot.Ambiguous)
	}

	logs := logBuffer.String()
	if !strings.Contains(logs, "worker cycle failed") {
		t.Fatalf("expected failure log entry, got %q", logs)
	}

	if !strings.Contains(logs, "worker cycle completed") {
		t.Fatalf("expected success log entry, got %q", logs)
	}

	if !strings.Contains(logs, "\"deduplicated\":1") {
		t.Fatalf("expected deduplicated count in worker logs, got %q", logs)
	}

	if !strings.Contains(logs, "\"ambiguous\":1") {
		t.Fatalf("expected ambiguous count in worker logs, got %q", logs)
	}
}

type workerStubRunner struct {
	results []workerStubResult
	index   int
	cancel  context.CancelFunc
}

type workerStubResult struct {
	result inbound.SyncOnceResult
	err    error
}

func (r *workerStubRunner) SyncOnce(context.Context) (inbound.SyncOnceResult, error) {
	if r.index >= len(r.results) {
		if r.cancel != nil {
			r.cancel()
		}
		return inbound.SyncOnceResult{}, nil
	}

	current := r.results[r.index]
	r.index++
	if r.index >= len(r.results) && r.cancel != nil {
		r.cancel()
	}

	return current.result, current.err
}

func (r *workerStubRunner) RunWorker(context.Context) error {
	return nil
}
