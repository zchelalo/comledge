# Comledge

Nx monorepo for an enterprise documentation platform.

This initial iteration contains only the project scaffold:

- `apps/api`: Go 1.27.1 monolith running in Docker.
- `apps/web`: React/Vite SPA running on the host.
- `apps/web-e2e`: reserved space for Playwright.
- `.docker/compose.yml`: API, PostgreSQL y Adminer.

It does not include articles, authentication, permissions, domain logic, or migrations yet.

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

Start the complete backend (API, PostgreSQL, and Adminer):

```bash
pnpm nx serve api
```

JWT keys are generated automatically on the first API start. To generate them manually:

```bash
pnpm nx run api:keys
```

The API container applies pending migrations before starting. Seed the local administrator and example catalog data once the database is available:

```bash
pnpm nx run api:seed
```

The local administrator credentials are `admin@example.com` / `change-me`. The seed is idempotent and is disabled when `ENVIRONMENT=production`.

The API runs at `http://localhost:8000` and Adminer at `http://localhost:8080`.

Start the web app on the host:

```bash
pnpm nx serve web
```

The SPA runs at `http://localhost:5173`.

Other commands:

```bash
pnpm nx run api:down
pnpm nx run api:logs
pnpm nx run api:migrate
pnpm nx run api:migrate-down
pnpm nx run-many -t lint,typecheck,build
pnpm nx show projects
```

The API test target runs the race detector:

```bash
pnpm nx run api:test
```

## Structure

The API is a modular monolith. The `auth`, `user`, and `article` modules only have reserved space; they do not contain an implementation yet.

See the [architecture guidelines](docs/guidelines/) and the [local runbook](docs/runbooks/local-urls.md).
