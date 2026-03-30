package state

import (
	"context"

	domainsync "github.com/bluzter/ticktick-ews-bridge/internal/domain/sync"
)

type ListMappings interface {
	ListMappings(ctx context.Context) ([]domainsync.Mapping, error)
}
