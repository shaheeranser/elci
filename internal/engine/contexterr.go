package engine

import (
	"context"
	"errors"
)

// ContextError maps a context failure to the interface's typed error classes so
// every adapter reports cancellation and deadline the same way (01 R11). A
// cancelled context is the caller's own doing and is returned unwrapped; a
// deadline becomes ErrTimeout with the stage named. Anything else is returned
// unchanged. Adapters call this at each blocking boundary before inspecting
// their own transport errors.
func ContextError(ctx context.Context, stage string) error {
	err := ctx.Err()
	if err == nil {
		return nil
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return NewError(stage, ErrTimeout, err)
	}
	return err
}
