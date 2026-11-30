-- +goose Up
-- Deleting a Soul deletes its share links by life_id; without an index that is a scan of every share.
CREATE INDEX life_shares_life_id_idx ON life_shares (life_id);

-- +goose Down
DROP INDEX life_shares_life_id_idx;
