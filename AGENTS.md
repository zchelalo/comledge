# Repository guide

- Use Nx as the project interface.
- Do not add product logic to the scaffold without an explicit request.
- Do not commit secrets, `.env` files, or private keys.
- Do not hardcode PostgreSQL enum values in Go. Use the matching constants and parsers from `apps/api/pkg/enums`.
- When adding or changing a PostgreSQL enum, update `apps/api/pkg/enums` in the same change.
- Validate progressively: format/lint, tests, typecheck, and build.
- Follow the guidelines in `docs/guidelines/`.
