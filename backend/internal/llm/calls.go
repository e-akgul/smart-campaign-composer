package llm

import (
	"context"
	"sync/atomic"
)

type callsKey struct{}

// WithCallCounter returns a context that counts the model calls the runner
// makes under it. The api's per-client limit (R36g) charges a request only
// when it reached the model: a request refused before any call (a stale
// version, a running generation) gives its turn back.
func WithCallCounter(ctx context.Context) (context.Context, *atomic.Int32) {
	n := new(atomic.Int32)
	return context.WithValue(ctx, callsKey{}, n), n
}

// countCall counts one model call on the context's counter, if it has one.
func countCall(ctx context.Context) {
	if n, ok := ctx.Value(callsKey{}).(*atomic.Int32); ok {
		n.Add(1)
	}
}
