package state

import (
	"context"

	domainsync "github.com/bluzter/ticktick-ews-bridge/internal/domain/sync"
)

type FindMappingByTaskID interface {
	FindByTickTickTaskID(ctx context.Context, taskID string) (domainsync.Mapping, bool, error)
}
