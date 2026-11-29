#!/usr/bin/env bash
# Replace the production database with an archive made by backup.sh or deploy.sh.
# Usage: deploy/restore.sh <deployment directory> <archive.dump> [image digest]
#
# Stops the app, archives the current database first (backups/pre-restore-*.dump), restores the given archive into
# a fresh database and starts the app on the recorded image (it migrates an older archive forward at startup), or on
# the given digest to roll the app back too. Run it by hand on the server; it asks for confirmation.
set -euo pipefail
umask 077

deploy_dir=${1:?Pass the deployment directory}
archive=${2:?Pass the archive to restore}
[[ -f "$archive" ]] || { echo "No archive at $archive." >&2; exit 1; }
export APP_IMAGE=${3:-$(cat "$deploy_dir/image")}
if [[ ! "$APP_IMAGE" =~ @sha256:[a-f0-9]{64}$ ]]; then
  echo "Expected an application image pinned by digest." >&2
  exit 1
fi

compose=(docker compose --env-file "$deploy_dir/.env" -f "$(dirname "$0")/compose.yml")
backup_dir="$deploy_dir/backups"
mkdir -p "$backup_dir"

"${compose[@]}" exec -T postgres pg_restore -l < "$archive" > /dev/null
read -rp "Replace the production database with $archive and start $APP_IMAGE? Type yes: " answer
[[ "$answer" == yes ]] || { echo "Nothing changed."; exit 1; }

exec 9>"$deploy_dir/deploy.lock"
flock 9

"${compose[@]}" stop app
safety="$backup_dir/pre-restore-$(date -u +%Y%m%dT%H%M%SZ).dump"
"${compose[@]}" exec -T postgres pg_dump -U cestlavie -d cestlavie -Fc > "$safety"
"${compose[@]}" exec -T postgres pg_restore -l < "$safety" > /dev/null
echo "The current database is archived as $safety."

"${compose[@]}" exec -T postgres dropdb -U cestlavie --maintenance-db=postgres --force cestlavie
"${compose[@]}" exec -T postgres createdb -U cestlavie cestlavie
"${compose[@]}" exec -T postgres pg_restore -U cestlavie -d cestlavie --no-owner --exit-on-error < "$archive"

"${compose[@]}" up -d --no-deps --wait --wait-timeout 120 app
printf '%s\n' "$APP_IMAGE" > "$deploy_dir/.image.tmp"
mv -- "$deploy_dir/.image.tmp" "$deploy_dir/image"
echo "Restored $archive; the app runs $APP_IMAGE."
