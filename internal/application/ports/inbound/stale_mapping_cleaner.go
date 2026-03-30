package inbound

import "context"

type StaleMappingCleaner interface {
	CleanStaleMappings(context.Context, map[string]struct{}) (SyncOnceResult, error)
}
