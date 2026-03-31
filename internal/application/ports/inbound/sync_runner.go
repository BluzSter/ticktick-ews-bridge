package inbound

import (
	"context"

	domainsync "github.com/bluzter/ticktick-ews-bridge/internal/domain/sync"
)

type SyncOnceResult struct {
	PlannedTasks []domainsync.PlannedTask
	Created      []domainsync.Mapping
	Updated      []domainsync.Mapping
	Deduplicated []domainsync.Mapping
	Deleted      []domainsync.Mapping
	Skipped      []domainsync.PlannedTask
	Ambiguous    []domainsync.PlannedTask
}

type SyncRunner interface {
	SyncOnce(context.Context) (SyncOnceResult, error)
	RunWorker(context.Context) error
}
