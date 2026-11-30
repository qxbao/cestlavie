-- +goose Up
-- "What if" branches (roadmap proposal 2026-11-29): a Soul replayed from a turning point of another Soul with another
-- answer keeps the Soul it branched from, so the lists can say so. NULL for every other Soul.
ALTER TABLE lives ADD COLUMN branch_of uuid REFERENCES lives (id) ON DELETE SET NULL;

-- +goose Down
ALTER TABLE lives DROP COLUMN branch_of;
