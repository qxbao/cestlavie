-- +goose Up
-- The Cohort Chronicle (roadmap proposal 2026-11-29): an account may keep its closed Souls out of the anonymous
-- statistics other players see for their birthplace and decade. Counted by default.
ALTER TABLE souls ADD COLUMN cohort_private boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE souls DROP COLUMN cohort_private;
