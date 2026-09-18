# Module boundaries

The API is a modular monolith. Each business module owns its domain model and
ports and can be extracted into another project without importing another
business module.

## Business modules

| Module | Owns |
|---|---|
| `auth` | Accounts, credentials, refresh tokens, and token boundaries |
| `user` | Users, roles, permissions, and user-level grants |
| `article` | Articles, sections, catalogs, versions, links, files, exports, and document grants |
| `audit` | Append-only audit events |

## Technical shared packages

`internal/shared` contains technical abstractions only:

- `clock`: time source
- `idgen`: UUIDv7 generation
- `crypto/password`: password hashing boundary
- `storage`: object-storage port and S3-compatible adapter

`internal/shared` must not contain business entities or business policy.

## Dependency rules

- A module's `domain` depends only on the standard library, `pkg/enums`, and
  its own domain code.
- A module's `ports` may depend on that module's `domain`.
- No business module imports another business module's `domain`, `ports`, or
  future `application` package.
- Cross-module data is represented by a local reference ID and a local
  reference repository port.
- `application` and `adapters` will be added only when a module has behavior
  to implement; empty layers are not created for ceremony.

## Product behavior references

The product and authorization contracts are documented in:

- [`docs/product/overview.md`](../product/overview.md)
- [`docs/product/customization.md`](../product/customization.md)
- [`docs/architecture/authorization.md`](authorization.md)
- [`docs/architecture/article-lifecycle.md`](article-lifecycle.md)

Module code must follow those documents rather than inferring policy from the
database schema alone.
