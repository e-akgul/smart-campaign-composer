// Package dispatch is the message queue and its state machine (D1, D8): it
// freezes the audience of a send, queues its messages, leases them to the
// worker, prepares them, takes rate limit slots, sends them to the provider
// and records the result. It is the only package that writes message
// statuses.
package dispatch

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"scc/internal/segment"
)

// Freeze records the audience of a send on one channel inside the send
// transaction (Y5, R14a, D24): the reachable people of the rule at asOf, the
// condition the counts use, one per address (the lowest user id of the
// people sharing it, Y8), with the address of that moment. It returns how
// many there are. The messages are created from this list later (Enqueue);
// the rule is not run again.
func Freeze(ctx context.Context, tx pgx.Tx, campaignID string, ch segment.Channel, r segment.Rule, asOf time.Time) (int, error) {
	b := &segment.Builder{}
	cid, name := b.Arg(campaignID), b.Arg(ch.Name)
	where := segment.Where(b, r, asOf)
	var n int
	err := tx.QueryRow(ctx, `INSERT INTO send_audiences (campaign_id, channel, user_ids, addresses)
		SELECT `+cid+`::uuid, `+name+`::text, coalesce(array_agg(x.id ORDER BY x.id), '{}'),
		       coalesce(array_agg(x.address ORDER BY x.id), '{}')
		FROM (SELECT DISTINCT ON (`+ch.Address+`) u.id, `+ch.Address+` AS address
		      FROM users u
		      WHERE `+where+` AND `+ch.Reachable()+`
		      ORDER BY `+ch.Address+`, u.id) x
		RETURNING cardinality(user_ids)`, b.Args()...).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("freeze %s audience: %w", ch.Name, err)
	}
	return n, nil
}

// Enqueue creates the messages of a frozen audience (R4c, D3, D24) inside
// the worker's expansion transaction: one per person of the list, at the
// address of the send, with the personal values of now and message_id() as
// the id and the provider's idempotency key. A repeated expansion creates
// nothing twice. Consent and contact are checked again before sending
// (Prepare, R6c). Each message records its text set (D30): the English set
// for an English speaker when the campaign writes for English and the
// approved content has it, the Turkish one otherwise; with an A/B test,
// the B set of that language for the people whose md5 bucket is 1, the
// same on every channel. campaign.variantFor makes the same choice for the
// preview. It returns the number of messages
// created.
func Enqueue(ctx context.Context, tx pgx.Tx, campaignID, contentVersionID, channel string, at time.Time) (int, error) {
	tag, err := tx.Exec(ctx, `INSERT INTO messages
		(id, campaign_id, user_id, channel, address_norm, content_version_id, vars, status, next_attempt_at,
		 created_at, updated_at, variant)
		SELECT message_id($1::uuid, $2::text, a.id), $1::uuid, a.id, $2::text, a.address, $3::uuid,
		       jsonb_build_object('first_name', u.first_name, 'last_name', u.last_name, 'city', coalesce(ct.display, '')),
		       $4, $5::timestamptz, $5::timestamptz, $5::timestamptz,
		       l.lang || CASE WHEN c.ab_test AND cv.variants ? (l.lang || '_b')
		                 AND get_byte(decode(md5($1::uuid::text || ':' || a.id::text), 'hex'), 0) % 2 = 1 THEN '_b' ELSE '' END
		FROM send_audiences s
		CROSS JOIN LATERAL unnest(s.user_ids, s.addresses) AS a(id, address)
		JOIN users u ON u.id = a.id
		JOIN campaigns c ON c.id = s.campaign_id
		JOIN content_versions cv ON cv.id = $3::uuid
		CROSS JOIN LATERAL (SELECT CASE WHEN u.language = 'en' AND 'en' = ANY (c.content_languages) AND cv.variants ? 'en'
		                               THEN 'en' ELSE 'tr' END AS lang) l
		LEFT JOIN cities ct ON ct.code = u.city_code
		WHERE s.campaign_id = $1::uuid AND s.channel = $2::text
		ON CONFLICT DO NOTHING`, campaignID, channel, contentVersionID, string(Pending), at)
	if err != nil {
		return 0, fmt.Errorf("queue %s messages: %w", channel, err)
	}
	return int(tag.RowsAffected()), nil
}
