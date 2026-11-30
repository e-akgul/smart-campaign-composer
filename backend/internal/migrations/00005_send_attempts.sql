-- +goose Up
-- Every provider request of the worker, written in the statement that records
-- the message's result (D24): the attempt history of a message (R17d), the
-- dashboard's request rate (R20a) and the cross-check with the provider log.
CREATE TABLE send_attempts (
    message_id    uuid NOT NULL REFERENCES messages (id),
    attempt       smallint NOT NULL CHECK (attempt BETWEEN 1 AND 6),
    campaign_id   uuid NOT NULL REFERENCES campaigns (id),
    channel       text NOT NULL CHECK (channel IN ('sms', 'email')),
    started_at    timestamptz NOT NULL,
    latency_ms    integer NOT NULL CHECK (latency_ms >= 0),
    http_status   smallint,
    outcome       text NOT NULL CHECK (outcome IN ('accepted', 'replayed', 'retryable', 'ambiguous',
                                                   'rejected', 'payload_mismatch')),
    provider_code text CHECK (char_length(provider_code) <= 40),
    created_at    timestamptz NOT NULL DEFAULT clock.app_now(),
    PRIMARY KEY (message_id, attempt)
);
CREATE INDEX send_attempts_campaign_idx ON send_attempts (campaign_id, started_at);
CREATE INDEX send_attempts_channel_idx ON send_attempts (channel, started_at);

-- Append-only for the application, like the other records (D16).
GRANT SELECT, INSERT ON send_attempts TO scc_app;
