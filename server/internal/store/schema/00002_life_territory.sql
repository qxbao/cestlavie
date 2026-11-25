-- +goose Up
-- The Territory a Life was born in (resolved by the engine); with seed + birth_year it rebuilds
-- the Life exactly. Empty only for Lives created before world data existed.
ALTER TABLE lives ADD COLUMN territory text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE lives DROP COLUMN territory;
