# Comledge documentation

Comledge is a customizable enterprise knowledge and documentation platform.
This directory is the canonical reference for product behavior and architectural
decisions. The database schema describes persisted structure; it does not replace
the rules documented here.

## Start here

- [Product overview](product/overview.md)
- [Glossary](product/glossary.md)
- [Customization](product/customization.md)
- [Authorization](architecture/authorization.md)
- [Article lifecycle](architecture/article-lifecycle.md)
- [Tasks and custom fields](architecture/tasks-and-custom-fields.md)
- [Audit and transactions](architecture/audit-and-transactions.md)
- [Implementation status](architecture/implementation-status.md)
- [Frontend design skills](guidelines/design-skills.md)

## Rules for changes

Changes to product behavior must update the relevant product or architecture
document and its tests in the same change. Do not infer authorization precedence
or lifecycle behavior from a table alone.
