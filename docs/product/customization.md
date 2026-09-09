# Customization

Companies customize Comledge through data rather than application changes.

## Configurable catalogs

- Roles and their descriptions.
- Article types and their ownership/publication behavior.
- Article levels and their ordering/display metadata.
- Sections and their hierarchy.
- Permission assignments.

Permission keys themselves are controlled by the application. Administrators may
assign known keys, but may not invent arbitrary keys because the backend must
know the meaning of every capability.

## Article types

Types describe the purpose of an article. Examples include Normativa,
Nomenclature, Procedure, Architecture, ADR, Guide, and Task Documentation.
“Task Documentation” is initially an article type, not a separate task product.

Types may define whether publication is required and whether owners can edit or
manage permissions. An explicit article-level deny can still remove an owner's
access.

## Future extensibility

Article types may later define workflows and custom fields. This must be added as
a dedicated schema and application capability; it must not be implemented by
hardcoding special behavior for one type.
