# ADR 0001: Nx monorepo and modular monolith

## Decision

The project uses a single Nx/pnpm repository. The API is a modular Go monolith and runs in Docker during development. The React/Vite web app runs on the host to preserve a fast development cycle.

Submodules and microservices are not used. PostgreSQL runs in Docker, and migrations are executed with `golang-migrate`. The API container applies pending migrations on start, and production releases run them during deployment.

## Invariants

- The UI is not an authorization boundary.
- Domains are not shared between Go modules.
- Nx is the development interface; no Makefile is added.
