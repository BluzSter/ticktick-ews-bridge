package bootstrap

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"time"

	ewsadapter "github.com/lmboltenkov/ticktick-ews-bridge/internal/adapters/ews"
	"github.com/lmboltenkov/ticktick-ews-bridge/internal/adapters/observability"
	runtimeadapter "github.com/lmboltenkov/ticktick-ews-bridge/internal/adapters/runtime"
	storeadapter "github.com/lmboltenkov/ticktick-ews-bridge/internal/adapters/store"
	ticktickadapter "github.com/lmboltenkov/ticktick-ews-bridge/internal/adapters/ticktick"
	"github.com/lmboltenkov/ticktick-ews-bridge/internal/application/ports/inbound"
	"github.com/lmboltenkov/ticktick-ews-bridge/internal/application/usecase/syncplannedtasks"
	"github.com/lmboltenkov/ticktick-ews-bridge/internal/bootstrap/config"
)

type Dependencies struct {
	Runner inbound.SyncRunner
	Stdout io.Writer
	Stderr io.Writer
}

type Application struct {
	config config.Config
	logger *slog.Logger
	runner inbound.SyncRunner
	stdout io.Writer
	stderr io.Writer
}

func NewApplication(cfg config.Config, deps Dependencies) (*Application, error) {
	if err := config.Validate(cfg); err != nil {
		return nil, err
	}

	stdout := deps.Stdout
	if stdout == nil {
		return nil, fmt.Errorf("stdout writer is required")
	}

	stderr := deps.Stderr
	if stderr == nil {
		return nil, fmt.Errorf("stderr writer is required")
	}

	logger := slog.New(slog.NewJSONHandler(stderr, &slog.HandlerOptions{
		Level: parseLogLevel(cfg.LogLevel),
	}))

	if deps.Runner == nil {
		runner, err := newDefaultRunner(cfg, logger)
		if err != nil {
			return nil, err
		}
		deps.Runner = runner
	}

	return &Application{
		config: cfg,
		logger: logger,
		runner: deps.Runner,
		stdout: stdout,
		stderr: stderr,
	}, nil
}

func (a *Application) Run(ctx context.Context, args []string) error {
	switch {
	case len(args) == 1 && args[0] == "healthcheck":
		_, err := fmt.Fprintln(a.stdout, "ok")
		return err
	case len(args) == 2 && args[0] == "sync" && args[1] == "once":
		result, err := a.runner.SyncOnce(ctx)
		if err != nil {
			return err
		}

		a.logger.InfoContext(ctx, "sync once finished", "sqlite_path", a.config.SQLitePath)
		if _, err := fmt.Fprintln(a.stdout, "sync completed"); err != nil {
			return err
		}

		return writeSyncSummary(a.stdout, result)
	case len(args) == 1 && args[0] == "worker":
		a.logger.InfoContext(ctx, "worker started", "sync_interval", a.config.SyncInterval.String())
		return a.runner.RunWorker(ctx)
	default:
		return fmt.Errorf("unknown command: %s", strings.Join(args, " "))
	}
}

type NoopSyncRunner struct{}

func (NoopSyncRunner) SyncOnce(context.Context) (inbound.SyncOnceResult, error) {
	return inbound.SyncOnceResult{}, nil
}

func (NoopSyncRunner) RunWorker(context.Context) error {
	return nil
}

func parseLogLevel(value string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

func newDefaultRunner(cfg config.Config, logger *slog.Logger) (inbound.SyncRunner, error) {
	if strings.TrimSpace(cfg.TickTickAccessToken) == "" {
		return NoopSyncRunner{}, nil
	}

	client, err := ticktickadapter.NewClient(cfg.TickTickBaseURL, cfg.TickTickAccessToken)
	if err != nil {
		return nil, err
	}

	reader := observability.NewRetryingPlannedTaskLoader(
		ticktickadapter.NewPlannedTaskReader(client),
		observability.RetryConfig{
			Attempts: 3,
			Logger:   logger,
		},
	)

	if !configHasEWS(cfg) {
		return runtimeadapter.NewWorkerRunner(
			syncplannedtasks.NewService(reader, nil, nil, nil, nil),
			runtimeadapter.WorkerConfig{
				Interval: cfg.SyncInterval,
				Logger:   logger,
				Metrics:  observability.NewMetrics(),
			},
		), nil
	}

	ewsClient, err := ewsadapter.NewClient(ewsadapter.Config{
		BaseURL:  cfg.EWSBaseURL,
		Username: cfg.EWSUsername,
		Password: cfg.EWSPassword,
		Domain:   cfg.EWSDomain,
		Mailbox:  cfg.EWSMailbox,
	})
	if err != nil {
		return nil, err
	}

	mappingStore, err := storeadapter.NewSQLiteMappingStore(cfg.SQLitePath)
	if err != nil {
		return nil, err
	}

	syncLock, err := storeadapter.NewSQLiteSyncLock(cfg.SQLitePath)
	if err != nil {
		return nil, err
	}

	upserter := observability.NewRetryingCalendarEventUpserter(
		ewsClient,
		observability.RetryConfig{
			Attempts: 3,
			Logger:   logger,
		},
	)
	canceler := observability.NewRetryingCalendarEventCanceler(
		ewsClient,
		observability.RetryConfig{
			Attempts: 3,
			Logger:   logger,
		},
	)

	return runtimeadapter.NewWorkerRunner(
		syncplannedtasks.NewService(reader, upserter, canceler, mappingStore, syncLock),
		runtimeadapter.WorkerConfig{
			Interval: cfg.SyncInterval,
			Logger:   logger,
			Metrics:  observability.NewMetrics(),
		},
	), nil
}

func writeSyncSummary(writer io.Writer, result inbound.SyncOnceResult) error {
	for _, task := range result.PlannedTasks {
		description := task.Description
		if description == "" {
			description = "-"
		}

		if _, err := fmt.Fprintf(
			writer,
			"%s | %s | start=%s | due=%s | %s\n",
			task.ID,
			task.Title,
			formatTaskTime(task.StartAt),
			formatTaskTime(task.DueAt),
			description,
		); err != nil {
			return err
		}
	}

	for _, mapping := range result.Created {
		if _, err := fmt.Fprintf(
			writer,
			"created task_id=%s ews_event_id=%s\n",
			mapping.TickTickTaskID,
			mapping.EWSEventID,
		); err != nil {
			return err
		}
	}

	for _, mapping := range result.Updated {
		if _, err := fmt.Fprintf(
			writer,
			"updated task_id=%s ews_event_id=%s\n",
			mapping.TickTickTaskID,
			mapping.EWSEventID,
		); err != nil {
			return err
		}
	}

	for _, mapping := range result.Deleted {
		if _, err := fmt.Fprintf(
			writer,
			"deleted task_id=%s ews_event_id=%s\n",
			mapping.TickTickTaskID,
			mapping.EWSEventID,
		); err != nil {
			return err
		}
	}

	_, err := fmt.Fprintf(
		writer,
		"summary created=%d updated=%d deleted=%d skipped=%d\n",
		len(result.Created),
		len(result.Updated),
		len(result.Deleted),
		len(result.Skipped),
	)
	return err
}

func formatTaskTime(value time.Time) string {
	if value.IsZero() {
		return "-"
	}

	return value.Format(time.RFC3339)
}

func configHasEWS(cfg config.Config) bool {
	return strings.TrimSpace(cfg.EWSBaseURL) != "" ||
		strings.TrimSpace(cfg.EWSUsername) != "" ||
		strings.TrimSpace(cfg.EWSPassword) != "" ||
		strings.TrimSpace(cfg.EWSDomain) != "" ||
		strings.TrimSpace(cfg.EWSMailbox) != ""
}
