package config

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

func Validate(cfg Config) error {
	var problems []string

	if strings.TrimSpace(cfg.SQLitePath) == "" {
		problems = append(problems, "sqlite_path is required")
	}

	if cfg.SyncInterval <= 0 {
		problems = append(problems, "sync_interval must be greater than zero")
	}

	if strings.TrimSpace(cfg.TickTickAccessToken) != "" {
		if _, err := url.ParseRequestURI(strings.TrimSpace(cfg.TickTickBaseURL)); err != nil {
			problems = append(problems, "ticktick_base_url must be a valid URL")
		}
	}

	if len(problems) == 0 {
		return nil
	}

	return errors.New(fmt.Sprintf("invalid config: %s", strings.Join(problems, ", ")))
}
