#!/usr/bin/env bash
# End-to-end backup/restore against the real Comledge schema.
#
# Requires Docker and the Go toolchain (it builds the same golang-migrate CLI the
# release ships). The fast harnesses (backup_test.sh, restore_test.sh) use tiny
# fixtures to inject failures quickly. This one closes the gap they cannot see:
# it applies every real migration with the release's migrate binary, produces the
# dump with the packaged backup script and restores it with the packaged restore
# script, then reads a product row through the application role. It also proves a
# deliberately invalid migration fails instead of being reported as applied. It
# uses only disposable PostgreSQL and a local AWS stub.
set -Eeuo pipefail

IMAGE="postgres:17"
CONTAINER="comledge-real-schema-test"
MIGRATE_VERSION="v4.18.3"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/../../../.." && pwd)"
MIGRATIONS_DIR="${REPO_ROOT}/apps/api/internal/db/migrations"
BACKUP_SCRIPT="${SCRIPT_DIR}/../scripts/backup-postgres.sh"
RESTORE_SCRIPT="${SCRIPT_DIR}/../scripts/restore-postgres.sh"
DATA_MOUNT="/mnt/comledge-data"
MIGRATE_PASSWORD="migrate-secret"
APP_PASSWORD="app-secret"
USER_ID="11111111-1111-1111-1111-111111111111"
USER_EMAIL="real-schema@example.com"

for tool in docker go; do
  if ! command -v "${tool}" >/dev/null 2>&1; then
    echo "${tool} is required to run the real-schema test" >&2
    exit 1
  fi
done

failures=0
last_output="$(mktemp)"
cleanup() {
  docker rm -f "${CONTAINER}" >/dev/null 2>&1 || true
  rm -f "${last_output}"
}
trap cleanup EXIT

check() {
  local label="$1"
  shift
  if "$@"; then
    echo "ok   - ${label}"
  else
    echo "FAIL - ${label}" >&2
    failures=$((failures + 1))
  fi
}

sql() { docker exec -i -u postgres "${CONTAINER}" psql -v ON_ERROR_STOP=1 -q "$@"; }
sql_t() {
  local query="$1"
  shift
  docker exec -u postgres "${CONTAINER}" psql -tAc "${query}" "$@"
}

# Reads through the application role over TCP, exactly like production.
app_query() {
  docker exec -e PGPASSWORD="${APP_PASSWORD}" "${CONTAINER}" \
    psql -h 127.0.0.1 -U comledge_app -d comledge -tAc "$1"
}

# The restore script sizes its reserve from the data volume. Report a fixed 8 GiB
# volume for the data mount so the check does not depend on the CI runner disk;
# every other df call is delegated to the real binary.
install_df_stub() {
  local real_df stub
  real_df="$(docker exec "${CONTAINER}" sh -c 'command -v df')"
  if [ -z "${real_df}" ]; then
    echo "could not locate df in the test container" >&2
    exit 1
  fi
  stub="$(mktemp)"
  cat >"${stub}" <<STUB
#!/bin/sh
case "\$*" in
  *${DATA_MOUNT}*) ;;
  *) exec ${real_df} "\$@" ;;
esac
echo 'Filesystem 1024-blocks Used Available Capacity Mounted on'
echo 'overlay 8388608 2097152 6291456 25% ${DATA_MOUNT}'
STUB
  docker cp "${stub}" "${CONTAINER}:/usr/local/bin/df" >/dev/null
  docker exec "${CONTAINER}" chmod 0755 /usr/local/bin/df
  rm -f "${stub}"
}

latest_migration_version() {
  local latest
  latest="$(for file in "${MIGRATIONS_DIR}"/*.up.sql; do
    name="$(basename "${file}")"
    printf '%s\n' "${name%%_*}"
  done | sort -n | tail -1)"
  if [ -z "${latest}" ]; then
    return 1
  fi
  printf '%s' "$((10#${latest}))"
}

# Builds the same migrate binary the release ships, for the disposable image's
# architecture, and prints its host path.
build_migrate() {
  local arch tmp
  case "$(docker exec "${CONTAINER}" uname -m)" in
    x86_64) arch=amd64 ;;
    aarch64 | arm64) arch=arm64 ;;
    *)
      echo "unsupported container architecture" >&2
      return 1
      ;;
  esac
  tmp="$(mktemp -d)"
  if ! GOBIN="${tmp}" CGO_ENABLED=0 GOOS=linux GOARCH="${arch}" \
    go install -tags postgres "github.com/golang-migrate/migrate/v4/cmd/migrate@${MIGRATE_VERSION}" >/dev/null 2>&1; then
    echo "could not build golang-migrate ${MIGRATE_VERSION}" >&2
    return 1
  fi
  printf '%s' "${tmp}/migrate"
}

# Applies the real migrations with the release's migrate CLI and prints the
# version the CLI itself recorded. It never fabricates schema_migrations.
run_migrations() {
  local latest migrate_bin url actual dirty
  latest="$(latest_migration_version)" || {
    echo "could not determine the latest migration version" >&2
    exit 1
  }
  migrate_bin="$(build_migrate)" || exit 1
  docker cp "${migrate_bin}" "${CONTAINER}:/usr/local/bin/migrate"
  docker exec "${CONTAINER}" chmod 0755 /usr/local/bin/migrate
  rm -rf "$(dirname "${migrate_bin}")"
  docker cp "${MIGRATIONS_DIR}" "${CONTAINER}:/migrations"

  url="postgres://comledge_migrate:${MIGRATE_PASSWORD}@127.0.0.1:5432/comledge?sslmode=disable"
  if ! docker exec "${CONTAINER}" /usr/local/bin/migrate -path /migrations -database "${url}" up; then
    echo "golang-migrate failed to apply the real migrations" >&2
    exit 1
  fi

  actual="$(sql_t "SELECT version FROM schema_migrations" -d comledge)"
  dirty="$(sql_t "SELECT dirty FROM schema_migrations" -d comledge)"
  if [ "${actual}" != "${latest}" ] || [ "${dirty}" != "f" ]; then
    echo "migrate recorded an unexpected schema_migrations state: version=${actual} dirty=${dirty}" >&2
    exit 1
  fi
  printf '%s' "${latest}"
}

# A deliberately invalid migration must fail. It must never be recorded as a
# clean version, so the harness cannot certify a schema that was not applied.
probe_bad_migration() {
  local tmp url recorded dirty
  sql -c "CREATE DATABASE comledge_bad OWNER comledge_migrate"
  tmp="$(mktemp -d)"
  cp "${MIGRATIONS_DIR}"/*.sql "${tmp}/"
  printf 'THIS IS NOT VALID SQL;\n' >"${tmp}/000999_deliberate_failure.up.sql"
  printf 'SELECT 1;\n' >"${tmp}/000999_deliberate_failure.down.sql"
  docker cp "${tmp}" "${CONTAINER}:/bad-migrations"
  rm -rf "${tmp}"
  url="postgres://comledge_migrate:${MIGRATE_PASSWORD}@127.0.0.1:5432/comledge_bad?sslmode=disable"
  if docker exec "${CONTAINER}" /usr/local/bin/migrate -path /bad-migrations -database "${url}" up; then
    check "a deliberate bad migration is rejected" false
  else
    check "a deliberate bad migration is rejected" true
  fi
  recorded="$(sql_t "SELECT version FROM schema_migrations" -d comledge_bad 2>/dev/null || true)"
  dirty="$(sql_t "SELECT dirty FROM schema_migrations" -d comledge_bad 2>/dev/null || true)"
  if [ "${recorded}" = "999" ] && [ "${dirty}" = "f" ]; then
    check "a failed migration is not recorded as cleanly applied" false
  else
    check "a failed migration is not recorded as cleanly applied" true
  fi
}

echo "starting disposable PostgreSQL"
docker rm -f "${CONTAINER}" >/dev/null 2>&1 || true
docker run -d --name "${CONTAINER}" \
  -e POSTGRES_PASSWORD=test -e POSTGRES_HOST_AUTH_METHOD=scram-sha-256 \
  "${IMAGE}" >/dev/null
ready=0
for _ in $(seq 1 90); do
  if docker exec "${CONTAINER}" psql -U postgres -tAc "SELECT 1" >/dev/null 2>&1; then
    sleep 3
    if docker exec "${CONTAINER}" psql -U postgres -tAc "SELECT 1" >/dev/null 2>&1; then
      ready=1
      break
    fi
  fi
  sleep 1
done
if [ "${ready}" -ne 1 ]; then
  echo "PostgreSQL container did not become ready" >&2
  exit 1
fi

sql -c "CREATE ROLE comledge_migrate LOGIN PASSWORD '${MIGRATE_PASSWORD}'"
sql -c "CREATE ROLE comledge_app LOGIN PASSWORD '${APP_PASSWORD}'"
sql -c "CREATE DATABASE comledge OWNER comledge_migrate"

if ! docker exec "${CONTAINER}" sh -c 'command -v jq' >/dev/null 2>&1; then
  docker exec "${CONTAINER}" bash -c 'apt-get update -qq && apt-get install -y -qq jq' >/dev/null 2>&1
fi
if ! docker exec "${CONTAINER}" sh -c 'command -v jq' >/dev/null 2>&1; then
  echo "could not install jq in the test container" >&2
  exit 1
fi

schema_version="$(run_migrations)"
echo "applied real migrations up to version ${schema_version}"

# A product row the restore must preserve and that only the application role can
# read once restore-postgres.sh applies its grants.
docker exec -e PGPASSWORD="${MIGRATE_PASSWORD}" \
  -e PGHOST=127.0.0.1 -e PGUSER=comledge_migrate -e PGDATABASE=comledge \
  "${CONTAINER}" psql -v ON_ERROR_STOP=1 -q \
  -c "INSERT INTO users (id, email, password_hash) VALUES ('${USER_ID}', '${USER_EMAIL}', 'not-a-real-hash')"

docker exec "${CONTAINER}" bash -c '
  set -e
  mkdir -p /etc/comledge /mnt/comledge-data/comledge/secrets /usr/local/sbin
  printf "%s\n" "AWS_REGION=us-east-2" "BACKUP_BUCKET=bucket" > /etc/comledge/backup.env
  printf "%s\n" "COMLEGDE_MIGRATE_PASSWORD=migrate-secret" > /mnt/comledge-data/comledge/secrets/postgres.env
  printf "%s\n" "DB_PASS=app-secret" > /etc/comledge/db.env
  printf "#!/bin/sh\nexit 0\n" > /usr/local/bin/systemctl
  printf "#!/bin/sh\nexit 0\n" > /usr/local/bin/curl
  chmod +x /usr/local/bin/systemctl /usr/local/bin/curl
  rm -rf /tmp/s3'

# AWS CLI stub: writes to a local directory instead of S3.
docker exec "${CONTAINER}" bash -c 'cat > /usr/local/bin/aws <<"STUB"
#!/bin/sh
src="$3"
dest="$4"
mkdir -p /tmp/s3
cp "$src" "/tmp/s3/$(basename "$dest")"
STUB
chmod +x /usr/local/bin/aws'

docker cp "${BACKUP_SCRIPT}" "${CONTAINER}:/usr/local/sbin/comledge-pg-backup.sh"
docker cp "${RESTORE_SCRIPT}" "${CONTAINER}:/usr/local/sbin/comledge-restore-postgres"
docker exec "${CONTAINER}" chmod 0750 /usr/local/sbin/comledge-pg-backup.sh
docker exec "${CONTAINER}" chmod 0755 /usr/local/sbin/comledge-restore-postgres
install_df_stub

echo "scenario: real-schema dump is produced by the packaged backup script"
if docker exec -e COMLEGDE_PG_RUNAS=postgres -e COMLEGDE_LOCK_FILE=/tmp/maintenance.lock \
  "${CONTAINER}" /usr/local/sbin/comledge-pg-backup.sh; then
  check "backup succeeds against the real schema" true
else
  check "backup succeeds against the real schema" false
fi
dump_ref="$(docker exec "${CONTAINER}" sh -c 'ls /tmp/s3/*.dump 2>/dev/null' | head -1)"
manifest_ref="$(docker exec "${CONTAINER}" sh -c 'ls /tmp/s3/*.json 2>/dev/null' | head -1)"
check "dump uploaded" bash -c "[ -n \"${dump_ref}\" ]"
check "manifest uploaded" bash -c "[ -n \"${manifest_ref}\" ]"

echo "scenario: the real-schema dump restores and stays readable through comledge_app"
set +e
docker exec -e COMLEGDE_PG_RUNAS=postgres \
  "${CONTAINER}" /usr/local/sbin/comledge-restore-postgres \
  --replace-production "${dump_ref}" 2>&1 | tee "${last_output}"
restore_status="${PIPESTATUS[0]}"
set -e
check "restore of the real-schema dump succeeds" test "${restore_status}" -eq 0
check "schema_migrations version preserved" \
  bash -c "[ \"$(app_query "SELECT version FROM schema_migrations")\" = \"${schema_version}\" ]"
check "extension pg_trgm present after restore" \
  bash -c "[ \"$(app_query "SELECT count(*) FROM pg_extension WHERE extname = 'pg_trgm'")\" = \"1\" ]"
check "article_version_status enum present after restore" \
  bash -c "[ \"$(app_query "SELECT count(*) FROM pg_type WHERE typname = 'article_version_status'")\" = \"1\" ]"
check "public schema has the product tables" \
  bash -c "[ \"$(app_query "SELECT count(*) FROM information_schema.tables WHERE table_schema='public' AND table_type='BASE TABLE'")\" -ge 15 ]"
check "foreign keys survived the restore" \
  bash -c "[ \"$(app_query "SELECT count(*) FROM pg_constraint WHERE contype='f'")\" -ge 10 ]"
check "comledge_app reads the restored product row" \
  bash -c "[ \"$(app_query "SELECT email FROM users WHERE id = '${USER_ID}'")\" = \"${USER_EMAIL}\" ]"
check "previous database keeps the product row for rollback review" \
  bash -c "[ \"$(sql_t "SELECT email FROM users WHERE id = '${USER_ID}'" -d comledge_previous 2>/dev/null)\" = \"${USER_EMAIL}\" ]"

echo "scenario: an invalid migration fails instead of being applied"
probe_bad_migration

if [ "${failures}" -ne 0 ]; then
  echo "${failures} check(s) failed" >&2
  exit 1
fi
echo "all real-schema scenarios passed"
