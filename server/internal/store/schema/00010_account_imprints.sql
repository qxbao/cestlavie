-- +goose Up
-- The Imprint Book (ADR 0022): every Imprint an account's Souls have received, so the book shows them in full and a
-- new Soul may start with one of them.
CREATE TABLE account_imprints (
    account_id uuid NOT NULL REFERENCES souls (id),
    imprint_id text NOT NULL,
    first_seen timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (account_id, imprint_id)
);

-- +goose Down
DROP TABLE account_imprints;
