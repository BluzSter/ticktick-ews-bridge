package inbound

import (
	"context"

	domainsync "github.com/bluzter/ticktick-ews-bridge/internal/domain/sync"
)

type PlannedTaskReconciler interface {
	ReconcilePlannedTask(context.Context, domainsync.PlannedTask) (SyncOnceResult, error)
}
