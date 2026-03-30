package sync

import "time"

type PlannedTask struct {
	ID          string
	ProjectID   string
	Title       string
	Description string
	TimeZone    string
	StartAt     time.Time
	DueAt       time.Time
}

func (t PlannedTask) IsScheduled() bool {
	return !t.StartAt.IsZero() || !t.DueAt.IsZero()
}
