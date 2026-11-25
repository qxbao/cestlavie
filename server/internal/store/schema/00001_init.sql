-- +goose Up
CREATE TABLE souls (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    token_hash text NOT NULL UNIQUE,
    created_at timestamptz NOT NULL DEFAULT now()
);

-- A Life stores everything needed to reproduce it: seed + birth year + content version + choice log.
-- snapshot is only a quick-look/debug picture; replay is the source of truth.
CREATE TABLE lives (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    soul_id         uuid NOT NULL REFERENCES souls (id),
    seed            bigint NOT NULL,
    birth_year      integer NOT NULL,
    content_version text NOT NULL,
    choices         text[] NOT NULL DEFAULT '{}',
    status          text NOT NULL DEFAULT 'running',
    snapshot        jsonb NOT NULL DEFAULT '{}',
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX lives_soul_id_idx ON lives (soul_id);

-- +goose Down
DROP TABLE lives;
DROP TABLE souls;
