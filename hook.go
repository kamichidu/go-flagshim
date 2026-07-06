package flagshim

import "context"

// PreHook is an optional interface that commands can implement to execute logic before Run.
// PreRun can return a modified context.
type PreHook interface {
	PreRun(ctx context.Context, args []string) (context.Context, error)
}

// PostHook is an optional interface that commands can implement to execute logic after Run.
type PostHook interface {
	PostRun(ctx context.Context, args []string) error
}
