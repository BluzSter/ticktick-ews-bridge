package inbound

import (
	"context"

	domainsync "github.com/lmboltenkov/ticktick-ews-bridge/internal/domain/sync"
)

type SyncOnceResult struct {
	PlannedTasks []domainsync.PlannedTask
}

type SyncRunner interface {
	SyncOnce(context.Context) (SyncOnceResult, error)
	RunWorker(context.Context) error
}
