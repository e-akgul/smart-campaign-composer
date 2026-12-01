-- +goose Up
-- D30, R54: content per user language. A campaign names the languages it
-- writes for (Turkish always); a content version holds, beside its own
-- Turkish texts, the other text sets; a message records the set it got.

ALTER TABLE campaigns ADD COLUMN content_languages text[] NOT NULL DEFAULT '{tr}'
    CONSTRAINT campaigns_content_languages_check
    CHECK (content_languages IN ('{tr}'::text[], '{tr,en}'::text[]));

ALTER TABLE content_versions ADD COLUMN variants jsonb NOT NULL DEFAULT '{}'
    CONSTRAINT content_versions_variants_check
    CHECK (jsonb_typeof(variants) = 'object' AND variants - 'tr_b' - 'en' - 'en_b' = '{}'::jsonb
        -- every set has its three texts
        AND (NOT variants ? 'tr_b' OR (variants -> 'tr_b') ?& ARRAY['sms_text', 'email_subject', 'email_body']) AND (NOT variants ? 'en' OR (variants -> 'en') ?& ARRAY['sms_text', 'email_subject', 'email_body']) AND (NOT variants ? 'en_b' OR (variants -> 'en_b') ?& ARRAY['sms_text', 'email_subject', 'email_body']));

ALTER TABLE messages ADD COLUMN variant text NOT NULL DEFAULT 'tr'
    CONSTRAINT messages_variant_check
    CHECK (variant IN ('tr', 'tr_b', 'en', 'en_b'));
