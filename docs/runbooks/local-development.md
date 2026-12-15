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

## Jenkins webhook smoke

Before changing branch protection or retiring GitHub Actions, verify the
Jenkins pull-request webhook with an intentional failure and a follow-up fix:

1. Push a commit containing a recognizable temporary failure after PostgreSQL
   is ready in the `API integration tests` stage.
2. Confirm the GitHub webhook deliveries for the PR opening and update return
   `200`, and that Jenkins publishes `continuous-integration/jenkins/pr-head`
   as a failed commit status for that exact head SHA.
3. Confirm the disposable PostgreSQL container for that build was removed.
4. Push a second commit that removes only the temporary failure. Confirm a new
   webhook delivery triggers a full Jenkins build that publishes the same check
   context as successful for the new head SHA.
5. Record the PR, SHA, Jenkins build, check status, and webhook delivery links
   below before merging. Do not change required checks or disable GitHub Actions
   as part of this smoke.

### Recorded smoke evidence

Verified 2026-12-15 with GitHub Actions left enabled and no branch protection
changes:

- PR: <https://github.com/zchelalo/comledge/pull/25>
- Red commit `0e20416629fce1c3878e27d3a9b318c0ea3136fa`:
  - webhook delivery
    [`3859666548371234816`](https://github.com/zchelalo/comledge/settings/hooks/725101927/deliveries/3859666548371234816)
    (`pull_request` / `opened`, HTTP 200);
  - Jenkins build [#1](http://127.0.0.1:18743/job/comledge/job/PR-25/1/display/redirect)
    finished `FAILURE` after `INTENTIONAL_JENKINS_WEBHOOK_SMOKE_FAILURE`;
  - GitHub check `continuous-integration/jenkins/pr-head` was red/failed for
    that SHA, and the disposable PostgreSQL container was removed by both the
    trap and post cleanup.
- Green commit `aac8d0d7d279684a045934e581cb5f95869a1ce3` (removed only the
  temporary failure):
  - webhook delivery
    [`3859668050309644288`](https://github.com/zchelalo/comledge/settings/hooks/725101927/deliveries/3859668050309644288)
    (`pull_request` / `synchronize`, HTTP 200);
  - Jenkins build [#2](http://127.0.0.1:18743/job/comledge/job/PR-25/2/display/redirect)
    finished `SUCCESS`;
  - the same check context published success for the new SHA, with no
    `comledge-int-*` containers left behind.
