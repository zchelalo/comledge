#!/bin/sh
set -eu

script_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
repo_root=$(CDPATH= cd -- "$script_dir/../../.." && pwd)
compose_file="$repo_root/.docker/compose.yml"
seed_file="$repo_root/apps/api/internal/db/seeds/local.sql"

set -a
. "$repo_root/apps/api/.env"
set +a

if [ "${ENVIRONMENT:-development}" = "production" ]; then
  echo "local seed is disabled in production" >&2
  exit 1
fi

docker compose --env-file "$repo_root/apps/api/.env" -f "$compose_file" up -d db
docker compose --env-file "$repo_root/apps/api/.env" -f "$compose_file" exec -T \
  -e PGPASSWORD="$DB_PASS" \
  db psql -v ON_ERROR_STOP=1 -U "$DB_USER" -d "$DB_NAME" < "$seed_file"
