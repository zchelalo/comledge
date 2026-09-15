#!/bin/sh
set -eu

: "${DB_HOST:?missing DB_HOST}"
: "${DB_USER:?missing DB_USER}"
: "${DB_PASS:?missing DB_PASS}"
: "${DB_NAME:?missing DB_NAME}"
: "${DB_PORT:?missing DB_PORT}"

until nc -z "$DB_HOST" "$DB_PORT"; do
  sleep 1
done

database_url="postgres://${DB_USER}:${DB_PASS}@${DB_HOST}:${DB_PORT}/${DB_NAME}?sslmode=disable"
migrate -path /usr/src/app/internal/db/migrations -database "$database_url" up

exec air -c .air.toml
