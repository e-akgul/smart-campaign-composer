package testkit

import (
	"context"
	_ "embed" // the send-check query
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// SendCheckSQL is the send-check query, shared with scripts/send-check.sh.
//
//go:embed send_check.sql
var SendCheckSQL string

// ChannelCheck is one channel's line of the send-check.
type ChannelCheck struct {
	Channel                          string
	Status                           string
	Total, Sent, Accepted            int
	DuplicateAddresses, DoubleAccept int
	Requests, Attempts               int
	RateLimited, Fault429, Peak      int
	// SentPeak is Peak over our side: requests by the moment they left the
	// worker, in any 1 s window.
	SentPeak int
}

// SendCheck runs the send-check of a campaign as the admin role.
func SendCheck(t testing.TB, admin *pgxpool.Pool, campaignID string) []ChannelCheck {
	t.Helper()
	ctx := context.Background()
	conn, err := admin.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Release()
	if _, err := conn.Exec(ctx, "SELECT set_config('scc.check_campaign', $1, false)", campaignID); err != nil {
		t.Fatal(err)
	}
	rows, err := conn.Query(ctx, SendCheckSQL)
	if err != nil {
		t.Fatalf("send-check: %v", err)
	}
	defer rows.Close()
	var out []ChannelCheck
	for rows.Next() {
		var c ChannelCheck
		if err := rows.Scan(&c.Channel, &c.Status, &c.Total, &c.Sent, &c.Accepted, &c.DuplicateAddresses,
			&c.DoubleAccept, &c.Requests, &c.Attempts, &c.RateLimited, &c.Fault429, &c.Peak, &c.SentPeak); err != nil {
			t.Fatal(err)
		}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}
