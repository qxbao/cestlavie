-- +goose Up
-- The Chronicle stores the year. Also keep the Life's status to distinguish a pending card
-- or death from the start of the same year.
ALTER TABLE life_shares ADD COLUMN life_status text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE life_shares DROP COLUMN life_status;
