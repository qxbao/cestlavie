-- name: CreateSoul :one
INSERT INTO souls (token_hash) VALUES ($1) RETURNING *;

-- name: GetSoulByTokenHash :one
SELECT * FROM souls WHERE token_hash = $1;

-- name: CreateLife :one
INSERT INTO lives (soul_id, seed, birth_year, territory, content_version)
VALUES ($1, $2, $3, $4, $5) RETURNING *;

-- name: GetLife :one
SELECT * FROM lives WHERE id = $1 AND soul_id = $2;

-- name: SaveProgress :exec
UPDATE lives SET status = $2, snapshot = $3, updated_at = now() WHERE id = $1;

-- Append a choice; succeeds only if the current number of choices equals $3 (blocks duplicate/stale writes).
-- name: AppendChoice :execrows
UPDATE lives
SET choices = array_append(choices, $2::text), snapshot = $4, updated_at = now()
WHERE id = $1 AND cardinality(choices) = $3::int AND status = 'running';
