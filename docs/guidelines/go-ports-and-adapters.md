# Go: modular monolith

The API is a single Go process. `internal/modules` separates domain ownership; the modules are not microservices.

- Modules must not import other modules.
- Future composition will live in `pkg/bootstrap`.
- Adapters translate HTTP and persistence concerns; the domain must not know about those details.
- Migrations will be managed with `golang-migrate` when the first schema exists.
- PostgreSQL enum values must not be hardcoded in Go. Use the matching typed constants from `pkg/enums`.
- Every new or changed PostgreSQL enum must update `pkg/enums` in the same change.
- Business modules are `auth`, `user`, `article`, and `audit`; `internal/shared` is technical infrastructure only.
- A module may use its own `domain` and `ports`, but must not import another business module.
- PostgreSQL queries belong to the owning module at `adapters/persistence/postgres/queries` and are generated with sqlc into `internal/db/sqlc/<module>`.
- A query must implement a port method or support the persistence adapter for that module; do not create a shared SQL query package.
- Do not add logic to a scaffold just to fill directories.

## Formatting and errors

- Leave a blank line between every top-level function, method, type, interface, and compile-time interface assertion. `gofmt` does not add these blank lines automatically.
- Format function calls and composite literals with three or more arguments or fields on multiple lines, with one argument or field per line. `gofmt` does not wrap long calls automatically; do not recompress them. Generated sqlc code is exempt.
- Persistence adapters must not expose raw `pgx`, `pgconn`, driver, or other infrastructure errors through a port.
- Do not use `fmt.Errorf` as the public error returned by a persistence adapter. It may be used internally only when the resulting error is immediately translated into the application's typed error contract.
- Translate database errors with `internal/db/pgerrors.Map`, preserving the original cause for logging and `errors.Is`/`errors.As`.
- Use the typed port errors for expected not-found conditions. Updates using `:execrows` must treat zero affected rows as the corresponding not-found error.
- Use `apperror.ErrMapping` for invalid or inconsistent persisted data encountered during rehydration. This is an internal error, not invalid client input.
- Use typed invalid-argument errors for invalid limits, cursors, and other adapter inputs; do not return an unclassified formatting error.
- HTTP adapters and routers must translate application errors with `response.WriteAppError`. Never serialize `err.Error()` directly to clients, because it may contain infrastructure details.
- Preserve error causes internally while exposing only the safe `Code` and `Message` defined by the application error.

## Application logging

- Application use cases must obtain their logger with `middleware.LoggerFrom(ctx)` and log structured stages, following the `expense-control` pattern.
- Use `Warn` for expected invalid input, authentication failure, not-found, and authorization denial; use `Error` for unexpected port, transaction, audit, or infrastructure failures; use `Info` for successful business milestones.
- Every meaningful failure branch must include a stable `stage` field. Include safe identifiers such as `actor_id`, `article_id`, `version_id`, and `permission` where useful.
- Never log passwords, password hashes, JWTs, refresh tokens, article content, TipTap JSON, or complete commands. Token diagnostics must use `internal/shared/observability.TokenFingerprint`.
- Login must use the same externally observable log message for an unknown email, deleted account, and incorrect password; do not create an existence oracle in logs.
- HTTP request logging belongs to middleware. Application logging belongs to use cases; do not inject `*zap.Logger` into use-case constructors.
- Leave a blank line between logical stages inside application methods. Do not compress validation, authorization, persistence, or logging statements onto one line.

## Application use cases

- Each use case has its own package under `application/<usecase>` and exposes one primary `Execute` method. Do not group unrelated CRUD operations in one application package.
- Keep Go source files below 300 lines. Split implementation details into files in the same use-case package when necessary; do not merge multiple use cases to avoid a new file.
- Use multiline constructors and command/result fields, with one dependency or field per line. Name transaction dependencies `transactions` and place them with the other infrastructure dependencies.
- Keep short transaction bodies inline. Extract a long transaction body into a private method in the same package, preferably receiving a named argument struct rather than many positional parameters. Preserve lock ordering and the complete mutation-plus-audit transaction boundary.
- Avoid dispatching application behavior with string or boolean flags. Separate use-case packages should express the operation and its permission explicitly.
- When a mutation reports `changed == false`, do not append an audit event or emit an `Info` success log; use a `Debug` no-op stage instead.
- Mutation tests should cover the transaction boundary, lock ordering, mutation, audit ordering, and the no-op path.
