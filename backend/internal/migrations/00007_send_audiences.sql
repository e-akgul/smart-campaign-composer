-- +goose Up
-- The audience of a send, frozen when the send is accepted (Y5, R14a, D24):
-- per approved channel the reachable people, one per address, with the
-- address of that moment. The worker's expansion creates the messages from
-- this list and never runs the audience rule again; consent and contact are
-- checked again before each message goes out (R6c).
CREATE TABLE send_audiences (
    campaign_id uuid NOT NULL REFERENCES campaigns (id),
    channel     text NOT NULL CHECK (channel IN ('sms', 'email')),
    user_ids    bigint[] NOT NULL,
    addresses   text[] NOT NULL CHECK (cardinality(addresses) = cardinality(user_ids)),
    created_at  timestamptz NOT NULL DEFAULT clock.app_now(),
    PRIMARY KEY (campaign_id, channel)
);

-- Append-only for the application, like the other records (D16).
GRANT SELECT, INSERT ON send_audiences TO scc_app;
