#!/usr/bin/env bash
# Comledge Lightsail bootstrapper — idempotent first-run setup (run as root).
#
# PostgreSQL data, JWT signing keys and the generated database passwords live on
# the attached Lightsail data disk, never on the instance root volume. The
# instance can be destroyed and recreated; this script reattaches the existing
# disk and reuses the persisted secrets.
#
# Required environment (see `terraform output bootstrap_command`):
#   COMLEGDE_APP_DOMAIN      production hostname, e.g. comledge.coen.mx
#   COMLEGDE_ENVIRONMENT     e.g. production
#   COMLEGDE_AWS_REGION      e.g. us-east-1
#   COMLEGDE_STORAGE_BUCKET  article files bucket
#   COMLEGDE_BACKUP_BUCKET   PostgreSQL backups bucket
# Optional:
#   COMLEGDE_TLS_EMAIL       ACME contact email
#   COMLEGDE_DATA_DISK_DEVICE  defaults to /dev/xvdf

if [ -z "${BASH_VERSION:-}" ]; then
  exec /usr/bin/env bash "$0" "$@"
fi

set -euo pipefail

if [[ "$EUID" -ne 0 ]]; then
  echo "bootstrap-instance.sh must run as root" >&2
  exit 1
fi

: "${COMLEGDE_APP_DOMAIN:?missing COMLEGDE_APP_DOMAIN}"
: "${COMLEGDE_ENVIRONMENT:?missing COMLEGDE_ENVIRONMENT}"
: "${COMLEGDE_AWS_REGION:?missing COMLEGDE_AWS_REGION}"
: "${COMLEGDE_STORAGE_BUCKET:?missing COMLEGDE_STORAGE_BUCKET}"
: "${COMLEGDE_BACKUP_BUCKET:?missing COMLEGDE_BACKUP_BUCKET}"

export DEBIAN_FRONTEND=noninteractive

PG_VERSION="17"
PG_BIN="/usr/lib/postgresql/${PG_VERSION}/bin"
DATA_MOUNT="/mnt/comledge-data"
DATA_ROOT="${DATA_MOUNT}/comledge"
PGDATA="${DATA_ROOT}/postgres"
PG_CONF="${DATA_ROOT}/postgresql.conf"
PG_HBA="${DATA_ROOT}/pg_hba.conf"
KEYS_DIR="${DATA_ROOT}/keys"
SECRETS_DIR="${DATA_ROOT}/secrets"
DB_NAME="comledge"
MIGRATE_ROLE="comledge_migrate"
APP_ROLE="comledge_app"
DISK_DEVICE="${COMLEGDE_DATA_DISK_DEVICE:-/dev/xvdf}"
DISK_LABEL="comledge-data"

log() { printf '[comledge-bootstrap] %s\n' "$*"; }

# ---------------------------------------------------------------------------
# 1. Packages
# ---------------------------------------------------------------------------
apt-get update -qq
apt-get install -y -qq \
  apt-transport-https \
  ca-certificates \
  curl \
  e2fsprogs \
  gnupg \
  jq \
  openssl \
  unzip \
  xz-utils

if ! command -v aws >/dev/null 2>&1; then
  curl -fsSL "https://awscli.amazonaws.com/awscli-exe-linux-$(uname -m).zip" -o /tmp/awscliv2.zip
  unzip -q /tmp/awscliv2.zip -d /tmp/awscliv2
  /tmp/awscliv2/aws/install --update
  rm -rf /tmp/awscliv2 /tmp/awscliv2.zip
fi

if [ ! -x "${PG_BIN}/postgres" ]; then
  install -d -m 0755 /usr/share/postgresql-common/pgdg
  curl -fsSL https://www.postgresql.org/media/keys/ACCC4CF8.asc \
    -o /usr/share/postgresql-common/pgdg/apt.postgresql.org.asc
  # shellcheck disable=SC1091
  . /etc/os-release
  echo "deb [signed-by=/usr/share/postgresql-common/pgdg/apt.postgresql.org.asc] https://apt.postgresql.org/pub/repos/apt ${VERSION_CODENAME}-pgdg main" \
    >/etc/apt/sources.list.d/pgdg.list
  apt-get update -qq
  # The server package pulls the matching client.
  apt-get install -y -qq "postgresql-${PG_VERSION}"
fi

if ! command -v caddy >/dev/null 2>&1; then
  apt-get install -y -qq debian-keyring debian-archive-keyring
  curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/gpg.key' |
    gpg --dearmor --yes -o /usr/share/keyrings/caddy-stable-archive-keyring.gpg
  curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/debian.deb.txt' |
    tee /etc/apt/sources.list.d/caddy-stable.list >/dev/null
  apt-get update -qq
  apt-get install -y -qq caddy
fi

# The distribution cluster would own port 5432 on the root disk; Comledge runs
# its own cluster on the data disk instead.
systemctl disable --now postgresql >/dev/null 2>&1 || true
pg_dropcluster --stop "${PG_VERSION}" main >/dev/null 2>&1 || true

# ---------------------------------------------------------------------------
# 2. Data disk: persistent PostgreSQL, keys and secrets
# ---------------------------------------------------------------------------
# Lightsail may expose the attached disk as NVMe (e.g. /dev/nvme1n1) instead of
# the requested /dev/xvdf, so discover the non-root block device when the
# configured path does not exist.
resolve_data_disk() {
  local candidate root_source root_disk
  if [ -b "${DISK_DEVICE}" ]; then
    printf '%s' "${DISK_DEVICE}"
    return 0
  fi
  root_source="$(findmnt -n -o SOURCE / 2>/dev/null || true)"
  root_disk="$(lsblk -no PKNAME "${root_source}" 2>/dev/null | head -1 || true)"
  for candidate in /dev/nvme1n1 /dev/nvme2n1 /dev/nvme3n1 /dev/xvdf /dev/xvdb /dev/sdf; do
    [ -b "${candidate}" ] || continue
    [ "$(basename "${candidate}")" = "${root_disk}" ] && continue
    [ "$(lsblk -no TYPE "${candidate}" 2>/dev/null)" = "disk" ] || continue
    printf '%s' "${candidate}"
    return 0
  done
  return 1
}

if ! blkid -L "${DISK_LABEL}" >/dev/null 2>&1; then
  data_device="$(resolve_data_disk)" || {
    echo "could not locate the attached data disk and no ${DISK_LABEL} filesystem exists" >&2
    exit 1
  }
  if blkid "${data_device}" >/dev/null 2>&1; then
    echo "refusing to format ${data_device}: it already contains a filesystem without the ${DISK_LABEL} label" >&2
    exit 1
  fi
  log "formatting ${data_device} as ext4 label ${DISK_LABEL}"
  mkfs.ext4 -F -L "${DISK_LABEL}" "${data_device}"
fi

install -d -m 0755 "${DATA_MOUNT}"
if ! mountpoint -q "${DATA_MOUNT}"; then
  mount -L "${DISK_LABEL}" "${DATA_MOUNT}"
fi
if ! grep -q "LABEL=${DISK_LABEL}" /etc/fstab; then
  echo "LABEL=${DISK_LABEL} ${DATA_MOUNT} ext4 defaults,nofail 0 2" >>/etc/fstab
fi

if ! getent group postgres >/dev/null; then
  groupadd --system postgres
fi
if ! id postgres >/dev/null 2>&1; then
  useradd --system --gid postgres --home-dir /var/lib/postgresql --shell /usr/sbin/nologin postgres
fi
if ! getent group comledge >/dev/null; then
  groupadd --system comledge
fi
if ! id comledge >/dev/null 2>&1; then
  useradd --system --gid comledge --home-dir /opt/comledge --shell /usr/sbin/nologin comledge
fi

install -d -o root -g root -m 0755 "${DATA_ROOT}"
install -d -o postgres -g postgres -m 0700 "${PGDATA}"
install -d -o root -g root -m 0700 "${SECRETS_DIR}"
install -d -o root -g comledge -m 0750 "${KEYS_DIR}"

# ---------------------------------------------------------------------------
# 3. PostgreSQL cluster on the data disk
# ---------------------------------------------------------------------------
if [ ! -s "${PGDATA}/PG_VERSION" ]; then
  log "initializing PostgreSQL ${PG_VERSION} cluster on the data disk"
  runuser -u postgres -- "${PG_BIN}/initdb" \
    -D "${PGDATA}" \
    --auth-local=peer \
    --auth-host=scram-sha-256 \
    --encoding=UTF8 \
    --locale=C
fi

cat >"${PG_CONF}" <<EOF
# Managed by infra/lightsail/scripts/bootstrap-instance.sh. Do not edit by hand.
listen_addresses = 'localhost'
port = 5432
unix_socket_directories = '/var/run/postgresql'
hba_file = '${PG_HBA}'
password_encryption = 'scram-sha-256'
shared_buffers = '128MB'
effective_cache_size = '384MB'
maintenance_work_mem = '64MB'
work_mem = '4MB'
wal_level = 'replica'
EOF

cat >"${PG_HBA}" <<EOF
# Managed by infra/lightsail/scripts/bootstrap-instance.sh.
local   all             postgres                                peer
local   all             all                                     peer
host    all             ${MIGRATE_ROLE}         127.0.0.1/32    scram-sha-256
host    all             ${APP_ROLE}             127.0.0.1/32    scram-sha-256
host    all             all                     127.0.0.1/32    reject
host    all             all                     ::1/128         reject
EOF
chown postgres:postgres "${PG_CONF}" "${PG_HBA}"
chmod 0600 "${PG_CONF}" "${PG_HBA}"

cat >/usr/local/sbin/comledge-postgres-guard.sh <<'EOF'
#!/usr/bin/env bash
set -euo pipefail

if ! mountpoint -q /mnt/comledge-data; then
  echo "comledge data disk is not mounted at /mnt/comledge-data; refusing to start PostgreSQL" >&2
  exit 1
fi
if [ ! -s /mnt/comledge-data/comledge/postgres/PG_VERSION ]; then
  echo "PostgreSQL data directory is missing on the data disk; refusing to start an empty cluster" >&2
  exit 1
fi
EOF
chmod 0755 /usr/local/sbin/comledge-postgres-guard.sh

cat >/etc/systemd/system/comledge-postgres.service <<EOF
[Unit]
Description=Comledge PostgreSQL ${PG_VERSION}
After=network-online.target
Wants=network-online.target
RequiresMountsFor=${DATA_MOUNT}

[Service]
Type=notify
User=postgres
Group=postgres
RuntimeDirectory=postgresql
RuntimeDirectoryMode=2775
ExecStartPre=/usr/local/sbin/comledge-postgres-guard.sh
ExecStart=${PG_BIN}/postgres -D ${PGDATA} -c config_file=${PG_CONF}
ExecReload=/bin/kill -HUP \$MAINPID
KillMode=mixed
KillSignal=SIGINT
TimeoutStopSec=300

[Install]
WantedBy=multi-user.target
EOF

systemctl daemon-reload
systemctl enable --now comledge-postgres.service

for _ in $(seq 1 60); do
  if runuser -u postgres -- "${PG_BIN}/pg_isready" -h /var/run/postgresql -q; then
    break
  fi
  sleep 1
done
if ! runuser -u postgres -- "${PG_BIN}/pg_isready" -h /var/run/postgresql -q; then
  echo "PostgreSQL did not become ready" >&2
  exit 1
fi

# ---------------------------------------------------------------------------
# 4. Generated secrets (persisted on the data disk)
# ---------------------------------------------------------------------------
SECRETS_FILE="${SECRETS_DIR}/postgres.env"
if [ ! -f "${SECRETS_FILE}" ]; then
  log "generating database passwords on the data disk"
  umask 077
  cat >"${SECRETS_FILE}" <<EOF
COMLEGDE_MIGRATE_PASSWORD=$(openssl rand -hex 24)
COMLEGDE_APP_PASSWORD=$(openssl rand -hex 24)
EOF
fi
chmod 0600 "${SECRETS_FILE}"
# shellcheck disable=SC1090
. "${SECRETS_FILE}"

# ---------------------------------------------------------------------------
# 5. Roles, database and grants
# ---------------------------------------------------------------------------
psql_postgres() {
  runuser -u postgres -- "${PG_BIN}/psql" -v ON_ERROR_STOP=1 -q "$@"
}

psql_postgres <<EOF
DO \$\$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = '${MIGRATE_ROLE}') THEN
    CREATE ROLE ${MIGRATE_ROLE} LOGIN;
  END IF;
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = '${APP_ROLE}') THEN
    CREATE ROLE ${APP_ROLE} LOGIN;
  END IF;
END
\$\$;
ALTER ROLE ${MIGRATE_ROLE} PASSWORD '${COMLEGDE_MIGRATE_PASSWORD}';
ALTER ROLE ${APP_ROLE} PASSWORD '${COMLEGDE_APP_PASSWORD}';
EOF

if ! psql_postgres -tAc "SELECT 1 FROM pg_database WHERE datname = '${DB_NAME}'" | grep -q 1; then
  psql_postgres -c "CREATE DATABASE ${DB_NAME} OWNER ${MIGRATE_ROLE}"
fi

psql_postgres -d "${DB_NAME}" <<EOF
CREATE EXTENSION IF NOT EXISTS pg_trgm;
ALTER DATABASE ${DB_NAME} OWNER TO ${MIGRATE_ROLE};
REVOKE ALL ON SCHEMA public FROM PUBLIC;
GRANT CONNECT ON DATABASE ${DB_NAME} TO ${APP_ROLE};
GRANT ALL ON SCHEMA public TO ${MIGRATE_ROLE};
GRANT USAGE ON SCHEMA public TO ${APP_ROLE};
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO ${APP_ROLE};
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO ${APP_ROLE};
ALTER DEFAULT PRIVILEGES FOR ROLE ${MIGRATE_ROLE} IN SCHEMA public
  GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO ${APP_ROLE};
ALTER DEFAULT PRIVILEGES FOR ROLE ${MIGRATE_ROLE} IN SCHEMA public
  GRANT USAGE, SELECT ON SEQUENCES TO ${APP_ROLE};
EOF

# ---------------------------------------------------------------------------
# 6. JWT signing keys (persisted on the data disk)
# ---------------------------------------------------------------------------
generate_keys() {
  local dir="$1"
  if [ -f "${dir}/private_access.pem" ] &&
    [ -f "${dir}/public_access.pem" ] &&
    [ -f "${dir}/private_refresh.pem" ] &&
    [ -f "${dir}/public_refresh.pem" ]; then
    return 0
  fi
  log "generating JWT signing keys on the data disk"
  openssl genrsa -out "${dir}/private_access.pem" 2048
  openssl rsa -in "${dir}/private_access.pem" -pubout -out "${dir}/public_access.pem"
  openssl genrsa -out "${dir}/private_refresh.pem" 2048
  openssl rsa -in "${dir}/private_refresh.pem" -pubout -out "${dir}/public_refresh.pem"
}
generate_keys "${KEYS_DIR}"
chown -R root:comledge "${KEYS_DIR}"
find "${KEYS_DIR}" -type d -exec chmod 0750 {} +
chmod 0640 "${KEYS_DIR}"/private_access.pem "${KEYS_DIR}"/private_refresh.pem
chmod 0644 "${KEYS_DIR}"/public_access.pem "${KEYS_DIR}"/public_refresh.pem

# ---------------------------------------------------------------------------
# 7. Runtime directories and configuration
# ---------------------------------------------------------------------------
install -d -o comledge -g comledge -m 0755 /opt/comledge
install -d -o root -g root -m 0755 /etc/comledge
install -d -o caddy -g caddy -m 0750 /var/log/caddy

if [ ! -f /etc/comledge/api.env ]; then
  cat >/etc/comledge/api.env <<EOF
ENVIRONMENT=${COMLEGDE_ENVIRONMENT}
SERVICE_NAME=comledge-api
PORT=8000
PAGINATOR_LIMIT_DEFAULT=10
ALLOWED_ORIGINS=https://${COMLEGDE_APP_DOMAIN}
ACCESS_TOKEN_TTL=15m
REFRESH_TOKEN_TTL=720h
JWT_ACCESS_PRIVATE_KEY_PATH=${KEYS_DIR}/private_access.pem
JWT_ACCESS_PUBLIC_KEY_PATH=${KEYS_DIR}/public_access.pem
JWT_REFRESH_PRIVATE_KEY_PATH=${KEYS_DIR}/private_refresh.pem
JWT_REFRESH_PUBLIC_KEY_PATH=${KEYS_DIR}/public_refresh.pem
STORAGE_PROVIDER=s3
STORAGE_BUCKET=${COMLEGDE_STORAGE_BUCKET}
STORAGE_REGION=${COMLEGDE_AWS_REGION}
STORAGE_FORCE_PATH_STYLE=false
STORAGE_UPLOAD_URL_TTL=15m
STORAGE_DOWNLOAD_URL_TTL=15m
STORAGE_MAX_UPLOAD_BYTES=10485760
ABANDONED_UPLOAD_TTL=1h
INLINE_IMAGE_ORPHAN_TTL=168h
ABANDONED_UPLOAD_POLL_INTERVAL=15m
ABANDONED_UPLOAD_BATCH_SIZE=100
EOF
fi
chown root:comledge /etc/comledge/api.env
chmod 0640 /etc/comledge/api.env

cat >/etc/comledge/db.env <<EOF
DB_HOST=127.0.0.1
DB_PORT=5432
DB_NAME=${DB_NAME}
DB_USER=${APP_ROLE}
DB_PASS=${COMLEGDE_APP_PASSWORD}
DB_SSLMODE=disable
EOF
chown root:comledge /etc/comledge/db.env
chmod 0640 /etc/comledge/db.env

if [ ! -f /etc/comledge/storage.env ]; then
  cat >/etc/comledge/storage.env <<'EOF'
# Create the access key for the runtime IAM user after `terraform apply` and
# fill both pairs below, then restart the API and the backup timer.
STORAGE_ACCESS_KEY_ID=
STORAGE_SECRET_ACCESS_KEY=
AWS_ACCESS_KEY_ID=
AWS_SECRET_ACCESS_KEY=
EOF
fi
chown root:comledge /etc/comledge/storage.env
chmod 0640 /etc/comledge/storage.env

if [ ! -f /etc/comledge/backup.env ]; then
  cat >/etc/comledge/backup.env <<EOF
BACKUP_BUCKET=${COMLEGDE_BACKUP_BUCKET}
AWS_REGION=${COMLEGDE_AWS_REGION}
EOF
fi
chown root:comledge /etc/comledge/backup.env
chmod 0640 /etc/comledge/backup.env

# ---------------------------------------------------------------------------
# 8. API service
# ---------------------------------------------------------------------------
cat >/etc/systemd/system/comledge-api.service <<'EOF'
[Unit]
Description=Comledge API
After=network-online.target comledge-postgres.service
Wants=network-online.target
Requires=comledge-postgres.service

[Service]
Type=simple
User=comledge
Group=comledge
WorkingDirectory=/opt/comledge/current
EnvironmentFile=/etc/comledge/api.env
EnvironmentFile=-/etc/comledge/db.env
EnvironmentFile=-/etc/comledge/storage.env
# Runs as root to read /etc/comledge/first-admin.env (0600). It is a no-op once
# an active superadmin exists. Installed by deploy-release.sh.
ExecStartPre=+/usr/local/bin/comledge-bootstrap-admin
ExecStart=/opt/comledge/current/comledge-api
Restart=always
RestartSec=3
NoNewPrivileges=true
PrivateTmp=true

[Install]
WantedBy=multi-user.target
EOF

# ---------------------------------------------------------------------------
# 9. PostgreSQL backup script and timer
# ---------------------------------------------------------------------------
cat >/usr/local/sbin/comledge-pg-backup.sh <<'EOF'
#!/usr/bin/env bash
set -euo pipefail

if [[ "${EUID}" -ne 0 ]]; then
  echo "comledge-pg-backup.sh must run as root" >&2
  exit 1
fi

set -a
. /etc/comledge/backup.env
if [ -f /etc/comledge/storage.env ]; then
  . /etc/comledge/storage.env
fi
set +a

: "${BACKUP_BUCKET:?missing BACKUP_BUCKET}"
: "${AWS_REGION:?missing AWS_REGION}"

stamp="$(date -u +%Y%m%dT%H%M%SZ)"
work="$(mktemp -d)"
chown postgres:postgres "${work}"
trap 'rm -rf "${work}"' EXIT

runuser -u postgres -- /usr/lib/postgresql/17/bin/pg_dump \
  -Fc --no-owner --no-privileges -d comledge -f "${work}/comledge-${stamp}.dump"

aws s3 cp \
  "${work}/comledge-${stamp}.dump" \
  "s3://${BACKUP_BUCKET}/postgres/comledge-${stamp}.dump" \
  --region "${AWS_REGION}" \
  --only-show-errors

echo "uploaded s3://${BACKUP_BUCKET}/postgres/comledge-${stamp}.dump"
EOF
chmod 0750 /usr/local/sbin/comledge-pg-backup.sh

cat >/etc/systemd/system/comledge-pg-backup.service <<'EOF'
[Unit]
Description=Comledge PostgreSQL backup to S3
After=comledge-postgres.service
Requires=comledge-postgres.service

[Service]
Type=oneshot
ExecStart=/usr/local/sbin/comledge-pg-backup.sh
EOF

cat >/etc/systemd/system/comledge-pg-backup.timer <<'EOF'
[Unit]
Description=Daily Comledge PostgreSQL backup to S3

[Timer]
OnCalendar=*-*-* 04:15:00 UTC
Persistent=true
RandomizedDelaySec=300

[Install]
WantedBy=timers.target
EOF

# ---------------------------------------------------------------------------
# 10. Caddy reverse proxy
# ---------------------------------------------------------------------------
{
  echo "COMLEGDE_APP_DOMAIN=${COMLEGDE_APP_DOMAIN}"
  echo "COMLEGDE_TLS_EMAIL=${COMLEGDE_TLS_EMAIL:-}"
} >/etc/caddy/caddy.env
chmod 0644 /etc/caddy/caddy.env

if [ -n "${COMLEGDE_TLS_EMAIL:-}" ]; then
  cat >/etc/caddy/Caddyfile <<'EOF'
{
	email {$COMLEGDE_TLS_EMAIL}
}

{$COMLEGDE_APP_DOMAIN} {
	encode zstd gzip

	header {
		-Server
		X-Content-Type-Options "nosniff"
		Referrer-Policy "strict-origin-when-cross-origin"
	}

	handle /api/* {
		reverse_proxy 127.0.0.1:8000
	}

	handle /assets/* {
		root * /opt/comledge/current/web
		header Cache-Control "public, max-age=31536000, immutable"
		file_server
	}

	handle {
		root * /opt/comledge/current/web
		try_files {path} /index.html
		header Cache-Control "no-cache"
		file_server
	}

	log {
		output file /var/log/caddy/comledge-access.log {
			roll_size 25MiB
			roll_keep 10
			roll_keep_for 720h
		}
		format json
	}
}
EOF
else
  cat >/etc/caddy/Caddyfile <<'EOF'
{$COMLEGDE_APP_DOMAIN} {
	encode zstd gzip

	header {
		-Server
		X-Content-Type-Options "nosniff"
		Referrer-Policy "strict-origin-when-cross-origin"
	}

	handle /api/* {
		reverse_proxy 127.0.0.1:8000
	}

	handle /assets/* {
		root * /opt/comledge/current/web
		header Cache-Control "public, max-age=31536000, immutable"
		file_server
	}

	handle {
		root * /opt/comledge/current/web
		try_files {path} /index.html
		header Cache-Control "no-cache"
		file_server
	}

	log {
		output file /var/log/caddy/comledge-access.log {
			roll_size 25MiB
			roll_keep 10
			roll_keep_for 720h
		}
		format json
	}
}
EOF
fi

install -d -m 0755 /etc/systemd/system/caddy.service.d
cat >/etc/systemd/system/caddy.service.d/comledge.conf <<'EOF'
[Service]
EnvironmentFile=/etc/caddy/caddy.env
EOF

systemctl daemon-reload
systemctl enable caddy comledge-api.service comledge-pg-backup.timer >/dev/null
systemctl restart caddy
# Start the timer now, not only at boot, so a recreated instance resumes backups
# without waiting for a reboot. The first run needs S3 credentials in
# /etc/comledge/storage.env; the runbook covers the verification backup.
systemctl start comledge-pg-backup.timer

log "bootstrap complete"
log "next: create the IAM access key for ${COMLEGDE_STORAGE_BUCKET} and fill /etc/comledge/storage.env"
log "then deploy a release with infra/lightsail/runtime/scripts/deploy-release.sh"
