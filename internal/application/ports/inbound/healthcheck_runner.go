package inbound

import "context"

type HealthcheckRunner interface {
	RunHealthcheck(context.Context) error
}
