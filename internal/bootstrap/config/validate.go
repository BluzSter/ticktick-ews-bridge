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

	if hasAnyEWSValue(cfg) {
		if _, err := url.ParseRequestURI(strings.TrimSpace(cfg.EWSBaseURL)); err != nil {
			problems = append(problems, "ews_base_url must be a valid URL")
		}

		if strings.TrimSpace(cfg.EWSUsername) == "" {
			problems = append(problems, "ews_username is required")
		}

		if strings.TrimSpace(cfg.EWSPassword) == "" {
			problems = append(problems, "ews_password is required")
		}

		if strings.TrimSpace(cfg.EWSMailbox) == "" {
			problems = append(problems, "ews_mailbox is required")
		}
	}

	if len(problems) == 0 {
		return nil
	}

	return errors.New(fmt.Sprintf("invalid config: %s", strings.Join(problems, ", ")))
}

func hasAnyEWSValue(cfg Config) bool {
	return strings.TrimSpace(cfg.EWSBaseURL) != "" ||
		strings.TrimSpace(cfg.EWSUsername) != "" ||
		strings.TrimSpace(cfg.EWSPassword) != "" ||
		strings.TrimSpace(cfg.EWSDomain) != "" ||
		strings.TrimSpace(cfg.EWSMailbox) != ""
}
