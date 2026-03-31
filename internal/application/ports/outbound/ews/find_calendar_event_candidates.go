package ews

import (
	"context"
	"time"

	domainsync "github.com/bluzter/ticktick-ews-bridge/internal/domain/sync"
)

type CalendarEventCandidateFinder interface {
	FindCalendarEventCandidates(ctx context.Context, windowStart time.Time, windowEnd time.Time) ([]domainsync.CalendarEventCandidate, error)
}
