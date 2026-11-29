package idem_test

import (
	"context"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"scc/internal/db"
	"scc/internal/idem"
	"scc/internal/testdb"
)

func run(t *testing.T, pool *pgxpool.Pool, key string, body []byte, effect func(pgx.Tx) error) (idem.Outcome, *idem.Stored) {
	t.Helper()
	o, st, err := runE(pool, key, body, effect)
	if err != nil {
		t.Fatal(err)
	}
	return o, st
}

func runE(pool *pgxpool.Pool, key string, body []byte, effect func(pgx.Tx) error) (idem.Outcome, *idem.Stored, error) {
	ctx := context.Background()
	var (
		outcome idem.Outcome
		stored  *idem.Stored
	)
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		var err error
		hash := idem.Hash("test", body)
		outcome, stored, err = idem.Begin(ctx, tx, "test", key, hash)
		if err != nil || outcome != idem.Fresh {
			return err
		}
		if err := effect(tx); err != nil {
			return err
		}
		return idem.Complete(ctx, tx, "test", key, idem.Stored{Status: 201, Headers: map[string]string{"Location": "/x"}, Body: []byte(`{"ok":1}`)})
	})
	return outcome, stored, err
}

// R33a, S1: the same key and body give the same response and one effect; the
// same key with another body is rejected.
func TestReplayAndMismatch(t *testing.T) {
	d := testdb.New(t)
	effects := 0
	effect := func(pgx.Tx) error { effects++; return nil }
	if o, _ := run(t, d.App, "key-00000001", []byte(`{"a":1}`), effect); o != idem.Fresh {
		t.Fatalf("first: %v", o)
	}
	o, st := run(t, d.App, "key-00000001", []byte(`{"a":1}`), effect)
	if o != idem.Replay || st.Status != 201 || st.Headers["Location"] != "/x" || string(st.Body) != `{"ok":1}` {
		t.Fatalf("replay: %v %+v", o, st)
	}
	if o, _ := run(t, d.App, "key-00000001", []byte(`{"a":2}`), effect); o != idem.Mismatch {
		t.Fatalf("mismatch: %v", o)
	}
	if effects != 1 {
		t.Fatalf("effects = %d, want 1", effects)
	}
}

// D13: a concurrent duplicate waits for the first transaction and replays
// its response; exactly one effect happens (run with -race).
func TestConcurrentDuplicatesProduceOneEffect(t *testing.T) {
	d := testdb.New(t)
	pool, err := db.NewPool(context.Background(), d.AppInfo, 12)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	var (
		mu       sync.Mutex
		effects  int
		outcomes = map[idem.Outcome]int{}
		wg       sync.WaitGroup
	)
	for range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			o, _, err := runE(pool, "key-concurrent", []byte(`{"same":true}`), func(tx pgx.Tx) error {
				mu.Lock()
				effects++
				mu.Unlock()
				return nil
			})
			if err != nil {
				t.Error(err)
				return
			}
			mu.Lock()
			outcomes[o]++
			mu.Unlock()
		}()
	}
	wg.Wait()
	if effects != 1 || outcomes[idem.Fresh] != 1 || outcomes[idem.Replay] != 9 {
		t.Fatalf("effects=%d outcomes=%v", effects, outcomes)
	}
}

// A failed effect frees the key: the retry runs the effect again.
func TestRolledBackKeyCanBeRetried(t *testing.T) {
	d := testdb.New(t)
	ctx := context.Background()
	err := pgx.BeginFunc(ctx, d.App, func(tx pgx.Tx) error {
		if _, _, err := idem.Begin(ctx, tx, "test", "key-rollback", idem.Hash("test", nil)); err != nil {
			return err
		}
		return context.Canceled // the effect failed
	})
	if err == nil {
		t.Fatal("expected the transaction to fail")
	}
	if o, _ := run(t, d.App, "key-rollback", nil, func(pgx.Tx) error { return nil }); o != idem.Fresh {
		t.Fatalf("after rollback: %v", o)
	}
}
