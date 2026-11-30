package policy_test

import (
	"regexp"
	"testing"
)

var metricName = regexp.MustCompile(`"(scc_[a-z_]+)"`)

// R22, D25: every series the code registers is listed in docs/api.md.
func TestMetricsAreDocumented(t *testing.T) {
	code := readFile(t, "backend/internal/metrics/metrics.go")
	doc := readFile(t, "docs/api.md")
	names := metricName.FindAllStringSubmatch(code, -1)
	if len(names) < 15 {
		t.Fatalf("found only %d series in metrics.go", len(names))
	}
	for _, m := range names {
		if !regexp.MustCompile("`" + m[1] + "`").MatchString(doc) {
			t.Errorf("%s is not documented in docs/api.md", m[1])
		}
	}
}
