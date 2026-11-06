# Comledge

Nx monorepo for an enterprise documentation platform.

`apps/api` is a modular Go monolith, `apps/web` is a React/Vite SPA, and
`apps/web-e2e` contains the Playwright suite. `infra` holds the Lightsail and
Terraform assets.

The platform already covers authentication, users, roles and permissions, article
types and levels, article versions and publication, Markdown import and exports,
private attachments, external links, collections, and ACL-filtered search.
Workflows, custom fields, and multi-tenancy are not implemented. The authoritative
capability matrix is
[`docs/architecture/implementation-status.md`](docs/architecture/implementation-status.md).

## Requirements

- Node.js 24
- pnpm 10 (install with Corepack if it is not available)
- Go 1.27.1
- `build-essential` (required for Go race tests)
- Docker Compose

```bash
corepack enable
corepack prepare pnpm@10.15.0 --activate
pnpm install
```

On Ubuntu, install the C toolchain required by `go test -race`:

```bash
sudo apt-get update
sudo apt-get install -y build-essential
```

## Development

Start the API and the web dev server together:

```bash
pnpm dev
```

They start in parallel; Nx does not wait for the API to be ready before starting
Vite. To run them separately:

```bash
pnpm nx serve api
pnpm nx serve web
```

`pnpm nx serve api` creates `apps/api/.env` and the JWT keys when they are
missing, then starts the API, PostgreSQL, and MinIO through Docker Compose. The
container applies pending migrations before Air starts the server. Adminer is
not part of that service selection; start it explicitly when needed:

```bash
docker compose --env-file apps/api/.env -f .docker/compose.yml up -d adminer
```

To generate the JWT keys manually:

```bash
pnpm nx run api:keys
```

Seed the local administrator and example catalog data once the database is
available:

```bash
pnpm nx run api:seed
```

The local administrator credentials are `admin@example.com` / `change-me`. The
seed is idempotent and is disabled when `ENVIRONMENT=production`.

Services:

- Web: `http://localhost:5173`
- API: `http://localhost:8000`
- PostgreSQL: `localhost:5432`
- Adminer: `http://localhost:8080`
- MinIO S3 API: `http://localhost:9000`
- MinIO console: `http://localhost:9001`

Other commands:

```bash
pnpm nx run api:down
pnpm nx run api:logs
pnpm nx run api:migrate
pnpm nx run api:migrate-down
pnpm nx run-many -t lint,typecheck,build,test
pnpm nx run web-e2e:e2e
pnpm nx show projects
```

`run-many` includes `infra`; use `--projects=api,web` to validate only the
applications.

The API test target runs the race detector:

```bash
pnpm nx run api:test
```

Playwright starts Vite from `apps/web-e2e/playwright.config.ts` but does not
start the API.

## Structure

- `apps/api/internal/modules`: `article`, `audit`, `auth`, and `user` business
  modules.
- `apps/web/src/modules`: `article`, `auth`, and `user` frontend modules.
- `docs`: product, architecture, guidelines, ADRs, and runbooks.
- `infra`: Lightsail bootstrap, runtime scripts, and Terraform.
- `.docker/compose.yml`: API, PostgreSQL, MinIO, and Adminer.

See the [Nx workspace guide](docs/guidelines/nx-workspace.md), the
[architecture guidelines](docs/guidelines/), and the
[local runbook](docs/runbooks/local-development.md).
