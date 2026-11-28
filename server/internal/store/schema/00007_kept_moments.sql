-- +goose Up
-- The ledger lines a player starred (Kỷ niệm). They live beside the Soul, never in the action log, so replay
-- does not see them.
ALTER TABLE lives ADD COLUMN moments jsonb NOT NULL DEFAULT '[]';

-- +goose Down
ALTER TABLE lives DROP COLUMN moments;
