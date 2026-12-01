package scrub

import "testing"

// Faz 6 close: every rule has a hint, so a rule added later does not quietly
// run its pattern on every line of a large session export.
func TestEveryRuleHasAHint(t *testing.T) {
	for _, r := range rules {
		if hints[r.name] == nil {
			t.Errorf("rule %s has no hint", r.name)
		}
	}
	if len(hints) != len(rules) {
		t.Errorf("%d hints for %d rules", len(hints), len(rules))
	}
}
