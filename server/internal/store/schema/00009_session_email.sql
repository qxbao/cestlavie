-- +goose Up
-- The address the provider gave at sign-in, shown in the account menu; empty when the provider gave none.
ALTER TABLE account_sessions ADD COLUMN email text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE account_sessions DROP COLUMN email;
