package core

import "context"

// Module is a Heimdall subsystem that can be started and stopped with the core.
type Module interface {
	Name() string
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
}
