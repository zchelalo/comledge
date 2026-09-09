# Audit and transactions

Audit events are append-only records of important application actions. They are
not a substitute for authorization and do not make an unauthorized action valid.

## Required events

At minimum, audit:

- owner changes and assignments;
- role and permission changes;
- publication and archiving;
- workflow/status changes;
- article, type, level, user, and role administration;
- granting or removing `system.admin`.

Events should include the actor when known, entity type and ID, action, creation
time, and structured metadata such as old and new values.

## Atomicity

An auditable mutation and its audit event must commit in the same database
transaction. If the audit insert fails, the business mutation must not commit.
Audit events are never updated or deleted by normal application behavior.
