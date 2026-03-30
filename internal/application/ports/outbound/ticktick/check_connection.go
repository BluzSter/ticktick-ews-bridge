package ticktick

import "context"

type ConnectivityChecker interface {
	CheckConnection(context.Context) error
}
