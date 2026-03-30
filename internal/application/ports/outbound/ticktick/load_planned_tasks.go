package ticktick

import (
	"context"

	domainsync "github.com/bluzter/ticktick-ews-bridge/internal/domain/sync"
)

type PlannedTaskLoader interface {
	LoadPlannedTasks(context.Context) ([]domainsync.PlannedTask, error)
}
