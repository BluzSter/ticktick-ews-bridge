package ews

import "context"

type ConnectivityChecker interface {
	CheckConnection(context.Context) error
}
