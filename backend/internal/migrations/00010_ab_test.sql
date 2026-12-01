-- +goose Up
-- D30, R53: an A/B test writes a second text set per language; the
-- expansion splits each language's recipients in two by a hash of the
-- campaign and the person (messages.variant: tr_b, en_b).

ALTER TABLE campaigns ADD COLUMN ab_test boolean NOT NULL DEFAULT false;
