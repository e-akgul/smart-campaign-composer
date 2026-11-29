package segment_test

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"
	"testing"
	"time"

	"scc/internal/jsonx"
	"scc/internal/segment"
	"scc/internal/testdb"
	"scc/internal/testkit"
)

var testCities = []segment.City{
	{Code: "istanbul", Display: "İstanbul", Aliases: []string{"Istanbul"}},
	{Code: "ankara", Display: "Ankara"},
	{Code: "izmir", Display: "İzmir", Aliases: []string{"Izmir"}},
	{Code: "eskisehir", Display: "Eskişehir", Aliases: []string{"Eskisehir"}},
	{Code: "diyarbakir", Display: "Diyarbakır", Aliases: []string{"Diyarbakir"}},
}

func validator(t *testing.T) *segment.Validator {
	t.Helper()
	v, err := segment.NewValidator(testCities)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// sampleRule is the expected rule of the sample brief (Y2).
const sampleRule = `{"status":"ok","reason":"","conditions":[
	{"field":"city","op":"in","values":["istanbul"]},
	{"field":"cart_add_count","op":"gte","value":1,"window_days":30},
	{"field":"purchase_count","op":"eq","value":0,"window_days":30}],
	"unmapped":[],"channel_hint":"none"}`

func withCondition(cond string) string {
	return `{"status":"ok","reason":"","conditions":[` + cond + `],"unmapped":[],"channel_hint":"none"}`
}

func hasIssue(issues []jsonx.Issue, code, pathPrefix string) bool {
	for _, is := range issues {
		if is.Code == code && strings.HasPrefix(is.Path, pathPrefix) {
			return true
		}
	}
	return false
}

func TestValidRuleIsAccepted(t *testing.T) {
	r, issues := validator(t).Parse([]byte(sampleRule))
	if len(issues) > 0 {
		t.Fatalf("issues: %+v", issues)
	}
	if r.SchemaVersion != segment.SchemaVersion || len(r.Conditions) != 3 || r.Conditions[0].Values[0] != "istanbul" {
		t.Fatalf("rule: %+v", r)
	}
}

// R3a, R3c, R3d, R3f: whitelist, types, ranges, limits, no empty rule, no
// absolute dates; every problem is reported with its path.
func TestInvalidRulesAreRejectedWithPaths(t *testing.T) {
	many := strings.Repeat(`{"field":"language","op":"in","values":["tr"]},`, 21)
	for _, c := range []struct {
		name, doc, code, path string
	}{
		{"unknown field", withCondition(`{"field":"age","op":"gte","value":25,"window_days":1}`), jsonx.CodeNoMatchingShape, "/conditions/0"},
		{"unknown operator", withCondition(`{"field":"city","op":"like","values":["istanbul"]}`), jsonx.CodeNoMatchingShape, "/conditions/0"},
		{"window too long", withCondition(`{"field":"cart_add_count","op":"gte","value":1,"window_days":400}`), jsonx.CodeNoMatchingShape, "/conditions/0"},
		{"window zero", withCondition(`{"field":"cart_add_count","op":"gte","value":1,"window_days":0}`), jsonx.CodeNoMatchingShape, "/conditions/0"},
		{"value as string", withCondition(`{"field":"cart_add_count","op":"gte","value":"1","window_days":30}`), jsonx.CodeNoMatchingShape, "/conditions/0"},
		// R3f: the model does not know today's date; only relative windows exist.
		{"absolute date", withCondition(`{"field":"cart_add_count","op":"gte","value":1,"window_days":30,"since":"2026-11-01"}`), jsonx.CodeNoMatchingShape, "/conditions/0"},
		{"unknown city", withCondition(`{"field":"city","op":"in","values":["Istanbull"]}`), segment.CodeUnknownCity, "/conditions/0/values/0"},
		{"empty values", withCondition(`{"field":"city","op":"in","values":[]}`), jsonx.CodeNoMatchingShape, "/conditions/0"},
		{"too many conditions", `{"status":"ok","reason":"","conditions":[` + strings.TrimSuffix(many, ",") + `],"unmapped":[],"channel_hint":"none"}`, jsonx.CodeOutOfRange, "/conditions"},
		{"unknown top-level field", `{"status":"ok","reason":"","conditions":[],"unmapped":[],"channel_hint":"none","sql":"x"}`, jsonx.CodeUnknownField, ""},
		{"missing field", `{"status":"ok","conditions":[],"unmapped":[],"channel_hint":"none"}`, jsonx.CodeMissingField, ""},
		{"duplicate key", `{"status":"ok","status":"ok","reason":"","conditions":[],"unmapped":[],"channel_hint":"none"}`, jsonx.CodeDuplicateKey, "/status"},
		{"empty rule", `{"status":"ok","reason":"","conditions":[],"unmapped":[],"channel_hint":"none"}`, segment.CodeEmpty, "/conditions"},
		{"always true", withCondition(`{"field":"purchase_count","op":"gte","value":0,"window_days":30}`), segment.CodeAlwaysTrue, "/conditions/0/value"},
		{"duplicate condition", `{"status":"ok","reason":"","conditions":[{"field":"city","op":"in","values":["istanbul"]},{"field":"city","op":"not_in","values":["ankara"]}],"unmapped":[],"channel_hint":"none"}`, segment.CodeDuplicateField, "/conditions/1"},
		{"uninterpretable without reason", `{"status":"uninterpretable","reason":"","conditions":[],"unmapped":[],"channel_hint":"none"}`, segment.CodeReasonMissing, "/reason"},
		{"uninterpretable with conditions", `{"status":"uninterpretable","reason":"Anlaşılmadı.","conditions":[{"field":"city","op":"in","values":["ankara"]}],"unmapped":[],"channel_hint":"none"}`, segment.CodeConflict, "/conditions"},
		{"not json", `{"status":`, jsonx.CodeInvalidJSON, ""},
		{"markdown fence", "```json\n" + sampleRule + "\n```", jsonx.CodeInvalidJSON, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, issues := validator(t).Parse([]byte(c.doc))
			if !hasIssue(issues, c.code, c.path) {
				t.Fatalf("issues %+v, want %s at %s", issues, c.code, c.path)
			}
		})
	}
}

// R31: case and spelling variants map to the canonical code with Turkish
// rules; a near miss is reported, never guessed.
func TestCanonicalization(t *testing.T) {
	for in, want := range map[string]string{
		"İstanbul": "istanbul", "istanbul": "istanbul", "ISTANBUL": "istanbul", "İSTANBUL": "istanbul",
		"Istanbul": "istanbul", " izmir ": "izmir", "IZMIR": "izmir", "Eskişehir": "eskisehir", "DİYARBAKIR": "diyarbakir",
	} {
		r, issues := validator(t).Parse([]byte(withCondition(`{"field":"city","op":"in","values":["` + in + `"]}`)))
		if len(issues) > 0 || r.Conditions[0].Values[0] != want {
			t.Errorf("%q: %+v %+v, want %s", in, r.Conditions, issues, want)
		}
	}
	r, issues := validator(t).Parse([]byte(`{"status":"OK","reason":"","conditions":[{"field":"City","op":"IN","values":["ankara","Ankara"]}],"unmapped":[],"channel_hint":"None"}`))
	if len(issues) > 0 || r.Status != "ok" || r.ChannelHint != "none" || len(r.Conditions[0].Values) != 1 {
		t.Fatalf("enum casing: %+v %+v", r, issues)
	}
}

var placeholder = regexp.MustCompile(`\$\d+`)

// D5, R3b: the compiled SQL holds only registry fragments and placeholders;
// no value byte from the rule appears in it.
func TestCompiledSQLHoldsNoValues(t *testing.T) {
	r, issues := validator(t).Parse([]byte(withCondition(`{"field":"cart_add_count","op":"lte","value":7,"window_days":45}`)))
	if len(issues) > 0 {
		t.Fatal(issues)
	}
	r.Conditions = append(r.Conditions, segment.Condition{Field: "city", Op: "not_in", Values: []string{"'; DROP TABLE users;--"}})
	b := &segment.Builder{}
	sql := segment.Where(b, r, time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC))
	stripped := placeholder.ReplaceAllString(sql, "")
	if strings.ContainsAny(stripped, "0123456789'") || strings.Contains(sql, "DROP") {
		t.Fatalf("value leaked into SQL: %s", sql)
	}
	if !strings.Contains(sql, "$1::timestamptz") || b.Args()[0] != time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC) {
		t.Fatalf("as_of must be a bound parameter: %s %v", sql, b.Args())
	}
	// A rule without time windows binds no clock parameter at all.
	cityOnly := &segment.Builder{}
	if sql := segment.Where(cityOnly, segment.Rule{Conditions: r.Conditions[1:]}, time.Now()); strings.Contains(sql, "timestamptz") || len(cityOnly.Args()) != 1 {
		t.Fatalf("city-only rule: %s %v", sql, cityOnly.Args())
	}
}

func parseSample(t *testing.T) segment.Rule {
	t.Helper()
	r, issues := validator(t).Parse([]byte(sampleRule))
	if len(issues) > 0 {
		t.Fatal(issues)
	}
	return r
}

// R4b: the compiler's count equals the hand-written reference query; R4a:
// every matched user is accounted for; R4d: within 1 s on 5,000 users.
func TestCountMatchesTheReferenceQuery(t *testing.T) {
	d := testdb.Seeded(t)
	start := time.Now()
	c, err := segment.Count(context.Background(), d.App, parseSample(t))
	if err != nil {
		t.Fatal(err)
	}
	if took := time.Since(start); took > time.Second {
		t.Errorf("count took %v (R4d: <= 1 s)", took)
	}
	sms, email := testkit.SampleBriefReach(t, d.App)
	if c.SMS.Reachable != sms || c.Email.Reachable != email {
		t.Fatalf("compiler sms=%d email=%d, reference sms=%d email=%d", c.SMS.Reachable, c.Email.Reachable, sms, email)
	}
	for _, ch := range []segment.ChannelCounts{c.SMS, c.Email} {
		e := ch.Excluded
		if ch.Reachable+e.NoConsent+e.InvalidContact+e.DuplicateAddress != c.Matched {
			t.Errorf("matched %d != reachable %d + excluded %+v", c.Matched, ch.Reachable, e)
		}
	}
	if c.TotalUsers != testdb.SeededUsers {
		t.Errorf("total users %d", c.TotalUsers)
	}
	// The seed's edge cases (fixed ids 1-20) all match the sample brief and
	// cover every exclusion reason.
	if c.SMS.Excluded.NoConsent == 0 || c.SMS.Excluded.InvalidContact == 0 || c.SMS.Excluded.DuplicateAddress == 0 ||
		c.Email.Excluded.DuplicateAddress == 0 {
		t.Errorf("an exclusion bucket is empty: %+v", c)
	}
}

// R3b: a value crafted as SQL stays a literal value even if it bypassed the
// validator; the database is unchanged afterwards.
func TestInjectionValueStaysLiteral(t *testing.T) {
	d := testdb.Seeded(t)
	ctx := context.Background()
	r := segment.Rule{Status: segment.StatusOK, Conditions: []segment.Condition{
		{Field: "city", Op: "in", Values: []string{"'; DROP TABLE users;--", "istanbul') OR 1=1 --"}},
	}}
	c, err := segment.Count(ctx, d.App, r)
	if err != nil {
		t.Fatal(err)
	}
	if c.Matched != 0 {
		t.Fatalf("injection matched %d users", c.Matched)
	}
	var users int
	if err := d.Admin.QueryRow(ctx, "SELECT count(*) FROM users").Scan(&users); err != nil || users != testdb.SeededUsers {
		t.Fatalf("users table changed: %d, %v", users, err)
	}
}

func TestWarnings(t *testing.T) {
	r := parseSample(t)
	r.Unmapped = []string{"25 yaş üstü"}
	w := segment.Warnings(r, segment.Counts{TotalUsers: 100, Matched: 60})
	ids := map[string]bool{}
	for _, x := range w {
		ids[x.ID] = true
	}
	if !ids[segment.WarnUnmapped] || !ids[segment.WarnBroad] {
		t.Fatalf("warnings: %+v", w)
	}
	if w := segment.Warnings(parseSample(t), segment.Counts{TotalUsers: 100, Matched: 50}); len(w) != 0 {
		t.Fatalf("exactly half is not broad: %+v", w)
	}
}

// The schema sent to the model keeps the structure but drops the keywords
// structured outputs reject (D14).
func TestAPISchemaHasNoUnsupportedKeywords(t *testing.T) {
	raw, _ := json.Marshal(segment.APISchema(validator(t).CityCodes()))
	text := string(raw)
	for _, bad := range []string{"maxLength", "maxItems", "minimum", "maximum"} {
		if strings.Contains(text, bad) {
			t.Errorf("API schema contains %s", bad)
		}
	}
	if !strings.Contains(text, `"anyOf"`) || !strings.Contains(text, `"istanbul"`) {
		t.Errorf("API schema lost structure: %s", text)
	}
}
