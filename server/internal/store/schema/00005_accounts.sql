-- +goose Up
ALTER TABLE souls ADD COLUMN guest_retired boolean NOT NULL DEFAULT false;
ALTER TABLE souls ADD COLUMN merged_into uuid REFERENCES souls (id);

CREATE TABLE oauth_identities (
    provider text NOT NULL,
    subject text NOT NULL,
    account_id uuid NOT NULL REFERENCES souls (id),
    PRIMARY KEY (provider, subject)
);

CREATE TABLE oauth_attempts (
    state_hash text PRIMARY KEY,
    browser_hash text NOT NULL,
    provider text NOT NULL,
    guest_id uuid NOT NULL REFERENCES souls (id),
    verifier text NOT NULL,
    expires_at timestamptz NOT NULL
);
CREATE INDEX oauth_attempts_expiry_idx ON oauth_attempts (expires_at);

CREATE TABLE account_sessions (
    token_hash text PRIMARY KEY,
    account_id uuid NOT NULL REFERENCES souls (id),
    csrf text NOT NULL,
    expires_at timestamptz NOT NULL
);
CREATE INDEX account_sessions_expiry_idx ON account_sessions (expires_at);

CREATE TABLE life_shares (
    key_hash text PRIMARY KEY,
    life_id uuid NOT NULL REFERENCES lives (id),
    life_no integer NOT NULL CHECK (life_no > 0),
    action_count integer NOT NULL CHECK (action_count >= 0),
    seed bigint NOT NULL,
    birth_year integer NOT NULL,
    territory text NOT NULL,
    first_life_name text NOT NULL,
    content_version text NOT NULL,
    chronicle jsonb NOT NULL
);

-- +goose Down
DROP TABLE life_shares;
DROP TABLE account_sessions;
DROP TABLE oauth_attempts;
DROP TABLE oauth_identities;
ALTER TABLE souls DROP COLUMN merged_into;
ALTER TABLE souls DROP COLUMN guest_retired;
