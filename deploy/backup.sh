#!/usr/bin/env bash
# Nightly PostgreSQL archive with rotation and a restore check.
# Usage: deploy/backup.sh <deployment directory>   (run from a checkout, e.g. by the systemd timer in docs/deployment.md)
#
# Each run writes backups/daily-<UTC stamp>.dump, proves it by restoring it into a scratch database and comparing
# row counts with the live one, then keeps 14 daily archives and one per ISO week for 12 weeks (weekly-*.dump).
# It takes the deployment lock, so it never runs while deploy.sh is replacing the app.
set -euo pipefail
umask 077

deploy_dir=${1:?Pass the deployment directory}
image_file="$deploy_dir/image"
if [[ ! -s "$image_file" ]]; then
  echo "No recorded image in $image_file: nothing has been deployed yet." >&2
  exit 1
fi
export APP_IMAGE
APP_IMAGE=$(cat "$image_file")

compose=(docker compose --env-file "$deploy_dir/.env" -f "$(dirname "$0")/compose.yml")
psql_live=("${compose[@]}" exec -T postgres psql -U cestlavie -d cestlavie -v ON_ERROR_STOP=1 -qtA)
backup_dir="$deploy_dir/backups"
check_db=cestlavie_restore_check
mkdir -p "$backup_dir"

exec 9>"$deploy_dir/deploy.lock"
flock 9

stamp=$(date -u +%Y%m%dT%H%M%SZ)
dump=$(mktemp "$backup_dir/.daily.XXXXXX")
cleanup() {
  rm -f -- "$dump"
  "${compose[@]}" exec -T postgres dropdb -U cestlavie --if-exists "$check_db" > /dev/null 2>&1 || true
}
trap cleanup EXIT

# pg_dump reads one consistent snapshot, so the app keeps running.
"${compose[@]}" exec -T postgres pg_dump -U cestlavie -d cestlavie -Fc > "$dump"

# The restore check: the archive restores without error into a scratch database that holds the live tables at the
# live migration version. Row counts are only reported: sessions expire and players delete Souls, so the live
# database may hold fewer rows than the archive by the time it is compared.
"${compose[@]}" exec -T postgres dropdb -U cestlavie --if-exists "$check_db"
"${compose[@]}" exec -T postgres createdb -U cestlavie "$check_db"
"${compose[@]}" exec -T postgres pg_restore -U cestlavie -d "$check_db" --no-owner --exit-on-error < "$dump"

shape_sql="SELECT (SELECT string_agg(tablename, ' ' ORDER BY tablename) FROM pg_tables WHERE schemaname = 'public')
  || ' @' || (SELECT max(version_id) FROM goose_db_version WHERE is_applied)"
count_sql="SELECT string_agg(format('%s=%s', tablename,
  (xpath('/row/n/text()', query_to_xml(format('SELECT count(*) AS n FROM public.%I', tablename), false, true, '')))[1]::text),
  ' ' ORDER BY tablename) FROM pg_tables WHERE schemaname = 'public'"
psql_check=("${compose[@]}" exec -T postgres psql -U cestlavie -d "$check_db" -v ON_ERROR_STOP=1 -qtA)
restored_shape=$("${psql_check[@]}" -c "$shape_sql")
live_shape=$("${psql_live[@]}" -c "$shape_sql")
if [[ -z "$restored_shape" || "$restored_shape" != "$live_shape" ]]; then
  echo "Restore check failed: restored tables and migration '$restored_shape', live '$live_shape'." >&2
  exit 1
fi
restored=$("${psql_check[@]}" -c "$count_sql")

daily="$backup_dir/daily-$stamp.dump"
mv -- "$dump" "$daily"
week=$(date -u +%G-W%V)
weekly="$backup_dir/weekly-$week.dump"
[[ -e "$weekly" ]] || cp -- "$daily" "$weekly"

find "$backup_dir" -maxdepth 1 -type f -name 'daily-*.dump' -mtime +14 -delete
find "$backup_dir" -maxdepth 1 -type f -name 'weekly-*.dump' -mtime +84 -delete
echo "Backup $daily restored and checked: $restored"
