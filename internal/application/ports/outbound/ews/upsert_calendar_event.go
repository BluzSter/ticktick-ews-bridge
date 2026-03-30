package ews

import (
	"context"

	domainsync "github.com/lmboltenkov/ticktick-ews-bridge/internal/domain/sync"
)

type CalendarEventUpserter interface {
	UpsertCalendarEvent(ctx context.Context, task domainsync.PlannedTask, existing *domainsync.CalendarEventRef) (domainsync.CalendarEventRef, error)
}
