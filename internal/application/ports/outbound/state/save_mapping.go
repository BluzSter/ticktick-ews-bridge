package state

import (
	"context"

	domainsync "github.com/bluzter/ticktick-ews-bridge/internal/domain/sync"
)

type SaveMapping interface {
	SaveMapping(ctx context.Context, mapping domainsync.Mapping) error
}
