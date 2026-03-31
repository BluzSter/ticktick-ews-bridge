package ews

import (
	"context"

	domainsync "github.com/bluzter/ticktick-ews-bridge/internal/domain/sync"
)

type CalendarEventRefResolver interface {
	ResolveCalendarEventRef(ctx context.Context, eventID string) (domainsync.CalendarEventRef, bool, error)
}
