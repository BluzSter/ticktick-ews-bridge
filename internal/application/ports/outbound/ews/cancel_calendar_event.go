package ews

import (
	"context"

	domainsync "github.com/lmboltenkov/ticktick-ews-bridge/internal/domain/sync"
)

type CalendarEventCanceler interface {
	CancelCalendarEvent(ctx context.Context, event domainsync.CalendarEventRef) error
}
