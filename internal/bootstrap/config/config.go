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
	defaultTickTickURL  = "https://api.ticktick.com/open/v1"
)

type Config struct {
	AppEnv              string
	LogLevel            string
	SQLitePath          string
	SyncInterval        time.Duration
	TickTickBaseURL     string
	TickTickAccessToken string
	EWSBaseURL          string
	EWSUsername         string
	EWSPassword         string
	EWSDomain           string
	EWSMailbox          string
}

func LoadFromEnv() (Config, error) {
	cfg := Config{
		AppEnv:              readEnv("BRIDGE_APP_ENV", defaultAppEnv),
		LogLevel:            readEnv("BRIDGE_LOG_LEVEL", defaultLogLevel),
		SQLitePath:          strings.TrimSpace(os.Getenv("BRIDGE_SQLITE_PATH")),
		SyncInterval:        defaultSyncInterval,
		TickTickBaseURL:     readEnv("BRIDGE_TICKTICK_BASE_URL", defaultTickTickURL),
		TickTickAccessToken: strings.TrimSpace(os.Getenv("BRIDGE_TICKTICK_ACCESS_TOKEN")),
		EWSBaseURL:          strings.TrimSpace(os.Getenv("BRIDGE_EWS_BASE_URL")),
		EWSUsername:         strings.TrimSpace(os.Getenv("BRIDGE_EWS_USERNAME")),
		EWSPassword:         strings.TrimSpace(os.Getenv("BRIDGE_EWS_PASSWORD")),
		EWSDomain:           strings.TrimSpace(os.Getenv("BRIDGE_EWS_DOMAIN")),
		EWSMailbox:          strings.TrimSpace(os.Getenv("BRIDGE_EWS_MAILBOX")),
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
