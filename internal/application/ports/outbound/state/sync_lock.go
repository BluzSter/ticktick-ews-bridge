package state

import "context"

type SyncLock interface {
	Acquire(ctx context.Context) (func() error, error)
}
