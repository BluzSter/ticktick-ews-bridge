package unit

import (
	"strings"
	"testing"
	"time"

	bridgeconfig "github.com/lmboltenkov/ticktick-ews-bridge/internal/bootstrap/config"
)

func TestValidateRejectsMissingSQLitePath(t *testing.T) {
	t.Parallel()

	cfg := bridgeconfig.Config{
		AppEnv:       "test",
		LogLevel:     "info",
		SyncInterval: 5 * time.Minute,
	}

	err := bridgeconfig.Validate(cfg)
	if err == nil {
		t.Fatal("expected validation error for missing sqlite path")
	}

	if !strings.Contains(err.Error(), "sqlite_path") {
		t.Fatalf("expected sqlite_path validation error, got %v", err)
	}
}

func TestValidateRejectsNonPositiveSyncInterval(t *testing.T) {
	t.Parallel()

	cfg := bridgeconfig.Config{
		AppEnv:       "test",
		LogLevel:     "debug",
		SQLitePath:   "state.db",
		SyncInterval: 0,
	}

	err := bridgeconfig.Validate(cfg)
	if err == nil {
		t.Fatal("expected validation error for sync interval")
	}

	if !strings.Contains(err.Error(), "sync_interval") {
		t.Fatalf("expected sync_interval validation error, got %v", err)
	}
}

func TestLoadFromEnvAppliesDefaultsAndReadsValues(t *testing.T) {
	t.Setenv("BRIDGE_APP_ENV", "production")
	t.Setenv("BRIDGE_LOG_LEVEL", "warn")
	t.Setenv("BRIDGE_SQLITE_PATH", "/tmp/bridge.db")

	cfg, err := bridgeconfig.LoadFromEnv()
	if err != nil {
		t.Fatalf("expected config to load, got %v", err)
	}

	if cfg.AppEnv != "production" {
		t.Fatalf("expected app env to be production, got %q", cfg.AppEnv)
	}

	if cfg.LogLevel != "warn" {
		t.Fatalf("expected log level to be warn, got %q", cfg.LogLevel)
	}

	if cfg.SQLitePath != "/tmp/bridge.db" {
		t.Fatalf("expected sqlite path to be loaded from env, got %q", cfg.SQLitePath)
	}

	if cfg.SyncInterval != 5*time.Minute {
		t.Fatalf("expected default sync interval to be 5m, got %s", cfg.SyncInterval)
	}
}

func TestValidateRejectsPartialEWSConfiguration(t *testing.T) {
	t.Parallel()

	cfg := bridgeconfig.Config{
		AppEnv:       "test",
		LogLevel:     "info",
		SQLitePath:   "state.db",
		SyncInterval: 5 * time.Minute,
		EWSBaseURL:   "https://exchange.example.com/EWS/Exchange.asmx",
		EWSUsername:  "svc-bridge",
	}

	err := bridgeconfig.Validate(cfg)
	if err == nil {
		t.Fatal("expected validation error for partial EWS config")
	}

	if !strings.Contains(err.Error(), "ews_password") || !strings.Contains(err.Error(), "ews_mailbox") {
		t.Fatalf("expected missing EWS field validation errors, got %v", err)
	}
}

func TestLoadFromEnvReadsEWSValues(t *testing.T) {
	t.Setenv("BRIDGE_SQLITE_PATH", "/tmp/bridge.db")
	t.Setenv("BRIDGE_EWS_BASE_URL", "https://exchange.example.com/EWS/Exchange.asmx")
	t.Setenv("BRIDGE_EWS_USERNAME", "svc-bridge")
	t.Setenv("BRIDGE_EWS_PASSWORD", "secret")
	t.Setenv("BRIDGE_EWS_DOMAIN", "EXAMPLE")
	t.Setenv("BRIDGE_EWS_MAILBOX", "calendar@example.com")

	cfg, err := bridgeconfig.LoadFromEnv()
	if err != nil {
		t.Fatalf("expected config to load, got %v", err)
	}

	if cfg.EWSBaseURL != "https://exchange.example.com/EWS/Exchange.asmx" {
		t.Fatalf("expected EWS base URL to be loaded, got %q", cfg.EWSBaseURL)
	}

	if cfg.EWSUsername != "svc-bridge" {
		t.Fatalf("expected EWS username to be loaded, got %q", cfg.EWSUsername)
	}

	if cfg.EWSPassword != "secret" {
		t.Fatalf("expected EWS password to be loaded, got %q", cfg.EWSPassword)
	}

	if cfg.EWSDomain != "EXAMPLE" {
		t.Fatalf("expected EWS domain to be loaded, got %q", cfg.EWSDomain)
	}

	if cfg.EWSMailbox != "calendar@example.com" {
		t.Fatalf("expected EWS mailbox to be loaded, got %q", cfg.EWSMailbox)
	}
}
