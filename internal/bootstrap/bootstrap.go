package bootstrap

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"time"

	ewsadapter "github.com/bluzter/ticktick-ews-bridge/internal/adapters/ews"
	"github.com/bluzter/ticktick-ews-bridge/internal/adapters/observability"
	runtimeadapter "github.com/bluzter/ticktick-ews-bridge/internal/adapters/runtime"
	storeadapter "github.com/bluzter/ticktick-ews-bridge/internal/adapters/store"
	ticktickadapter "github.com/bluzter/ticktick-ews-bridge/internal/adapters/ticktick"
	"github.com/bluzter/ticktick-ews-bridge/internal/application/ports/inbound"
	cleanupstalemappings "github.com/bluzter/ticktick-ews-bridge/internal/application/usecase/cleanupstalemappings"
	findplannedtasks "github.com/bluzter/ticktick-ews-bridge/internal/application/usecase/findplannedtasks"
	healthcheckusecase "github.com/bluzter/ticktick-ews-bridge/internal/application/usecase/healthcheck"
	reconcileplannedtask "github.com/bluzter/ticktick-ews-bridge/internal/application/usecase/reconcileplannedtask"
	synconce "github.com/bluzter/ticktick-ews-bridge/internal/application/usecase/synconce"
	"github.com/bluzter/ticktick-ews-bridge/internal/bootstrap/config"
)

type Dependencies struct {
	Runner        inbound.SyncRunner
	Healthchecker inbound.HealthcheckRunner
	Stdout        io.Writer
	Stderr        io.Writer
}

type Application struct {
	config        config.Config
	logger        *slog.Logger
	runner        inbound.SyncRunner
	healthchecker inbound.HealthcheckRunner
	stdout        io.Writer
	stderr        io.Writer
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

	return &Application{
		config:        cfg,
		logger:        logger,
		runner:        deps.Runner,
		healthchecker: deps.Healthchecker,
		stdout:        stdout,
		stderr:        stderr,
	}, nil
}

func (a *Application) Run(ctx context.Context, args []string) error {
	switch {
	case len(args) == 1 && args[0] == "healthcheck":
		healthchecker, err := a.healthcheckRunner()
		if err != nil {
			return err
		}

		if err := healthchecker.RunHealthcheck(ctx); err != nil {
			return err
		}

		_, err = fmt.Fprintln(a.stdout, "ok")
		return err
	case len(args) == 2 && args[0] == "sync" && args[1] == "once":
		runner, err := a.syncRunner()
		if err != nil {
			return err
		}

		result, err := runner.SyncOnce(ctx)
		if err != nil {
			return err
		}

		a.logger.InfoContext(ctx, "sync once finished", "sqlite_path", a.config.SQLitePath)
		if _, err := fmt.Fprintln(a.stdout, "sync completed"); err != nil {
			return err
		}

		return writeSyncSummary(a.stdout, result)
	case len(args) == 1 && args[0] == "worker":
		runner, err := a.syncRunner()
		if err != nil {
			return err
		}

		a.logger.InfoContext(ctx, "worker started", "sync_interval", a.config.SyncInterval.String())
		return runner.RunWorker(ctx)
	default:
		return fmt.Errorf("unknown command: %s", strings.Join(args, " "))
	}
}

func (a *Application) syncRunner() (inbound.SyncRunner, error) {
	if a.runner == nil {
		runner, err := newDefaultRunner(a.config, a.logger)
		if err != nil {
			return nil, err
		}
		a.runner = runner
	}

	return a.runner, nil
}

func (a *Application) healthcheckRunner() (inbound.HealthcheckRunner, error) {
	if a.healthchecker == nil {
		healthchecker, err := newDefaultHealthchecker(a.config)
		if err != nil {
			return nil, err
		}
		a.healthchecker = healthchecker
	}

	return a.healthchecker, nil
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
	finder := findplannedtasks.NewService(reader)

	if !configHasEWS(cfg) {
		return runtimeadapter.NewWorkerRunner(
			synconce.NewService(nil, finder, nil, nil),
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
	candidateFinder := observability.NewRetryingCalendarEventCandidateFinder(
		ewsClient,
		observability.RetryConfig{
			Attempts: 3,
			Logger:   logger,
		},
	)
	eventResolver := observability.NewRetryingCalendarEventRefResolver(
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
	reconciler := reconcileplannedtask.NewService(mappingStore, mappingStore, candidateFinder, eventResolver, upserter, nil)
	cleaner := cleanupstalemappings.NewService(mappingStore, mappingStore, canceler, nil)

	return runtimeadapter.NewWorkerRunner(
		synconce.NewService(syncLock, finder, reconciler, cleaner),
		runtimeadapter.WorkerConfig{
			Interval: cfg.SyncInterval,
			Logger:   logger,
			Metrics:  observability.NewMetrics(),
		},
	), nil
}

func newDefaultHealthchecker(cfg config.Config) (inbound.HealthcheckRunner, error) {
	if err := validateHealthcheckConfig(cfg); err != nil {
		return nil, err
	}

	ticktickClient, err := ticktickadapter.NewClient(cfg.TickTickBaseURL, cfg.TickTickAccessToken)
	if err != nil {
		return nil, err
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

	return healthcheckusecase.NewService(ticktickClient, ewsClient), nil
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

	for _, mapping := range result.Deduplicated {
		if _, err := fmt.Fprintf(
			writer,
			"deduplicated task_id=%s ews_event_id=%s\n",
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

	for _, task := range result.Ambiguous {
		if _, err := fmt.Fprintf(
			writer,
			"ambiguous task_id=%s title=%s\n",
			task.ID,
			task.Title,
		); err != nil {
			return err
		}
	}

	_, err := fmt.Fprintf(
		writer,
		"summary created=%d updated=%d deduplicated=%d deleted=%d skipped=%d ambiguous=%d\n",
		len(result.Created),
		len(result.Updated),
		len(result.Deduplicated),
		len(result.Deleted),
		len(result.Skipped),
		len(result.Ambiguous),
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

func validateHealthcheckConfig(cfg config.Config) error {
	if strings.TrimSpace(cfg.TickTickAccessToken) == "" || !configHasRequiredEWS(cfg) {
		return fmt.Errorf("healthcheck requires TickTick access token and full EWS configuration")
	}

	return nil
}

func configHasRequiredEWS(cfg config.Config) bool {
	return strings.TrimSpace(cfg.EWSBaseURL) != "" &&
		strings.TrimSpace(cfg.EWSUsername) != "" &&
		strings.TrimSpace(cfg.EWSPassword) != "" &&
		strings.TrimSpace(cfg.EWSMailbox) != ""
}
