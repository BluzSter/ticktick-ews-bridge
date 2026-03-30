package bootstrap

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"time"

	ticktickadapter "github.com/lmboltenkov/ticktick-ews-bridge/internal/adapters/ticktick"
	"github.com/lmboltenkov/ticktick-ews-bridge/internal/application/ports/inbound"
	"github.com/lmboltenkov/ticktick-ews-bridge/internal/application/usecase/syncplannedtasks"
	"github.com/lmboltenkov/ticktick-ews-bridge/internal/bootstrap/config"
	domainsync "github.com/lmboltenkov/ticktick-ews-bridge/internal/domain/sync"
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

	if deps.Runner == nil {
		runner, err := newDefaultRunner(cfg)
		if err != nil {
			return nil, err
		}
		deps.Runner = runner
	}

	logger := slog.New(slog.NewJSONHandler(stderr, &slog.HandlerOptions{
		Level: parseLogLevel(cfg.LogLevel),
	}))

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

func newDefaultRunner(cfg config.Config) (inbound.SyncRunner, error) {
	if strings.TrimSpace(cfg.TickTickAccessToken) == "" {
		return NoopSyncRunner{}, nil
	}

	client, err := ticktickadapter.NewClient(cfg.TickTickBaseURL, cfg.TickTickAccessToken)
	if err != nil {
		return nil, err
	}

	return syncplannedtasks.NewService(ticktickadapter.NewPlannedTaskReader(client)), nil
}

func writeSyncSummary(writer io.Writer, result inbound.SyncOnceResult) error {
	for _, task := range result.PlannedTasks {
		description := task.Description
		if description == "" {
			description = "-"
		}

		if _, err := fmt.Fprintf(
			writer,
			"%s | %s | %s | %s\n",
			task.ID,
			task.Title,
			firstScheduledTime(task).Format(time.RFC3339),
			description,
		); err != nil {
			return err
		}
	}

	return nil
}

func firstScheduledTime(task domainsync.PlannedTask) time.Time {
	if !task.StartAt.IsZero() {
		return task.StartAt
	}

	return task.DueAt
}
