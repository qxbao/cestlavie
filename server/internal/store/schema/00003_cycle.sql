-- +goose Up
-- A Soul closed by Dissolution or Abiding enters the Chronicle: the record of each of its Lives, frozen when
-- it closed. Open Souls keep an empty list. Status gains the value 'abided' (text, no constraint to change).
ALTER TABLE lives ADD COLUMN chronicle jsonb NOT NULL DEFAULT '[]';
ALTER TABLE lives ADD COLUMN closed_at timestamptz;

-- +goose Down
ALTER TABLE lives DROP COLUMN closed_at;
ALTER TABLE lives DROP COLUMN chronicle;
