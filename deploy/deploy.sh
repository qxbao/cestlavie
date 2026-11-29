#!/usr/bin/env bash
set -euo pipefail
umask 077

deploy_dir=${1:?Pass the deployment directory}
export APP_IMAGE=${2:?Pass the application image digest}
if [[ ! "$APP_IMAGE" =~ @sha256:[a-f0-9]{64}$ ]]; then
  echo "Expected an application image pinned by digest." >&2
  exit 1
fi

compose=(docker compose --env-file "$deploy_dir/.env" -f "$(dirname "$0")/compose.yml")
backup_dir="$deploy_dir/backups"
mkdir -p "$backup_dir"
exec 9>"$deploy_dir/deploy.lock"
flock 9

"${compose[@]}" config --quiet
"${compose[@]}" pull app
"${compose[@]}" up -d --no-recreate --wait --wait-timeout 90 postgres

dump=$(mktemp "$backup_dir/.pre-deploy.XXXXXX")
trap 'rm -f -- "$dump"' EXIT
"${compose[@]}" stop app
if ! "${compose[@]}" exec -T postgres pg_dump -U cestlavie -d cestlavie -Fc > "$dump" ||
   ! "${compose[@]}" exec -T postgres pg_restore -l < "$dump" > /dev/null; then
  echo "Database backup failed. Restarting the previous app if present." >&2
  "${compose[@]}" start app || true
  exit 1
fi
backup="$backup_dir/pre-deploy-$(date -u +%Y%m%dT%H%M%SZ)-${dump##*.}.dump"
mv -- "$dump" "$backup"
echo "Database backup: $backup"

if ! "${compose[@]}" up -d --no-deps --wait --wait-timeout 120 app ||
   ! "${compose[@]}" exec -T app wget -q -O /dev/null http://127.0.0.1:8080/; then
  # The Actions log is public once the repository is: the app's own log (player data, errors) stays on the server.
  failure_log="$deploy_dir/logs/deploy-failed-$(date -u +%Y%m%dT%H%M%SZ).log"
  mkdir -p "$deploy_dir/logs"
  "${compose[@]}" logs --tail 200 app > "$failure_log" 2>&1 || true
  "${compose[@]}" stop app || true
  echo "Deployment failed. The app log is in $failure_log on the server; the database backup is $backup." >&2
  exit 1
fi

printf '%s\n' "$APP_IMAGE" > "$deploy_dir/.image.tmp"
mv -- "$deploy_dir/.image.tmp" "$deploy_dir/image"
find "$backup_dir" -maxdepth 1 -type f -name 'pre-deploy-*.dump' -mtime +30 -delete
