#!/usr/bin/env bash
# Comledge PostgreSQL restore (run as root on the Lightsail instance).
#
# Usage: restore-postgres.sh <s3-uri|/path/to/comledge-*.dump>
#
# The dump is validated and restored into a temporary database first, while the
# API keeps running. Only after the temporary database verifies does the script
# stop the API and swap database names. Any failure from that point rolls back to
# the original database. It never drops the live database before a valid restore
# exists.
set -Eeuo pipefail

source_ref="${1:?backup s3 URI or local path is required}"

if [[ "${EUID}" -ne 0 ]]; then
  echo "restore-postgres.sh must run as root" >&2
  exit 1
fi

PG_BIN="/usr/lib/postgresql/17/bin"
DB_NAME="comledge"
RESTORE_DB="comledge_restore"
PREVIOUS_DB="comledge_previous"
RESERVE_KB=$((512 * 1024))

set -a
. /etc/comledge/backup.env
if [ -f /etc/comledge/storage.env ]; then
  . /etc/comledge/storage.env
fi
set +a
. /mnt/comledge-data/comledge/secrets/postgres.env

: "${COMLEGDE_MIGRATE_PASSWORD:?missing migrate password on the data disk}"

psql_postgres() {
  runuser -u postgres -- "${PG_BIN}/psql" -v ON_ERROR_STOP=1 -q "$@"
}

db_exists() {
  runuser -u postgres -- "${PG_BIN}/psql" -tAc \
    "SELECT 1 FROM pg_database WHERE datname = '$1'" | grep -q 1
}

terminate_connections() {
  psql_postgres -c "SELECT pg_terminate_backend(pid) FROM pg_stat_activity
    WHERE datname IN ('${DB_NAME}', '${RESTORE_DB}', '${PREVIOUS_DB}')
      AND pid <> pg_backend_pid()"
}

verify_app_role() {
  set -a
  # shellcheck disable=SC1091
  . /etc/comledge/db.env
  set +a
  PGPASSWORD="${DB_PASS}" "${PG_BIN}/psql" -h 127.0.0.1 -U comledge_app \
    -d "${DB_NAME}" -tAc "SELECT count(*) FROM users" >/dev/null
}

# Restores the original database name from whatever state the swap reached.
# It inspects the real database names instead of assuming how far it got.
rollback_swap() {
  set +e
  echo "restore failed after the API was stopped; rolling back" >&2
  systemctl stop comledge-api.service 2>/dev/null || true
  terminate_connections
  if db_exists "${PREVIOUS_DB}"; then
    if db_exists "${DB_NAME}"; then
      psql_postgres -c "ALTER DATABASE ${DB_NAME} RENAME TO ${RESTORE_DB}"
    fi
    psql_postgres -c "ALTER DATABASE ${PREVIOUS_DB} RENAME TO ${DB_NAME}"
  fi
  systemctl start comledge-api.service 2>/dev/null || true
  echo "rollback attempted; verify the database and API before continuing" >&2
}

critical_started=0
on_error() {
  local status=$?
  if [ "${critical_started}" -eq 1 ]; then
    rollback_swap
  fi
  exit "${status}"
}
trap on_error ERR

# Private working directory: the dump holds article content and password hashes.
work="$(mktemp -d)"
chmod 0700 "${work}"
trap 'rm -rf "${work}"' EXIT

dump_path="${work}/restore.dump"
case "${source_ref}" in
  s3://*)
    : "${AWS_REGION:?missing AWS_REGION}"
    aws s3 cp "${source_ref}" "${dump_path}" --region "${AWS_REGION}" --only-show-errors
    ;;
  *)
    cp "${source_ref}" "${dump_path}"
    ;;
esac
chmod 0600 "${dump_path}"

# Validate the archive as root: the dump is intentionally unreadable by postgres.
if ! "${PG_BIN}/pg_restore" --list "${dump_path}" >/dev/null 2>&1; then
  if [ ! -r "${dump_path}" ]; then
    echo "the dump file could not be read; aborting" >&2
  else
    echo "the provided file is not a valid pg_restore archive; aborting" >&2
  fi
  exit 1
fi

# A previous rollback copy must be reviewed and removed before a new attempt, so
# this run never deletes the only recovery point.
if db_exists "${PREVIOUS_DB}"; then
  echo "${PREVIOUS_DB} already exists from an earlier restore; review it and drop it" >&2
  echo "  runuser -u postgres -- psql -c 'DROP DATABASE ${PREVIOUS_DB}'" >&2
  exit 1
fi

# The data disk must hold the current database and the temporary restore at the
# same time. The compressed dump size is not a valid estimate, so use the live
# database size plus a safety reserve. Fail before stopping the API.
current_kb="$(runuser -u postgres -- "${PG_BIN}/psql" -tAc "SELECT pg_database_size('${DB_NAME}') / 1024")"
available_kb="$(df -Pk /mnt/comledge-data | awk 'NR==2 {print $4}')"
if [ "${available_kb}" -lt $((current_kb * 2 + RESERVE_KB)) ]; then
  echo "not enough free space on /mnt/comledge-data for a side-by-side restore" >&2
  echo "available_kb=${available_kb} required_kb=$((current_kb * 2 + RESERVE_KB))" >&2
  exit 1
fi

echo "restoring dump into ${RESTORE_DB}"
psql_postgres -c "DROP DATABASE IF EXISTS ${RESTORE_DB}"
psql_postgres -c "CREATE DATABASE ${RESTORE_DB} OWNER comledge_migrate"
psql_postgres -d "${RESTORE_DB}" -c "CREATE EXTENSION IF NOT EXISTS pg_trgm"

if ! PGPASSWORD="${COMLEGDE_MIGRATE_PASSWORD}" "${PG_BIN}/pg_restore" \
  -h 127.0.0.1 -U comledge_migrate --no-owner --no-privileges \
  -d "${RESTORE_DB}" "${dump_path}"; then
  echo "pg_restore failed; dropping ${RESTORE_DB}" >&2
  psql_postgres -c "DROP DATABASE IF EXISTS ${RESTORE_DB}"
  exit 1
fi

echo "verifying the restored database"
version="$(runuser -u postgres -- "${PG_BIN}/psql" -tAc "SELECT version FROM schema_migrations" -d "${RESTORE_DB}")"
if [ -z "${version}" ]; then
  echo "the restored database has no schema_migrations row; dropping ${RESTORE_DB}" >&2
  psql_postgres -c "DROP DATABASE IF EXISTS ${RESTORE_DB}"
  exit 1
fi
runuser -u postgres -- "${PG_BIN}/psql" -d "${RESTORE_DB}" -c "SELECT 1 FROM users LIMIT 1" >/dev/null

critical_started=1

echo "stopping API and swapping databases"
systemctl stop comledge-api.service 2>/dev/null || true
terminate_connections
psql_postgres -c "ALTER DATABASE ${DB_NAME} RENAME TO ${PREVIOUS_DB}"
psql_postgres -c "ALTER DATABASE ${RESTORE_DB} RENAME TO ${DB_NAME}"

psql_postgres -d "${DB_NAME}" <<EOF
CREATE EXTENSION IF NOT EXISTS pg_trgm;
GRANT CONNECT ON DATABASE ${DB_NAME} TO comledge_app;
GRANT ALL ON SCHEMA public TO comledge_migrate;
GRANT USAGE ON SCHEMA public TO comledge_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO comledge_app;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO comledge_app;
ALTER DEFAULT PRIVILEGES FOR ROLE comledge_migrate IN SCHEMA public
  GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO comledge_app;
ALTER DEFAULT PRIVILEGES FOR ROLE comledge_migrate IN SCHEMA public
  GRANT USAGE, SELECT ON SEQUENCES TO comledge_app;
EOF

echo "starting API"
systemctl start comledge-api.service

for _ in $(seq 1 30); do
  if curl -fsS --max-time 3 http://127.0.0.1:8000/api/health >/dev/null; then
    break
  fi
  sleep 2
done
curl -fsS --max-time 3 http://127.0.0.1:8000/api/health >/dev/null

# A healthy process is not enough: confirm the application role can read data.
verify_app_role

echo "restore complete and verified"
echo "the previous database is kept as ${PREVIOUS_DB}; drop it after verifying:"
echo "  runuser -u postgres -- psql -c 'DROP DATABASE ${PREVIOUS_DB}'"
exit 0
