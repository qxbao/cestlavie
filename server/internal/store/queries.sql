-- name: GetSoulByTokenHash :one
SELECT * FROM souls WHERE token_hash = $1 AND NOT guest_retired;

-- name: CreateLife :one
INSERT INTO lives (soul_id, seed, birth_year, territory, content_version, first_life_name, choices)
SELECT souls.id, sqlc.arg(seed)::bigint, sqlc.arg(birth_year)::integer, sqlc.arg(territory)::text,
       sqlc.arg(content_version)::text, sqlc.arg(first_life_name)::text, sqlc.arg(choices)::text[]
FROM souls
WHERE souls.id = sqlc.arg(soul_id) AND merged_into IS NULL AND (NOT guest_retired OR sqlc.arg(oauth)::boolean)
FOR SHARE
RETURNING *;

-- name: GetLife :one
SELECT * FROM lives WHERE id = $1 AND soul_id = $2;

-- name: SaveProgress :exec
UPDATE lives SET snapshot = $3, updated_at = now()
WHERE id = $1 AND status = $2 AND cardinality(choices) = sqlc.arg(action_count)::int;

-- Append a choice; succeeds only if the current number of choices equals $3 (blocks duplicate/stale writes).
-- name: AppendChoice :execrows
UPDATE lives
SET choices = array_append(choices, $2::text), snapshot = $4, updated_at = now()
WHERE id = $1 AND cardinality(choices) = $3::int AND status = 'running';

-- Append a batch and its Kin input together under one cursor check.
-- name: AppendChoices :execrows
UPDATE lives
SET choices = choices || sqlc.arg(actions)::text[], snapshot = sqlc.arg(snapshot), updated_at = now()
WHERE id = sqlc.arg(id) AND cardinality(choices) = sqlc.arg(action_count)::int AND status = 'running';

-- Moves a running Soul to the current content version (ADR 0018): its choice log, possibly cut back to the part the
-- new content can still play, and the replayed snapshot. Succeeds only from the version it was read at.
-- name: MigrateLife :execrows
UPDATE lives
SET choices = sqlc.arg(choices)::text[], content_version = sqlc.arg(content_version), snapshot = sqlc.arg(snapshot),
    updated_at = now()
WHERE id = sqlc.arg(id) AND content_version = sqlc.arg(old_version) AND status = 'running';

-- Writes back a log whose answers now carry their cards (ADR 0024): same version, same length, nothing appended since.
-- name: AnnotateChoices :execrows
UPDATE lives
SET choices = sqlc.arg(choices)::text[]
WHERE id = sqlc.arg(id) AND content_version = sqlc.arg(content_version) AND cardinality(choices) = sqlc.arg(action_count)::int
  AND status = 'running';

-- name: ListSouls :many
SELECT * FROM lives WHERE soul_id = $1 ORDER BY created_at, id;

-- What a Soul knows of the account's other running Souls (rpc kinOf): only the place of each, never the whole row.
-- Same order as ListSouls: the Kin list is recorded in the action log.
-- name: ListRunningKin :many
SELECT id, territory, birth_year, coalesce(snapshot -> 'lineage', 'null')::jsonb AS lineage
FROM lives WHERE soul_id = $1 AND status = 'running' ORDER BY created_at, id;

-- Closes a Soul: its status and the Chronicle record of every Life, written once.
-- name: CloseSoul :exec
UPDATE lives SET status = $2, chronicle = $3, closed_at = now(), snapshot = $4, updated_at = now()
WHERE id = $1 AND status = 'running';

-- A guest account is its device token: the same token reaches the same account.
-- name: GetOrCreateSoul :one
INSERT INTO souls (token_hash) VALUES ($1)
ON CONFLICT (token_hash) DO UPDATE SET token_hash = EXCLUDED.token_hash
WHERE NOT souls.guest_retired
RETURNING *;

-- name: CreateOAuthAttempt :exec
INSERT INTO oauth_attempts (state_hash, browser_hash, provider, guest_id, verifier, expires_at)
VALUES ($1, $2, $3, $4, $5, now() + interval '10 minutes');

-- name: ConsumeOAuthAttempt :one
DELETE FROM oauth_attempts
WHERE state_hash = $1 AND browser_hash = $2 AND provider = $3 AND expires_at > now()
RETURNING guest_id, verifier;

-- name: DeleteExpiredOAuthAttempts :exec
DELETE FROM oauth_attempts WHERE expires_at <= now();

-- name: LockOAuthIdentity :exec
SELECT pg_advisory_xact_lock(hashtextextended(sqlc.arg(identity_key)::text, 0));

-- name: LockGuest :one
SELECT id FROM souls WHERE id = $1 AND NOT guest_retired FOR UPDATE;

-- name: GetOAuthAccount :one
SELECT account_id FROM oauth_identities WHERE provider = $1 AND subject = $2;

-- name: CreateOAuthIdentity :exec
INSERT INTO oauth_identities (provider, subject, account_id) VALUES ($1, $2, $3);

-- name: TransferSouls :exec
UPDATE lives SET soul_id = sqlc.arg(owner_id) WHERE soul_id = sqlc.arg(guest_id);

-- name: RetireGuest :exec
UPDATE souls SET guest_retired = true, merged_into = NULLIF(sqlc.arg(owner_id)::uuid, id)
WHERE id = sqlc.arg(guest_id);

-- name: CreateAccountSession :exec
INSERT INTO account_sessions (token_hash, account_id, csrf, email, expires_at)
VALUES ($1, $2, $3, $4, now() + interval '30 days');

-- name: GetAccountSession :one
SELECT account_id, csrf, email FROM account_sessions WHERE token_hash = $1 AND expires_at > now();

-- name: DeleteAccountSession :exec
DELETE FROM account_sessions WHERE token_hash = $1;

-- name: DeleteExpiredAccountSessions :exec
DELETE FROM account_sessions WHERE expires_at <= now();

-- name: CreateLifeShare :exec
INSERT INTO life_shares
(key_hash, life_id, life_no, action_count, seed, birth_year, territory, first_life_name, content_version, chronicle, life_status)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11);

-- name: GetLifeShare :one
SELECT * FROM life_shares WHERE key_hash = $1;

-- name: GetSharedSoul :one
SELECT lives.* FROM life_shares JOIN lives ON lives.id = life_shares.life_id WHERE key_hash = $1;

-- name: SetMoments :exec
UPDATE lives SET moments = $3 WHERE id = $1 AND soul_id = $2;

-- The Souls of an account that can still be played (the limit counts these; closed Souls live in the Chronicle).
-- Starting or replacing a Soul locks the account row first, so two requests cannot both pass the running-Soul limit.
-- name: LockAccount :one
SELECT id FROM souls WHERE id = $1 FOR UPDATE;

-- name: CountRunningSouls :one
SELECT count(*) FROM lives WHERE soul_id = $1 AND status = 'running';

-- Deleting a Soul removes its share links first, then the Soul.
-- name: DeleteLifeShares :exec
DELETE FROM life_shares WHERE life_id = $1;

-- name: DeleteLife :execrows
DELETE FROM lives WHERE id = $1 AND soul_id = $2;

-- The Imprint Book (ADR 0022): remember the Imprints a Soul holds or earned, and the Hidden lines it opened
-- (line:<imprint>:<line>, ADR 0030), for its account; returns those met for the first time (the notices).
-- name: RecordImprints :many
INSERT INTO account_imprints (account_id, imprint_id)
SELECT sqlc.arg(account_id)::uuid, unnest(sqlc.arg(imprints)::text[])
ON CONFLICT DO NOTHING
RETURNING imprint_id;

-- name: ListAccountImprints :many
SELECT imprint_id FROM account_imprints WHERE account_id = $1 ORDER BY imprint_id;

-- A guest's Imprint Book follows its Souls into the account it merges into.
-- name: TransferImprints :exec
INSERT INTO account_imprints (account_id, imprint_id, first_seen)
SELECT sqlc.arg(owner_id)::uuid, imprint_id, first_seen FROM account_imprints WHERE account_id = sqlc.arg(guest_id)::uuid
ON CONFLICT DO NOTHING;

-- The Cohort Chronicle: the Chronicles of other accounts' closed Souls that count, newest first (bounded).
-- name: CohortChronicles :many
SELECT lives.chronicle FROM lives JOIN souls ON souls.id = lives.soul_id
WHERE lives.status <> 'running' AND NOT souls.cohort_private AND lives.soul_id <> sqlc.arg(account_id)::uuid
ORDER BY lives.closed_at DESC NULLS LAST
LIMIT 5000;

-- name: SetCohortPrivate :exec
UPDATE souls SET cohort_private = sqlc.arg(private)::boolean WHERE id = sqlc.arg(id);

-- name: GetCohortPrivate :one
SELECT cohort_private FROM souls WHERE id = $1;

-- A "what if" branch: the Soul it branched from (set once, right after CreateLife).
-- name: SetBranchOf :exec
UPDATE lives SET branch_of = sqlc.arg(branch_of)::uuid WHERE id = sqlc.arg(id) AND branch_of IS NULL;

-- The daily Fate Lot: the day whose lot started the Soul (set once, right after CreateLife).
-- name: SetLotDay :exec
UPDATE lives SET lot_day = sqlc.arg(lot_day)::text WHERE id = sqlc.arg(id) AND lot_day IS NULL;
