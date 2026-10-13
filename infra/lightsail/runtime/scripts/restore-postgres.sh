#!/usr/bin/env bash
# Comledge PostgreSQL restore (run as root on the Lightsail instance).
#
# Usage: restore-postgres.sh <s3-uri|/path/to/comledge-*.dump>
#
# DESTRUCTIVE: drops and recreates the `comledge` database before restoring.
# Stop and think before running this against a live installation. The previous
# disk and any newer S3 backups remain available.
set -Eeuo pipefail

source_ref="${1:?backup s3 URI or local path is required}"

if [[ "${EUID}" -ne 0 ]]; then
  echo "restore-postgres.sh must run as root" >&2
  exit 1
fi

PG_BIN="/usr/lib/postgresql/17/bin"

set -a
. /etc/comledge/backup.env
if [ -f /etc/comledge/storage.env ]; then
  . /etc/comledge/storage.env
fi
set +a
. /mnt/comledge-data/comledge/secrets/postgres.env

: "${COMLEGDE_MIGRATE_PASSWORD:?missing migrate password on the data disk}"

work="$(mktemp -d)"
chmod 0755 "${work}"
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

echo "stopping API"
systemctl stop comledge-api.service 2>/dev/null || true

echo "recreating database comledge"
runuser -u postgres -- "${PG_BIN}/psql" -v ON_ERROR_STOP=1 -q <<EOF
SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname = 'comledge' AND pid <> pg_backend_pid();
DROP DATABASE IF EXISTS comledge;
CREATE DATABASE comledge OWNER comledge_migrate;
EOF

echo "restoring dump"
PGPASSWORD="${COMLEGDE_MIGRATE_PASSWORD}" "${PG_BIN}/pg_restore" \
  -h 127.0.0.1 -U comledge_migrate \
  --no-owner --no-privileges -d comledge "${dump_path}"

echo "reapplying grants"
runuser -u postgres -- "${PG_BIN}/psql" -v ON_ERROR_STOP=1 -q -d comledge <<EOF
CREATE EXTENSION IF NOT EXISTS pg_trgm;
GRANT CONNECT ON DATABASE comledge TO comledge_app;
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
    echo "restore complete and API is healthy"
    exit 0
  fi
  sleep 2
done

echo "restore completed but the API health check failed" >&2
exit 1
