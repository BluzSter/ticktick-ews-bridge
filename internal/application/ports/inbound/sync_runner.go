package inbound

import "context"

type SyncRunner interface {
	SyncOnce(context.Context) error
	RunWorker(context.Context) error
}
