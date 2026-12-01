-- +goose Up
-- Scheduled send (D28): an approved campaign planned for a later moment.
-- The plan lives here, so it survives restarts; the worker starts a due plan
-- with the audience of that moment. send_at stays after the start (the
-- delay is send_started_at - send_at); a cancel clears it. schedule_failure
-- says why a plan returned to approved instead of starting.
ALTER TABLE campaigns DROP CONSTRAINT campaigns_status_check;
ALTER TABLE campaigns ADD CONSTRAINT campaigns_status_check
    CHECK (status IN ('draft', 'approved', 'scheduled', 'sending', 'completed', 'completed_with_failures'));
ALTER TABLE campaigns
    ADD COLUMN send_at timestamptz,
    ADD COLUMN schedule_estimate jsonb,
    ADD COLUMN schedule_failure text CHECK (schedule_failure IN ('audience_empty')),
    ADD CONSTRAINT campaigns_scheduled_has_send_at CHECK (status <> 'scheduled' OR send_at IS NOT NULL);
CREATE INDEX campaigns_due_idx ON campaigns (send_at) WHERE status = 'scheduled';
