-- The mock provider's own records (D3, R18). Only scc_mock can touch them; the
-- application roles cannot read or write this schema.

-- +goose Up
CREATE TABLE mock_provider.reservations (
    key                 text PRIMARY KEY CHECK (char_length(key) BETWEEN 1 AND 128),
    channel             text NOT NULL CHECK (channel IN ('sms', 'email')),
    payload_hash        bytea NOT NULL CHECK (octet_length(payload_hash) = 32),
    reservation_token   uuid NOT NULL,
    status              text NOT NULL CHECK (status IN ('processing', 'accepted')),
    reserved_at         timestamptz NOT NULL,
    to_address          text NOT NULL,
    payload             jsonb NOT NULL,
    provider_message_id text,
    accepted_at         timestamptz,
    CHECK ((status = 'accepted') = (accepted_at IS NOT NULL AND provider_message_id IS NOT NULL))
);
CREATE INDEX reservations_accepted_idx ON mock_provider.reservations (channel, accepted_at) WHERE status = 'accepted';

-- Every request, for the attempt counter, the per-second histogram and the
-- rate cross-check (R15a, R18e).
CREATE TABLE mock_provider.request_log (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    key         text NOT NULL,
    channel     text NOT NULL CHECK (channel IN ('sms', 'email')),
    attempt     integer NOT NULL CHECK (attempt > 0),
    received_at timestamptz NOT NULL DEFAULT clock.app_now(),
    outcome     text NOT NULL CHECK (outcome IN ('accepted', 'replayed', 'in_progress', 'payload_mismatch',
                                                 'invalid_recipient', 'bad_request', 'fault_5xx', 'fault_429',
                                                 'rate_limited', 'timeout_after_accept', 'late_accept_rejected'))
);
CREATE INDEX request_log_channel_idx ON mock_provider.request_log (channel, received_at);
CREATE INDEX request_log_key_idx ON mock_provider.request_log (key);

GRANT SELECT, INSERT, UPDATE ON mock_provider.reservations TO scc_mock;
GRANT SELECT, INSERT ON mock_provider.request_log TO scc_mock;
GRANT USAGE ON SEQUENCE mock_provider.request_log_id_seq TO scc_mock;
