-- +goose Up
-- The daily Fate Lot (roadmap proposal 2026-11-29): a Soul started from the lot of a day keeps that day (UTC,
-- YYYY-MM-DD), so its epitaph can name the lot. NULL for every other Soul.
ALTER TABLE lives ADD COLUMN lot_day text;

-- +goose Down
ALTER TABLE lives DROP COLUMN lot_day;
