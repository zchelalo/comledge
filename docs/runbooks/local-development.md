# Local development

## Host requirements

The API race tests require a C compiler because Go's race detector uses cgo. On
Ubuntu, install it with:

```bash
sudo apt-get update
sudo apt-get install -y build-essential
```

Verify the toolchain:

```bash
gcc --version
CGO_ENABLED=1 go test -race ./...
```

Also install the dependencies from the [README](../../README.md), including
Docker Compose:

```bash
corepack enable
corepack prepare pnpm@10.15.0 --activate
pnpm install
```

## Start the stack

Start the API and the web dev server in parallel:

```bash
pnpm dev
```

This runs `nx run-many -t serve --projects=api,web --parallel=2`. The two servers
start independently; Vite can be ready before the API.

To run them separately:

```bash
pnpm nx serve api
pnpm nx serve web
```

## Backend

`pnpm nx serve api` requires `api:env` and `api:keys`, then starts the `api`
Compose service with `--build`. Compose starts PostgreSQL, MinIO, the one-shot
`minio-init` bucket setup, and the API. Adminer is not in that dependency set:

```bash
docker compose --env-file apps/api/.env -f .docker/compose.yml up -d adminer
```

The entrypoint waits for PostgreSQL, applies pending migrations with
`golang-migrate`, and starts Air for live reload. The API listens on
`http://localhost:8000`.

`api:env` copies `apps/api/.env.example` to `apps/api/.env` only when the file is
missing. `api:keys` generates the four JWT key files under `apps/api/keys` when
any of them is absent. Both files are local and must not be committed.

## Web

`pnpm nx serve web` runs Vite on the host at `http://localhost:5173` and proxies
`/api` to `http://127.0.0.1:8000`. The SPA runs outside Docker to keep the
development loop fast.

## Migrations and seed

The API container applies pending migrations on every start. Manual commands:

```bash
pnpm nx run api:migrate
pnpm nx run api:migrate-down
```

`api:migrate` builds the API image, starts PostgreSQL, and runs the migration
container. `api:migrate-down` reverts **one** migration and can destroy data;
use it only on a local database you can discard.

Seed the local administrator and example catalog data:

```bash
pnpm nx run api:seed
```

The seed depends on `api:env` and `api:migrate`. It is idempotent, uses
`apps/api/internal/db/seeds/local.sql`, and refuses to run when
`ENVIRONMENT=production`.

## Local object storage

`pnpm nx serve api` starts MinIO and creates the private
`comledge-local-files` bucket. The API signs browser uploads against
`http://localhost:9000` while it accesses MinIO internally through the Docker
network. The default console is available at `http://localhost:9001` with the
development credentials from `apps/api/.env.example`.

Production uses the same S3-compatible adapter. Leave `STORAGE_ENDPOINT` and
`STORAGE_PUBLIC_ENDPOINT` empty, set the AWS region and bucket, disable path
style, and provide credentials through the AWS default credential chain.

## Tests and validation

Run the API race tests from the repository root:

```bash
pnpm nx run api:test
```

Frontend unit tests, type checking, and lint use Vitest, `tsc`, and Biome:

```bash
pnpm nx test web
pnpm nx typecheck web
pnpm nx lint web
```

Workspace validation runs every project that declares the target:

```bash
pnpm nx run-many -t lint,typecheck,build,test
```

The API contributes `lint`, `build`, `test`, and an explicit
`test-integration` target. `infra` contributes `lint` and a fast `test`; its
stateful Docker/PostgreSQL suites run explicitly with
`pnpm nx run infra:test-integration`. `web-e2e` contributes `lint` and
`typecheck` in addition to its separate `e2e` target.

Playwright is separate from `test`. It starts Vite through
`apps/web-e2e/playwright.config.ts`, and reuses an existing server when one is
already listening:

```bash
pnpm nx run web-e2e:e2e
```

The suite does not start the API. Start `pnpm nx serve api` first for flows that
need the backend. To run one spec:

```bash
pnpm nx run web-e2e:e2e -- tests/article-resources.spec.ts
```

## Logs and shutdown

```bash
pnpm nx run api:logs
pnpm nx run api:down
```

`api:down` stops the Compose services. It does not delete the named volumes, so
database, MinIO objects, and Go caches survive.

## Nx behavior

Targets, task dependencies, caching, and affected selection are documented in
[`docs/guidelines/nx-workspace.md`](../guidelines/nx-workspace.md).

## Jenkins required check

`main` requires the `continuous-integration/jenkins/pr-head` status from
Jenkins before pull requests can merge. Jenkins runs full validation for every
pull request and publishes `continuous-integration/jenkins/branch` for `main`.
The GitHub Actions CI workflow was retired; the manual `Deploy production`
workflow remains until a Jenkins replacement is implemented and validated.

Before changing required checks, verify with a temporary PR not intended to
merge:

1. Open the PR with a recognizable temporary failure. Confirm the merge is
   blocked while the Jenkins check is missing or pending and after Jenkins
   reports failure.
2. Push a follow-up commit that removes only the failure. Confirm the same
   check reports success for the new head SHA and the PR becomes mergeable.
3. Close the PR without merging and confirm no `comledge-int-*` containers
   remain.

### Recorded evidence

- 2026-12-15, PR [#30](https://github.com/zchelalo/comledge/pull/30):
  `continuous-integration/jenkins/pr-head` kept `mergeStateStatus=BLOCKED`
  while pending and became `CLEAN` after Jenkins passed for commit
  `c94495520303d95cc91b52417d8be35d8bd15bce`. The merged `main` commit
  `ba972058bfbc512a7268a92a8e33bddd6009fb67` published
  `continuous-integration/jenkins/branch` as `success`.
- 2026-12-15, PR [#31](https://github.com/zchelalo/comledge/pull/31):
  temporary PR confirmed `mergeStateStatus=BLOCKED` with the Jenkins check
  missing, pending and failed (`error`); it was closed without merging.
- Historical webhook smoke, PR
  [#25](https://github.com/zchelalo/comledge/pull/25):
  - red commit `0e20416629fce1c3878e27d3a9b318c0ea3136fa` published
    `continuous-integration/jenkins/pr-head` as failed after
    `INTENTIONAL_JENKINS_WEBHOOK_SMOKE_FAILURE`;
  - green commit `aac8d0d7d279684a045934e581cb5f95869a1ce3` published the same
    check context as successful, with webhook deliveries returning HTTP 200
    and no disposable `comledge-int-*` containers left behind.
