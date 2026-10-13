#!/usr/bin/env bash
# Comledge release deployment (run as root on the Lightsail instance).
#
# Usage: deploy-release.sh <release.tar.gz> <release-id>
#
# The archive must contain, at its top level:
#   comledge-api   compiled API binary
#   migrate        golang-migrate binary built with the `postgres` build tag
#   web/           built SPA (index.html + assets)
#   migrations/    *.up.sql / *.down.sql files
#
# The script runs pending migrations before switching the `current` symlink and
# keeps the previous release available for rollback.
set -Eeuo pipefail

archive="${1:?release archive is required}"
release_id="${2:?release id is required}"

if [[ "${EUID}" -ne 0 ]]; then
  echo "deploy-release.sh must run as root" >&2
  exit 1
fi
if [[ ! "${release_id}" =~ ^[a-f0-9]{7,64}$ ]]; then
  echo "release id must be a lowercase git SHA" >&2
  exit 1
fi
if [[ ! -f "${archive}" ]]; then
  echo "release archive not found: ${archive}" >&2
  exit 1
fi

root=/opt/comledge
release_dir="${root}/releases/${release_id}"
staging="${root}/releases/.staging-${release_id}"
current_link="${root}/current"
previous_release=""

cleanup_on_exit() {
  local status=$?
  rm -rf "${staging}"
  if [ "${status}" -ne 0 ]; then
    # A failed deploy must not leave its release or tarball behind, but never
    # remove the release that is currently active.
    local active
    active="$(readlink -f "${current_link}" 2>/dev/null || true)"
    if [ -n "${release_dir}" ] && [ -d "${release_dir}" ] &&
      [ "$(readlink -f "${release_dir}")" != "${active}" ]; then
      rm -rf "${release_dir}"
    fi
    find /tmp -maxdepth 1 -type f -name 'comledge-*.tar.gz' -delete
  fi
  return "${status}"
}
trap cleanup_on_exit EXIT

load_migration_database_url() {
  # shellcheck disable=SC1090
  . /mnt/comledge-data/comledge/secrets/postgres.env
  : "${COMLEGDE_MIGRATE_PASSWORD:?missing migrate password on the data disk}"
  printf 'postgres://comledge_migrate:%s@127.0.0.1:5432/comledge?sslmode=disable' \
    "${COMLEGDE_MIGRATE_PASSWORD}"
}

validate_release() {
  local dir="$1"
  local required=(comledge-api comledge-bootstrap-admin migrate web/index.html)
  local file
  for file in "${required[@]}"; do
    if [ ! -e "${dir}/${file}" ]; then
      echo "release is missing ${file}" >&2
      exit 1
    fi
  done
  if [ ! -d "${dir}/migrations" ]; then
    echo "release is missing migrations/" >&2
    exit 1
  fi
}

install_release() {
  local dir="$1"
  chown -R root:root "${dir}"
  find "${dir}" -type d -exec chmod 0755 {} +
  find "${dir}" -type f -exec chmod 0644 {} +
  chmod 0755 "${dir}/comledge-api" "${dir}/comledge-bootstrap-admin" "${dir}/migrate"
  # Stable path outside the release symlink so rollback keeps working and the
  # API ExecStartPre can always find the binary.
  install -m 0755 "${dir}/comledge-bootstrap-admin" /usr/local/bin/comledge-bootstrap-admin
}

run_migrations() {
  local dir="$1"
  local database_url
  database_url="$(load_migration_database_url)"
  echo "running migrations from ${dir}/migrations"
  "${dir}/migrate" -path "${dir}/migrations" -database "${database_url}" up
}

provision_first_admin() {
  if [ -f /etc/comledge/db.env ]; then
    set -a
    # shellcheck disable=SC1091
    . /etc/comledge/db.env
    set +a
  fi
  FIRST_ADMIN_ENV_FILE=/etc/comledge/first-admin.env /usr/local/bin/comledge-bootstrap-admin
}

switch_current() {
  local target="$1"
  ln -sfn "${target}" "${current_link}.next"
  mv -Tf "${current_link}.next" "${current_link}"
}

wait_for_health() {
  local attempt
  for attempt in $(seq 1 30); do
    if curl -fsS --max-time 3 http://127.0.0.1:8000/api/health >/dev/null; then
      return 0
    fi
    sleep 2
  done
  return 1
}

if [ -e "${release_dir}" ]; then
  echo "release ${release_id} already exists at ${release_dir}" >&2
  exit 1
fi

rm -rf "${staging}"
mkdir -p "${staging}"
tar -xzf "${archive}" -C "${staging}"
validate_release "${staging}"
install_release "${staging}"
mv -Tf "${staging}" "${release_dir}"

previous_release="$(readlink -f "${current_link}" 2>/dev/null || true)"

run_migrations "${release_dir}"

provision_first_admin

systemctl stop comledge-api.service 2>/dev/null || true
switch_current "${release_dir}"
systemctl start comledge-api.service
systemctl reload caddy 2>/dev/null || systemctl restart caddy

if ! wait_for_health; then
  echo "health check failed after activating ${release_id}" >&2
  if [ -n "${previous_release}" ] && [ -d "${previous_release}" ]; then
    echo "rolling back to ${previous_release}" >&2
    switch_current "${previous_release}"
    systemctl restart comledge-api.service
  fi
  exit 1
fi

# Keeps only the active release and the previous one for rollback, identified by
# their resolved paths rather than by age, and removes stale staging/tarballs.
prune_releases() {
  local keep_current keep_previous candidate resolved
  keep_current="$(readlink -f "${current_link}" 2>/dev/null || true)"
  keep_previous=""
  if [ -n "${previous_release}" ] && [ -d "${previous_release}" ]; then
    keep_previous="$(readlink -f "${previous_release}")"
  fi

  while read -r candidate; do
    resolved="$(readlink -f "${candidate}")"
    if [ "${resolved}" = "${keep_current}" ] || [ "${resolved}" = "${keep_previous}" ]; then
      continue
    fi
    rm -rf "${candidate}"
  done < <(find "${root}/releases" -mindepth 1 -maxdepth 1 -type d ! -name '.*' -print)

  find "${root}/releases" -mindepth 1 -maxdepth 1 -type d -name '.staging-*' -exec rm -rf {} +
  find /tmp -maxdepth 1 -type f -name 'comledge-*.tar.gz' -delete
}

prune_releases

echo "release ${release_id} deployed and healthy"
