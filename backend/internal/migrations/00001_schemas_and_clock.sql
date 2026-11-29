-- Schemas, the shared clock and schema-level privileges (D9, D16).
-- The scc_app and scc_mock roles are created by migrate-seed before this runs.

-- +goose Up
REVOKE ALL ON SCHEMA public FROM PUBLIC;
GRANT USAGE ON SCHEMA public TO scc_app;

-- One time source for every scheduling decision. Production skew is 0;
-- tests move time forward by updating the single row.
CREATE SCHEMA clock;
REVOKE ALL ON SCHEMA clock FROM PUBLIC;

CREATE TABLE clock.app_clock (
    id   smallint PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    skew interval NOT NULL DEFAULT interval '0'
);
INSERT INTO clock.app_clock DEFAULT VALUES;

-- STABLE (not VOLATILE) so it can be used in index conditions; COALESCE keeps
-- a deleted clock row from silently turning every comparison into NULL.
-- +goose StatementBegin
CREATE FUNCTION clock.app_now() RETURNS timestamptz
    LANGUAGE sql STABLE PARALLEL SAFE
    AS $$ SELECT pg_catalog.now() + COALESCE((SELECT skew FROM clock.app_clock WHERE id = 1), interval '0') $$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION clock.app_now() FROM PUBLIC;

GRANT USAGE ON SCHEMA clock TO scc_app, scc_mock;
GRANT SELECT ON clock.app_clock TO scc_app, scc_mock;
GRANT EXECUTE ON FUNCTION clock.app_now() TO scc_app, scc_mock;

-- The mock provider's own data lives here; scc_mock gets nothing in public.
CREATE SCHEMA mock_provider;
REVOKE ALL ON SCHEMA mock_provider FROM PUBLIC;
GRANT USAGE ON SCHEMA mock_provider TO scc_mock;
