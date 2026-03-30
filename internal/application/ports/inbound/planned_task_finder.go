package inbound

import (
	"context"

	domainsync "github.com/bluzter/ticktick-ews-bridge/internal/domain/sync"
)

type PlannedTaskFinder interface {
	FindPlannedTasks(context.Context) ([]domainsync.PlannedTask, error)
}
