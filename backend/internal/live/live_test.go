package live_test

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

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
