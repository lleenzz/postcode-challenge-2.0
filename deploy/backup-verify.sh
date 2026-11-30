#!/bin/sh
# Run with PostgreSQL client tools and PG* connection settings.
# The restore check always creates a separate database on the same cluster.
set -eu
umask 077
archive=${1:?Usage: backup-verify.sh NEW_ARCHIVE}
: "${PGDATABASE:?Set PGDATABASE to the source database}"
scratch=$(mktemp -d "$(dirname -- "$archive")/.postpremium-backup.XXXXXXXX")
restore_db="restore_check_$(date +%s)_$$"
created=0
cleanup() {
  if [ "$created" = 1 ]; then dropdb "$restore_db"; fi
  rm -f "$scratch/backup.dump"
  rmdir "$scratch"
}
trap cleanup EXIT
pg_dump --format=custom --file="$scratch/backup.dump" "$PGDATABASE"
createdb --template=template0 "$restore_db"
created=1
pg_restore --exit-on-error --single-transaction --dbname="$restore_db" "$scratch/backup.dump"
psql -X --set=ON_ERROR_STOP=1 --dbname="$restore_db" -c 'SELECT max(version_id) FROM goose_db_version' >/dev/null
# Publish a complete verified archive atomically, without replacing an existing backup.
ln "$scratch/backup.dump" "$archive"
