# Repository guide

- Use Nx as the project interface.
- Do not add product logic to the scaffold without an explicit request.
- Do not commit secrets, `.env` files, or private keys.
- Do not hardcode PostgreSQL enum values in Go. Use the matching constants and parsers from `apps/api/pkg/enums`.
- When adding or changing a PostgreSQL enum, update `apps/api/pkg/enums` in the same change.
- Validate progressively: format/lint, tests, typecheck, and build.
- Follow the guidelines in `docs/guidelines/`.
- Leave a blank line between top-level functions, methods, types, interfaces, and assertions.
- Keep calls and composite literals with three or more arguments or fields multiline, one item per line; generated sqlc code is exempt.
- Persistence adapters must use the typed error contract described in `docs/guidelines/go-ports-and-adapters.md`; do not expose raw database errors or `fmt.Errorf` errors through ports.
- Before changing product behavior, authorization, article lifecycle, or customization, read the applicable files under `docs/product/` and `docs/architecture/`.
- Do not invent authorization precedence, permission keys, multi-tenancy behavior, workflow behavior, or custom-field semantics; update the canonical documentation when those decisions change.
