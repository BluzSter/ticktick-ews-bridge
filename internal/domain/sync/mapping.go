package sync

import "time"

type Mapping struct {
	TickTickTaskID string
	EWSEventID     string
	EWSChangeKey   string
	ProjectID      string
	Checksum       string
	LastSeenAt     time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
	DeletedAt      *time.Time
}
