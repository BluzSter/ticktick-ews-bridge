package state

import (
	"context"

	domainsync "github.com/bluzter/ticktick-ews-bridge/internal/domain/sync"
)

type MappingStore interface {
	FindByTickTickTaskID(ctx context.Context, taskID string) (domainsync.Mapping, bool, error)
	SaveMapping(ctx context.Context, mapping domainsync.Mapping) error
	ListMappings(ctx context.Context) ([]domainsync.Mapping, error)
}
