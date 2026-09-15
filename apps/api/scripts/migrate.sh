#!/bin/sh
set -eu

script_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
repo_root=$(CDPATH= cd -- "$script_dir/../../.." && pwd)
compose_file="$repo_root/.docker/compose.yml"

set -a
. "$repo_root/apps/api/.env"
set +a

action=${1:-up}
case "$action" in
  up) migration_args="up" ;;
  down) migration_args="down 1" ;;
  *) echo "usage: $0 [up|down]" >&2; exit 2 ;;
esac

docker compose --env-file "$repo_root/apps/api/.env" -f "$compose_file" up -d db
docker compose --env-file "$repo_root/apps/api/.env" -f "$compose_file" build api

database_url="postgres://${DB_USER}:${DB_PASS}@db:${DB_PORT}/${DB_NAME}?sslmode=disable"
# migration_args intentionally expands to one or two arguments.
# shellcheck disable=SC2086
docker compose --env-file "$repo_root/apps/api/.env" -f "$compose_file" run --rm --no-deps --entrypoint migrate api \
  -path /usr/src/app/internal/db/migrations \
  -database "$database_url" \
  $migration_args
