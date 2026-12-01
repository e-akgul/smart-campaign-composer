package worker

import (
	"context"
	"io"
	"log/slog"
	"sync/atomic"
	"testing"
	"time"
)

// Audit, group 1: a loop body that panics is logged and the loop goes on;
// one bad campaign does not take the whole worker down.
func TestALoopSurvivesAPanic(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	var runs atomic.Int32
	every(ctx, slog.New(slog.NewTextHandler(io.Discard, nil)), "test", 20*time.Millisecond, func() {
		if runs.Add(1) == 1 {
			panic("a broken campaign")
		}
	})
	if runs.Load() < 3 {
		t.Fatalf("the loop stopped after the panic: %d runs", runs.Load())
	}
}
