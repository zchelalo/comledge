# Nx workspace

Nx is the development interface for this repository. It discovers the projects,
runs their targets, resolves task dependencies, and caches results. Go, Docker,
Vite, TypeScript, Vitest, Playwright, and the infrastructure scripts remain the
tools that execute the real work.

`pnpm` installs JavaScript dependencies and provides the `nx` binary. Running Nx
through `pnpm` keeps the version pinned by the workspace.

## Layers

| Layer | Responsibility |
|---|---|
| pnpm | Install dependencies and expose the `nx` binary. |
| Nx | Organize projects and targets, order tasks, and cache results. |
| Project tooling | Build, test, lint, serve, and validate each project. |
| CI | Select affected projects or validate all of them before a release. |

Nx does not replace any project tool. `web:build` ultimately runs the scripts in
`apps/web/package.json`, and `api:build` runs `go build`.

## Projects

| Project | Root | Kind | Notes |
|---|---|---|---|
| `api` | `apps/api` | Go monolith | Runs in Docker during development. |
| `web` | `apps/web` | React/Vite SPA | Runs on the host during development. |
| `web-e2e` | `apps/web-e2e` | Playwright suite | Starts Vite, but not the API. |
| `infra` | `infra` | Scripts and Terraform checks | Depends on `api` for affected calculations. |

`pnpm-workspace.yaml` only lists `apps/web` and `apps/web-e2e`, because they are
JavaScript packages. Nx also manages `api` and `infra`, which have no
`package.json`.

Inspect the effective configuration before assuming what a target does:

```bash
pnpm nx show projects
pnpm nx show project api
pnpm nx graph
```

`nx show project` merges `project.json` with plugin inference. The file on disk is
not always the full configuration.

## Targets

A target is a named task on a project. Most explicit targets in this repository
use `nx:run-commands`, which runs a shell command and records its working
directory and outputs.

| Project | Explicit targets |
|---|---|
| `api` | `env`, `keys`, `migrate`, `migrate-down`, `seed`, `serve`, `down`, `logs`, `build`, `sqlc`, `test`, `test-integration`, `lint` |
| `web` | `serve`, `build`, `test`, `lint`, `typecheck` |
| `web-e2e` | `e2e` |
| `infra` | `test`, `lint` |

`api:build` produces both `comledge-api` and `comledge-bootstrap-admin`; deploys
reuse that target instead of compiling the admin binary themselves. `api:lint`
runs `gofmt` and `go vet`. `api:test` runs the unit suite and skips
integration tests through the `integration` build tag. `api:test-integration`
requires `COMLEDGE_TEST_DATABASE_URL`, runs with `-count=1`, and is never
cached: a missing database must fail instead of passing a skipped suite.
`infra:test` and `web-e2e:e2e` are also uncached because they depend on Docker,
PostgreSQL, or a live Vite server.

The plugins also infer targets. For `web`, the JavaScript plugin exposes the
`dev`, `preview`, and `format` package scripts as Nx targets, and the Vite plugin
adds static-serving and build helper targets. Explicit targets win when names
collide, which is why `web:build` runs `tsc -b && vite build` instead of plain
`vite build`.

`nx test api` and `nx run api:test` select the same target.

## Task and project dependencies

Task dependencies are declared with `dependsOn`:

- `api:serve` depends on `api:env` and `api:keys`.
- `api:migrate` and `api:migrate-down` depend on `api:env`.
- `api:seed` depends on `api:env` and `api:migrate`.

The `^` prefix used in inputs is different: `^production` means the `production`
inputs of the projects this project depends on. It does not order task execution
on its own; `dependsOn` does that.

Project dependencies are declared explicitly. `infra` lists
`implicitDependencies: ["api"]`, so a change in the API can mark `infra` as
affected. Nx cannot infer this from an import because the relationship is
operational.

Nx does **not** know that `web` calls the API over HTTP. There is no project edge
between them, so a change to an HTTP contract does not automatically mark `web`
as affected.

Tags such as `scope:api` and `type:app` are classifications. They do not enforce
import boundaries on their own; this workspace has no Nx module-boundary lint
rule configured.

## Cache

`nx.json` enables the cache for `build`, `lint`, `typecheck`, and `test`. It
disables it for `serve`, because a long-running server is not a reusable
artifact. `infra:test`, `api:test-integration` and `web-e2e:e2e` also set
`cache: false` because they depend on Docker, a database, or a live server.
Targets without a cache setting, such as `migrate`, `seed`, `keys`, `down`,
`logs`, and `sqlc`, are not cached.

The cache is local to `.nx/cache`, which Git ignores. No remote cache or Nx Cloud
is configured, so results are not shared between machines or CI runners.

A cache hit requires the same target, arguments, and inputs. Inputs are defined
in `nx.json`:

- `default`: every file under the project root plus `sharedGlobals`.
- `sharedGlobals`: `pnpm-lock.yaml`, `biome.json`, `tsconfig.base.json`, `.nvmrc`
  and the root `.env.example`.
- `production`: `default` without `*.spec.*`, `*.test.*` and `*_test.go`.

`production` excludes test files for both toolchains, so changing an API test
invalidates `lint` and `test` but not `build`. Tests still hash their own
`default` inputs.

Cached outputs include `api:build` (`apps/api/bin`), `api:sqlc`, and `web:build`
(`apps/web/dist`). The cache can also store terminal output for tasks that do not
produce artifacts, such as lint and tests.

The hash only covers declared inputs. A change in Docker images, a database
state, or an external service can produce a stale result that Nx cannot detect.
Every task that depends on external state must remain deterministic or be run
with `--skip-nx-cache`.

```bash
pnpm nx test api --skip-nx-cache
pnpm nx reset
```

## Plugins

| Plugin | Effect |
|---|---|
| `@nx/js/typescript` | TypeScript project integration and package-script targets. `typecheck` inference is disabled because `web` declares its own. |
| `@nx/vite/plugin` | Vite inference with the `build`, `test`, `serve`, and `typecheck` names used by this workspace. |
| `@nx/playwright/plugin` | Playwright inference with the `e2e` target name and optional atomized CI targets. |

The Playwright plugin also generates `e2e-ci` targets that split specs for CI.
This workspace does not use them: the explicit `e2e` target runs Playwright
directly, starts Vite through `playwright.config.ts`, and leaves the API to the
caller.

## Affected versus run-many

`affected` compares Git revisions, walks the project graph, and runs targets only
for projects touched by the change:

```bash
pnpm nx affected -t lint,typecheck,build,test --base=origin/main --head=HEAD
```

`run-many` ignores changes and selects every project that declares the requested
targets:

```bash
pnpm nx run-many -t lint,typecheck,build,test
```

That selection includes `api`, `web`, and `infra`. `api` has no `typecheck`
target, and `web-e2e` only declares `e2e`, so neither is selected by that command.
To limit a full run to the applications:

```bash
pnpm nx run-many -t lint,typecheck,build,test --projects=api,web
```

`web-e2e:e2e` is always a separate command. `test` does not include it.

The `pnpm dev` script starts the API and the web dev server in parallel with
`serve`. It does not wait for the API to become ready.

## Common commands

```bash
# Development
pnpm dev
pnpm nx serve api
pnpm nx serve web

# Single project validation
pnpm nx test api
pnpm nx lint web
pnpm nx typecheck web
pnpm nx build web

# Workspace validation
pnpm nx run-many -t lint,typecheck,build,test
pnpm nx affected -t lint,test --base=origin/main --head=HEAD

# Browser tests
pnpm nx run web-e2e:e2e

# Discovery
pnpm nx show projects
pnpm nx show project web
pnpm nx graph
```

The API targets that manage Docker, migrations, and data are documented in
[`docs/runbooks/local-development.md`](../runbooks/local-development.md).
Production validation and release steps are in
[`docs/runbooks/production-lightsail.md`](../runbooks/production-lightsail.md).

## Configuration limits

- `api:serve` and `web:serve` are independent processes. Their readiness is not
  coordinated.
- Migrations run inside the API container entrypoint, not through a task
  dependency of `api:serve`.
- Adminer is a Compose service that `api:serve` does not start.
- CI uses `affected`, while the deploy workflow validates all projects with
  `--skip-nx-cache`.
- No target runs automatically on install or commit; Nx is invoked explicitly.
