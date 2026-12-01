package campaign

import (
	"context"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"scc/internal/ids"
	"scc/internal/jsonx"
	"scc/internal/llm"
	"scc/internal/testdb"
)

// R32: an attempt is recorded whatever the model wrote. Postgres text and
// jsonb cannot hold U+0000; a raw output or an issue carrying it is stored
// with U+FFFD instead of failing the record (and the request with a 500).
func TestLLMCallRowsNeverFailOnNUL(t *testing.T) {
	d := testdb.New(t)
	ctx := context.Background()
	id := ids.New()
	if err := pgx.BeginFunc(ctx, d.App, func(tx pgx.Tx) error {
		_, err := insert(ctx, tx, id, "İstanbul'daki kullanıcılar", []string{"sms"}, nil, nil, false)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	a := llm.Attempt{
		ID: ids.New(), RunID: ids.New(), Step: "segment", Number: 1, Kind: llm.KindInitial,
		Provider: "mock", PromptVersion: llm.PromptSegmentV1, Model: "claude-opus-5-5", Effort: "low",
		Outcome: llm.OutcomeInvalid, RawOutput: "{\"a\":\"x\x00y\"}", StopReason: "end\x00turn",
		Issues: []jsonx.Issue{{Path: "/a\x00", Code: jsonx.CodeInvalidJSON,
			Params: map[string]any{"value": "x\x00y", "list": []any{"\x00"}, "names": []string{"a\x00"}}}},
	}
	if err := insertLLMCall(ctx, d.App, id, a); err != nil {
		t.Fatalf("insert: %v", err)
	}
	var raw, stop, issues string
	if err := d.App.QueryRow(ctx, `SELECT raw_output, stop_reason, validation_errors::text FROM llm_calls WHERE id = $1`, a.ID).
		Scan(&raw, &stop, &issues); err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{raw, stop, issues} {
		if strings.ContainsRune(s, 0) || strings.Contains(s, `\u0000`) || !strings.ContainsRune(s, '�') {
			t.Errorf("stored %q: NUL not replaced", s)
		}
	}
}

// R32, closing review of phase 4: a raw output already at the 64 KiB limit
// that carries NULs grows when each NUL becomes U+FFFD (1 byte to 3); it is
// cut again so the record still fits the column's limit.
func TestLLMCallRawOutputFitsAfterNULReplacement(t *testing.T) {
	d := testdb.New(t)
	ctx := context.Background()
	id := ids.New()
	if err := pgx.BeginFunc(ctx, d.App, func(tx pgx.Tx) error {
		_, err := insert(ctx, tx, id, "İstanbul'daki kullanıcılar", []string{"sms"}, nil, nil, false)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	raw := strings.Repeat("a\x00", llm.MaxRawOutput/2)
	a := llm.Attempt{
		ID: ids.New(), RunID: ids.New(), Step: "segment", Number: 1, Kind: llm.KindInitial,
		Provider: "mock", PromptVersion: llm.PromptSegmentV1, Model: "claude-opus-5-5", Effort: "low",
		Outcome: llm.OutcomeInvalid, RawOutput: raw,
	}
	if err := insertLLMCall(ctx, d.App, id, a); err != nil {
		t.Fatalf("insert: %v", err)
	}
	var n int
	if err := d.App.QueryRow(ctx, `SELECT octet_length(raw_output) FROM llm_calls WHERE id = $1`, a.ID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n > llm.MaxRawOutput || n < llm.MaxRawOutput-4 {
		t.Fatalf("stored %d bytes, limit %d", n, llm.MaxRawOutput)
	}
}
