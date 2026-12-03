// Package ctxhelper provides helpers for working with contexts.
package ctxhelper

import "context"

// Merge returns a copy of ctx that is also canceled when other is done.
// Values and the deadline come from ctx. Call the returned cancel func to release its resources.
func Merge(ctx context.Context, other context.Context) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(ctx)
	stop := context.AfterFunc(other, cancel)
	return ctx, func() {
		stop()
		cancel()
	}
}
