package config

import (
	"os"
	"strings"
	"time"
)

const (
	defaultAppEnv       = "development"
	defaultLogLevel     = "info"
	defaultSyncInterval = 5 * time.Minute
)

type Config struct {
	AppEnv       string
	LogLevel     string
	SQLitePath   string
	SyncInterval time.Duration
}

func LoadFromEnv() (Config, error) {
	cfg := Config{
		AppEnv:       readEnv("BRIDGE_APP_ENV", defaultAppEnv),
		LogLevel:     readEnv("BRIDGE_LOG_LEVEL", defaultLogLevel),
		SQLitePath:   strings.TrimSpace(os.Getenv("BRIDGE_SQLITE_PATH")),
		SyncInterval: defaultSyncInterval,
	}

	if raw := strings.TrimSpace(os.Getenv("BRIDGE_SYNC_INTERVAL")); raw != "" {
		interval, err := time.ParseDuration(raw)
		if err != nil {
			return Config{}, err
		}
		cfg.SyncInterval = interval
	}

	return cfg, Validate(cfg)
}

func readEnv(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}

	return value
}
