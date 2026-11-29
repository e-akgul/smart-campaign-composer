-- Campaigns, immutable versions, the message queue, rate limits, idempotency
-- records and LLM call records (architecture §4, D1–D4, D8, D13, D16).
-- Every time value comes from clock.app_now() (D9). Identifiers are UUIDs
-- generated in Go, except message ids, which the send transaction derives in
-- SQL (UUIDv5 over campaign, channel and recipient; D3).

-- +goose Up
CREATE EXTENSION IF NOT EXISTS "uuid-ossp" WITH SCHEMA public;

-- +goose StatementBegin
CREATE FUNCTION message_id(campaign uuid, channel text, user_id bigint) RETURNS uuid
    LANGUAGE sql IMMUTABLE STRICT PARALLEL SAFE
    AS $$ SELECT public.uuid_generate_v5('6f2c1b7e-3d4a-4f5b-9c8d-7e6f5a4b3c2d'::uuid,
                                         campaign::text || '/' || channel || '/' || user_id::text) $$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION message_id(uuid, text, bigint) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION message_id(uuid, text, bigint) TO scc_app;

CREATE TABLE campaigns (
    id                          uuid PRIMARY KEY,
    brief                       text NOT NULL CHECK (char_length(brief) BETWEEN 10 AND 2000),
    channels                    text[] NOT NULL
                                CHECK (channels IN ('{sms}'::text[], '{email}'::text[], '{sms,email}'::text[])),
    cta_url                     text CHECK (cta_url IS NULL OR (cta_url LIKE 'https://%' AND char_length(cta_url) <= 500)),
    status                      text NOT NULL
                                CHECK (status IN ('draft', 'approved', 'sending', 'completed', 'completed_with_failures')),
    version                     integer NOT NULL CHECK (version > 0),
    segment_version_id          uuid,
    content_version_id          uuid,
    -- Approval record (R13): written by approve, cleared by any edit.
    approved_version            integer,
    approved_segment_version_id uuid,
    approved_content_version_id uuid,
    approved_channels           text[],
    approved_sms_footer         text,
    approved_digest             text CHECK (approved_digest ~ '^[0-9a-f]{64}$'),
    accepted_warnings           jsonb,
    approved_by                 text,
    approved_at                 timestamptz,
    approval_note               text CHECK (char_length(approval_note) <= 500),
    -- Generation lease (R33d): one LLM generation per campaign at a time.
    gen_lease_token             uuid,
    gen_lease_until             timestamptz,
    send_started_at             timestamptz,
    completed_at                timestamptz,
    created_at                  timestamptz NOT NULL DEFAULT clock.app_now(),
    updated_at                  timestamptz NOT NULL DEFAULT clock.app_now(),
    CHECK ((status = 'draft') = (approved_at IS NULL)),
    CHECK (num_nulls(approved_at, approved_version, approved_segment_version_id, approved_content_version_id,
                     approved_channels, approved_sms_footer, approved_digest, accepted_warnings, approved_by) IN (0, 9)),
    CHECK ((gen_lease_token IS NULL) = (gen_lease_until IS NULL)),
    CHECK ((status IN ('sending', 'completed', 'completed_with_failures')) = (send_started_at IS NOT NULL)),
    CHECK ((status IN ('completed', 'completed_with_failures')) = (completed_at IS NOT NULL))
);
CREATE INDEX campaigns_list_idx ON campaigns (created_at DESC, id DESC);
CREATE INDEX campaigns_sending_idx ON campaigns (id) WHERE status = 'sending';

CREATE TABLE llm_calls (
    id                uuid PRIMARY KEY,
    campaign_id       uuid NOT NULL REFERENCES campaigns (id),
    step              text NOT NULL CHECK (step IN ('segment', 'content')),
    run_id            uuid NOT NULL,
    attempt           smallint NOT NULL CHECK (attempt BETWEEN 1 AND 5),
    kind              text NOT NULL CHECK (kind IN ('initial', 'retry', 'repair')),
    provider          text NOT NULL CHECK (provider IN ('mock', 'claude')),
    prompt_version    text NOT NULL,
    model             text NOT NULL,
    served_model      text,
    fallback_used     boolean NOT NULL DEFAULT false,
    effort            text NOT NULL,
    stream            boolean NOT NULL,
    latency_ms        integer NOT NULL CHECK (latency_ms >= 0),
    first_event_ms    integer CHECK (first_event_ms >= 0),
    http_status       smallint,
    input_tokens      integer,
    output_tokens     integer,
    stop_reason       text,
    refusal_category  text,
    outcome           text NOT NULL CHECK (outcome IN ('valid', 'invalid', 'uninterpretable', 'refusal', 'max_tokens',
                                                       'retryable_error', 'timeout', 'rejected', 'canceled')),
    error_code        text,
    validation_errors jsonb,
    raw_output        text CHECK (octet_length(raw_output) <= 65536),
    created_at        timestamptz NOT NULL DEFAULT clock.app_now(),
    UNIQUE (run_id, attempt)
);
CREATE INDEX llm_calls_campaign_idx ON llm_calls (campaign_id, created_at);

CREATE TABLE segment_versions (
    id          uuid PRIMARY KEY,
    campaign_id uuid NOT NULL REFERENCES campaigns (id),
    seq         integer NOT NULL CHECK (seq > 0),
    -- Uninterpretable results never become a version (D5).
    rule        jsonb NOT NULL CHECK (rule ->> 'schema_version' = 'segment.v1' AND rule ->> 'status' = 'ok'
                                      AND jsonb_array_length(rule -> 'conditions') BETWEEN 1 AND 20),
    source      text NOT NULL CHECK (source IN ('llm', 'human')),
    llm_call_id uuid REFERENCES llm_calls (id),
    counts      jsonb NOT NULL,
    warnings    jsonb NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT clock.app_now(),
    UNIQUE (campaign_id, seq),
    UNIQUE (campaign_id, id),
    CHECK ((source = 'llm') = (llm_call_id IS NOT NULL))
);

CREATE TABLE content_versions (
    id            uuid PRIMARY KEY,
    campaign_id   uuid NOT NULL REFERENCES campaigns (id),
    seq           integer NOT NULL CHECK (seq > 0),
    -- 160 and 80 apply to the rendered text and are checked in Go (Y4);
    -- these bounds only stop absurd rows.
    sms_text      text NOT NULL CHECK (char_length(sms_text) BETWEEN 1 AND 1000),
    email_subject text NOT NULL CHECK (char_length(email_subject) BETWEEN 1 AND 500),
    email_body    text NOT NULL CHECK (char_length(email_body) BETWEEN 1 AND 5000),
    source        text NOT NULL CHECK (source IN ('llm', 'human')),
    llm_call_id   uuid REFERENCES llm_calls (id),
    warnings      jsonb NOT NULL,
    digest        text NOT NULL CHECK (digest ~ '^[0-9a-f]{64}$'),
    created_at    timestamptz NOT NULL DEFAULT clock.app_now(),
    UNIQUE (campaign_id, seq),
    UNIQUE (campaign_id, id),
    CHECK ((source = 'llm') = (llm_call_id IS NOT NULL))
);

-- A campaign can only point at its own versions. Deferred, so a CAS update
-- and the version insert can happen in either order inside one transaction.
ALTER TABLE campaigns
    ADD FOREIGN KEY (id, segment_version_id) REFERENCES segment_versions (campaign_id, id) DEFERRABLE INITIALLY DEFERRED,
    ADD FOREIGN KEY (id, content_version_id) REFERENCES content_versions (campaign_id, id) DEFERRABLE INITIALLY DEFERRED,
    ADD FOREIGN KEY (id, approved_segment_version_id) REFERENCES segment_versions (campaign_id, id) DEFERRABLE INITIALLY DEFERRED,
    ADD FOREIGN KEY (id, approved_content_version_id) REFERENCES content_versions (campaign_id, id) DEFERRABLE INITIALLY DEFERRED;

-- The send unit and the queue (D1). The id is message_id() and doubles as the
-- provider Idempotency-Key (D3).
CREATE TABLE messages (
    id                  uuid PRIMARY KEY,
    campaign_id         uuid NOT NULL REFERENCES campaigns (id),
    user_id             bigint NOT NULL REFERENCES users (id),
    channel             text NOT NULL CHECK (channel IN ('sms', 'email')),
    address_norm        text NOT NULL,
    content_version_id  uuid NOT NULL REFERENCES content_versions (id),
    vars                jsonb NOT NULL,
    -- Rendered once and resent byte for byte on every attempt (D3, S21).
    rendered            jsonb CHECK (rendered IS NULL
                                     OR (channel = 'sms' AND rendered ? 'text')
                                     OR (channel = 'email' AND rendered ?& ARRAY['subject', 'body'])),
    status              text NOT NULL CHECK (status IN ('pending', 'in_flight', 'retry', 'sent', 'failed', 'skipped')),
    reason              text,
    next_attempt_at     timestamptz NOT NULL,
    lease_token         uuid,
    attempts            smallint NOT NULL DEFAULT 0 CHECK (attempts BETWEEN 0 AND 6),
    crash_count         smallint NOT NULL DEFAULT 0 CHECK (crash_count BETWEEN 0 AND 5),
    ambiguous           boolean NOT NULL DEFAULT false,
    first_attempt_at    timestamptz,
    provider_message_id text,
    last_error          text CHECK (char_length(last_error) <= 500),
    sent_at             timestamptz,
    created_at          timestamptz NOT NULL DEFAULT clock.app_now(),
    updated_at          timestamptz NOT NULL DEFAULT clock.app_now(),
    UNIQUE (campaign_id, channel, user_id),
    UNIQUE (campaign_id, channel, address_norm),
    CHECK ((status IN ('failed', 'skipped')) = (reason IS NOT NULL)),
    CHECK (status <> 'failed' OR reason IN ('rejected', 'exhausted', 'outcome_unknown', 'render_limit', 'payload_mismatch')),
    CHECK (status <> 'skipped' OR reason IN ('no_consent', 'invalid_contact')),
    CHECK ((status = 'in_flight') = (lease_token IS NOT NULL)),
    CHECK ((status = 'sent') = (sent_at IS NOT NULL AND provider_message_id IS NOT NULL))
);
-- Leasing: due work per channel; app_now() is STABLE, so it can drive the scan.
CREATE INDEX messages_due_idx ON messages (channel, next_attempt_at) WHERE status IN ('pending', 'retry', 'in_flight');
-- Finalizer: is anything left unfinished in this campaign?
CREATE INDEX messages_unfinished_idx ON messages (campaign_id) WHERE status IN ('pending', 'retry', 'in_flight');

-- One GCRA row per channel (D2).
CREATE TABLE rate_limits (
    channel text PRIMARY KEY CHECK (channel IN ('sms', 'email')),
    tat     timestamptz NOT NULL DEFAULT '-infinity'
);
INSERT INTO rate_limits (channel) VALUES ('sms'), ('email');

-- Stored responses of repeated requests (D13). Only 2xx responses are kept;
-- an error rolls the effect back together with the key.
CREATE TABLE idempotency_keys (
    scope            text NOT NULL,
    key              text NOT NULL CHECK (key ~ '^[A-Za-z0-9_-]{8,64}$'),
    request_hash     bytea NOT NULL CHECK (octet_length(request_hash) = 32),
    response_status  smallint CHECK (response_status BETWEEN 200 AND 299),
    response_headers jsonb,
    response_body    bytea,
    created_at       timestamptz NOT NULL DEFAULT clock.app_now(),
    PRIMARY KEY (scope, key),
    CHECK ((response_status IS NULL) = (response_body IS NULL))
);
CREATE INDEX idempotency_keys_created_idx ON idempotency_keys (created_at);

GRANT SELECT, INSERT, UPDATE ON campaigns, messages TO scc_app;
-- Versions and LLM records are append-only (D16).
GRANT SELECT, INSERT ON segment_versions, content_versions, llm_calls TO scc_app;
GRANT SELECT, UPDATE ON rate_limits TO scc_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON idempotency_keys TO scc_app;
