-- +goose Up
-- The send answers once the campaign is sending and its audience is counted;
-- the worker creates the messages afterwards (R14a, D24). expanded_at marks
-- the campaigns whose messages exist: the worker expands those without it,
-- and the finalizer completes only expanded campaigns. Campaigns already
-- sending or done had their messages created by the send itself.
ALTER TABLE campaigns ADD COLUMN expanded_at timestamptz;
UPDATE campaigns SET expanded_at = send_started_at
WHERE status IN ('sending', 'completed', 'completed_with_failures');
ALTER TABLE campaigns
    ADD CONSTRAINT campaigns_expanded_check CHECK (
        (expanded_at IS NULL OR status IN ('sending', 'completed', 'completed_with_failures'))
        AND (status NOT IN ('completed', 'completed_with_failures') OR expanded_at IS NOT NULL));
CREATE INDEX campaigns_unexpanded_idx ON campaigns (send_started_at) WHERE status = 'sending' AND expanded_at IS NULL;
