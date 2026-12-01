package campaign

import (
	"runtime/debug"
	"sync/atomic"

	"scc/internal/logx"
)

// testHook is called with the stage and the campaign id once the expansion
// ("expand") or the start of a plan ("start") has picked a campaign; only
// tests set it (export_test.go).
var testHook atomic.Pointer[func(stage, id string)]

func hook(stage, id string) {
	if h := testHook.Load(); h != nil {
		(*h)(stage, id)
	}
}

// PanicError is a panic in the work on one campaign, returned as that
// campaign's error: it is held back like any failing campaign and the
// others go on (review A #1). Stack is the goroutine's stack at the panic.
type PanicError struct {
	Value any
	Stack []byte
}

func (e *PanicError) Error() string { return "panic: " + logx.PanicValue(e.Value) }

// recovered turns a panic into *err; deferred by the work on one campaign.
func recovered(err *error) {
	if r := recover(); r != nil {
		*err = &PanicError{Value: r, Stack: debug.Stack()}
	}
}
