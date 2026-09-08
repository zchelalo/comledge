# Go: modular monolith

The API is a single Go process. `internal/modules` separates domain ownership; the modules are not microservices.

- Modules must not import other modules.
- Future composition will live in `pkg/bootstrap`.
- Adapters translate HTTP and persistence concerns; the domain must not know about those details.
- Migrations will be managed with `golang-migrate` when the first schema exists.
- PostgreSQL enum values must not be hardcoded in Go. Use the matching typed constants from `pkg/enums`.
- Every new or changed PostgreSQL enum must update `pkg/enums` in the same change.
- Do not add logic to a scaffold just to fill directories.
