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
