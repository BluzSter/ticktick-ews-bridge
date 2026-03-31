package sync

import "time"

type CalendarEventRef struct {
	EventID   string
	ChangeKey string
}

type CalendarEventCandidate struct {
	EventID     string
	ChangeKey   string
	Title       string
	Description string
	StartAt     time.Time
	DueAt       time.Time
}
