package live_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"scc/internal/live"
	"scc/internal/testdb"
)

func newCampaign(t *testing.T, d *testdb.DB, id string) {
	t.Helper()
	_, err := d.App.Exec(context.Background(),
		`INSERT INTO campaigns (id, brief, channels, status, version) VALUES ($1, 'Örnek brief metni', '{sms,email}', 'draft', 1)`, id)
	if err != nil {
		t.Fatal(err)
	}
}

func TestReadAndHub(t *testing.T) {
	d := testdb.New(t)
	ctx := context.Background()
	id := "11111111-2222-4333-8444-555555555555"
	if _, err := live.Read(ctx, d.App, id); err == nil {
		t.Fatal("unknown campaign must be an error")
	}
	newCampaign(t, d, id)
	s, err := live.Read(ctx, d.App, id)
	if err != nil || s.Status != "draft" || s.Totals.Total != 0 || s.Version != 1 {
		t.Fatalf("snapshot %+v, %v", s, err)
	}

	hub := live.NewHub(d.App, 20*time.Millisecond, slog.New(slog.NewTextHandler(io.Discard, nil)))
	ch, cancel := hub.Subscribe(id)
	defer cancel()
	first := <-ch
	if first.Seq != 1 || first.Status != "draft" {
		t.Fatalf("first snapshot %+v", first)
	}
	// Nothing changed: no new snapshot within several poll intervals.
	select {
	case s := <-ch:
		t.Fatalf("unchanged campaign produced snapshot %d", s.Seq)
	case <-time.After(150 * time.Millisecond):
	}
	if _, err := d.App.Exec(ctx, `UPDATE campaigns SET version = 2 WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	select {
	case s := <-ch:
		if s.Seq != 2 || s.Version != 2 {
			t.Fatalf("change snapshot %+v", s)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("no snapshot after a change (R20b: <= 2 s)")
	}
}

// flaky is a database that can be made unreachable.
type flaky struct {
	live.Querier
	down, hang atomic.Bool
}

func (f *flaky) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	if f.down.Load() {
		return nil, errors.New("connection refused")
	}
	if f.hang.Load() { // a database that never answers
		<-ctx.Done()
		return nil, ctx.Err()
	}
	return f.Querier.Query(ctx, sql, args...)
}

// Flow audit, group 3: when the database cannot be read the viewers are told
// the numbers are stale, instead of a "live" dashboard that has stopped; the
// next good read clears it.
func TestAnUnreadableDatabaseMarksTheSnapshotStale(t *testing.T) {
	d := testdb.New(t)
	id := "11111111-2222-4333-8444-555555555555"
	newCampaign(t, d, id)
	db := &flaky{Querier: d.App}
	hub := live.NewHub(db, 20*time.Millisecond, slog.New(slog.NewTextHandler(io.Discard, nil)))
	ch, cancel := hub.Subscribe(id)
	defer cancel()
	next := func(what string) live.Snapshot {
		t.Helper()
		select {
		case s := <-ch:
			return s
		case <-time.After(2 * time.Second):
			t.Fatalf("no snapshot: %s", what)
		}
		return live.Snapshot{}
	}
	if s := next("first"); s.Stale {
		t.Fatalf("first snapshot stale: %+v", s)
	}
	db.down.Store(true)
	s := next("outage")
	if !s.Stale || s.Status != "draft" || s.Seq != 2 {
		t.Fatalf("outage snapshot %+v", s)
	}
	// Told once, not on every failed poll.
	select {
	case s := <-ch:
		t.Fatalf("a second stale snapshot %d", s.Seq)
	case <-time.After(150 * time.Millisecond):
	}
	db.down.Store(false)
	if s := next("recovery"); s.Stale || s.Seq != 3 {
		t.Fatalf("recovery snapshot %+v", s)
	}
}

// Review C #6: a database that does not answer at all (a network that drops
// packets, a pool with no free connection) is unreadable too: the read is
// given up after a few polls and the viewers are told.
func TestAHangingDatabaseMarksTheSnapshotStale(t *testing.T) {
	d := testdb.New(t)
	id := "11111111-2222-4333-8444-555555555555"
	newCampaign(t, d, id)
	db := &flaky{Querier: d.App}
	hub := live.NewHub(db, 20*time.Millisecond, slog.New(slog.NewTextHandler(io.Discard, nil)))
	ch, cancel := hub.Subscribe(id)
	defer cancel()
	<-ch
	db.hang.Store(true)
	select {
	case s := <-ch:
		if !s.Stale {
			t.Fatalf("snapshot %+v", s)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("a hanging database left the dashboard live")
	}
}
