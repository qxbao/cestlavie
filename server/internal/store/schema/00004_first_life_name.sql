-- +goose Up
ALTER TABLE lives ADD COLUMN first_life_name text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE lives DROP COLUMN first_life_name;
