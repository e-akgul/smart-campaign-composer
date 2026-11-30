// Package dispatch is the message queue and its state machine (D1, D8): it
// queues the messages of a send, leases them to the worker, prepares them,
// takes rate limit slots, sends them to the provider and records the
// result. It is the only package that writes message statuses.
package dispatch

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"scc/internal/segment"
)

// Enqueue queues one message per reachable person and address of a channel
// (R4c, Y8, D3) inside the send transaction: the audience condition the
// counts use, the personal values of now, message_id() as the id and the
// provider's idempotency key. Of the people sharing an address, the lowest
// user id gets the message. It returns the number of messages queued.
func Enqueue(ctx context.Context, tx pgx.Tx, campaignID, contentVersionID string, ch segment.Channel, r segment.Rule, asOf time.Time) (int, error) {
	b := &segment.Builder{}
	cid, name, cv, at := b.Arg(campaignID), b.Arg(ch.Name), b.Arg(contentVersionID), b.Arg(asOf)
	where := segment.Where(b, r, asOf)
	// asOf is the send transaction's clock.app_now(); binding it once keeps
	// the clock function out of every row (R14a).
	tag, err := tx.Exec(ctx, `INSERT INTO messages
		(id, campaign_id, user_id, channel, address_norm, content_version_id, vars, status, next_attempt_at,
		 created_at, updated_at)
		SELECT message_id(`+cid+`::uuid, `+name+`::text, x.id), `+cid+`::uuid, x.id, `+name+`::text, x.address,
		       `+cv+`::uuid, x.vars, 'pending', `+at+`::timestamptz, `+at+`::timestamptz, `+at+`::timestamptz
		FROM (SELECT DISTINCT ON (`+ch.Address+`) u.id, `+ch.Address+` AS address,
		             jsonb_build_object('first_name', u.first_name, 'last_name', u.last_name,
		                                'city', coalesce(ct.display, '')) AS vars
		      FROM users u LEFT JOIN cities ct ON ct.code = u.city_code
		      WHERE `+where+` AND `+ch.Reachable()+`
		      ORDER BY `+ch.Address+`, u.id) x
		ON CONFLICT DO NOTHING`, b.Args()...)
	if err != nil {
		return 0, fmt.Errorf("queue %s messages: %w", ch.Name, err)
	}
	return int(tag.RowsAffected()), nil
}
