package ews

import (
	"context"

	domainsync "github.com/bluzter/ticktick-ews-bridge/internal/domain/sync"
)

type CalendarEventUpserter interface {
	UpsertCalendarEvent(ctx context.Context, task domainsync.PlannedTask, existing *domainsync.CalendarEventRef) (domainsync.CalendarEventRef, error)
}
