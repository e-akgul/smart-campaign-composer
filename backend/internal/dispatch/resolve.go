package dispatch

import (
	"context"

	"scc/internal/provider"
)

// Resolve settles a message that is not sent again by asking the provider
// for its key (D4, S28): its attempts ran out after an ambiguous one, it
// crashed too often, or its recipient withdrew after an ambiguous attempt.
// Accepted means sent; no record means skipped(skip) for a withdrawal and
// failed(exhausted) otherwise; still processing, an error or a strange
// answer means failed(outcome_unknown).
func Resolve(ctx context.Context, p *provider.Client, key, skip string) (status Status, reason, providerID string) {
	s := p.Status(ctx, key)
	switch {
	case s.Err == nil && s.State == "accepted":
		return Sent, "", s.ID
	case s.Err == nil && s.State == "not_found" && skip != "":
		return Skipped, skip, ""
	case s.Err == nil && s.State == "not_found":
		return Failed, "exhausted", ""
	}
	return Failed, "outcome_unknown", ""
}
