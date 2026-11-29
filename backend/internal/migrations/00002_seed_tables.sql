-- Seed tables (D11). The application can read them but never modify them.

-- +goose Up
CREATE TABLE cities (
    code    text PRIMARY KEY,
    display text NOT NULL,
    aliases text[] NOT NULL DEFAULT '{}'
);

-- Normalized columns are NULL when the raw value is invalid. A NULL consent
-- means "unknown" and is treated as "no" (R6e).
CREATE TABLE users (
    id            bigint PRIMARY KEY,
    first_name    text NOT NULL,
    last_name     text NOT NULL,
    email         text,
    email_norm    text,
    phone_raw     text,
    phone_e164    text,
    city_code     text REFERENCES cities (code),
    language      text NOT NULL CHECK (language IN ('tr', 'en')),
    sms_consent   boolean,
    email_consent boolean,
    created_at    timestamptz NOT NULL
);
CREATE INDEX users_city_code_idx ON users (city_code);

CREATE TABLE user_events (
    id          bigint PRIMARY KEY,
    user_id     bigint NOT NULL REFERENCES users (id),
    type        text NOT NULL CHECK (type IN ('cart_add', 'purchase')),
    occurred_at timestamptz NOT NULL
);
CREATE INDEX user_events_user_type_time_idx ON user_events (user_id, type, occurred_at);

-- Single row (id = 1): which dataset is loaded and the anchor that every
-- relative timestamp is measured from.
CREATE TABLE seed_meta (
    id         smallint PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    version    integer NOT NULL,
    seed       bigint NOT NULL,
    user_count integer NOT NULL,
    anchor_at  timestamptz NOT NULL,
    loaded_at  timestamptz NOT NULL
);

GRANT SELECT ON cities, users, user_events, seed_meta TO scc_app;
