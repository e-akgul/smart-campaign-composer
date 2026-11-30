package migrations_test

import (
	"context"
	"testing"

	"scc/internal/dbadmin"
	"scc/internal/migrations"
	"scc/internal/testdb"
)

func TestApplyOnEmptyDatabaseThenNoOp(t *testing.T) {
	d := testdb.Empty(t)
	ctx := context.Background()
	if err := dbadmin.ApplyDatabaseGrants(ctx, d.Admin, d.Name); err != nil {
		t.Fatal(err)
	}

	applied, err := migrations.Apply(ctx, d.AdminInfo)
	if err != nil {
		t.Fatal(err)
	}
	if len(applied) == 0 {
		t.Fatal("no migrations applied on an empty database")
	}
	again, err := migrations.Apply(ctx, d.AdminInfo)
	if err != nil {
		t.Fatal(err)
	}
	if len(again) != 0 {
		t.Fatalf("second run applied %v, want nothing", again)
	}
}

func TestDigestIsStable(t *testing.T) {
	a, err := migrations.Digest()
	if err != nil {
		t.Fatal(err)
	}
	b, _ := migrations.Digest()
	if a != b || len(a) != 64 {
		t.Fatalf("digest %q / %q", a, b)
	}
}

// D24: 00006 marks the campaigns that were sending or done before it as
// expanded, because the send itself had written their messages; a draft
// stays unexpanded, and the constraint holds from then on.
func TestExpansionBackfill(t *testing.T) {
	d := testdb.Empty(t)
	ctx := context.Background()
	if err := dbadmin.ApplyDatabaseGrants(ctx, d.Admin, d.Name); err != nil {
		t.Fatal(err)
	}
	if _, err := migrations.ApplyTo(ctx, d.AdminInfo, 5); err != nil {
		t.Fatal(err)
	}
	tx, err := d.Admin.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	// A draft, a sending and a completed campaign, the last two with the
	// versions their approval points at.
	for _, c := range []struct{ id, status string }{
		{"10000000-0000-4000-8000-000000000001", "draft"},
		{"10000000-0000-4000-8000-000000000002", "sending"},
		{"10000000-0000-4000-8000-000000000003", "completed"},
	} {
		if _, err := tx.Exec(ctx, `INSERT INTO campaigns (id, brief, channels, status, version) VALUES ($1, 'Bir deneme brief metni.', '{sms}', 'draft', 1)`, c.id); err != nil {
			t.Fatal(err)
		}
		if c.status == "draft" {
			continue
		}
		seg, cv := "20"+c.id[2:], "30"+c.id[2:]
		if _, err := tx.Exec(ctx, `INSERT INTO segment_versions (id, campaign_id, seq, rule, source, counts, warnings)
			VALUES ($1, $2, 1, '{"schema_version":"segment.v1","status":"ok","conditions":[{"field":"city","op":"in","values":["istanbul"]}]}', 'human', '{}', '[]')`, seg, c.id); err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO content_versions (id, campaign_id, seq, sms_text, email_subject, email_body, source, warnings, digest)
			VALUES ($1, $2, 1, 'Merhaba', 'Konu', 'Gövde', 'human', '[]', repeat('a', 64))`, cv, c.id); err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(ctx, `UPDATE campaigns SET status = $2, segment_version_id = $3, content_version_id = $4,
			approved_version = 1, approved_segment_version_id = $3, approved_content_version_id = $4, approved_channels = '{sms}',
			approved_sms_footer = '', approved_digest = repeat('b', 64), accepted_warnings = '[]', approved_by = 'demo-operator',
			approved_at = clock.app_now(), send_started_at = clock.app_now() - interval '1 hour',
			completed_at = CASE WHEN $2 = 'completed' THEN clock.app_now() END WHERE id = $1`, c.id, c.status, seg, cv); err != nil {
			t.Fatal(err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := migrations.Apply(ctx, d.AdminInfo); err != nil {
		t.Fatal(err)
	}
	var backfilled, draft int
	if err := d.Admin.QueryRow(ctx, `SELECT count(*) FILTER (WHERE status <> 'draft' AND expanded_at = send_started_at),
		count(*) FILTER (WHERE status = 'draft' AND expanded_at IS NULL) FROM campaigns`).Scan(&backfilled, &draft); err != nil {
		t.Fatal(err)
	}
	if backfilled != 2 || draft != 1 {
		t.Fatalf("backfilled %d of 2, draft left alone %d of 1", backfilled, draft)
	}
	if _, err := d.Admin.Exec(ctx, `UPDATE campaigns SET expanded_at = NULL WHERE status = 'completed'`); err == nil {
		t.Fatal("a completed campaign without expanded_at was accepted")
	}
}
