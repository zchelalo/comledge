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
- confirmed article uploads and article file deletion;
- article title/slug changes;
- creation and deletion of article external resource links;
- granting or removing `system.admin`.

Initial superadmin provisioning records `user.created` and
`user.permission_set` events with a null actor and `origin=initial_bootstrap`
metadata, because no authenticated actor exists yet. These events commit in the
same transaction as the user and its `system.admin` grant.

Events should include the actor when known, entity type and ID, action, creation
time, and structured metadata such as old and new values.

Permission grant events include the affected target and permission. Article ACL
events include target type and ID, permission ID and key, and the effect for set
operations. A no-op mutation does not produce an audit event.

## Atomicity

An auditable mutation and its audit event must commit in the same database
transaction. If the audit insert fails, the business mutation must not commit.
Audit events are never updated or deleted by normal application behavior.

Application services use `internal/shared/tx.Manager.Within`. The PostgreSQL
adapter lives in `internal/shared/tx/postgres`; repositories resolve the
transaction from the context through that adapter and continue using the pool
when no transaction is active. Composite article creation inserts the
article without a draft reference, inserts the initial version, assigns the
draft reference, and writes the audit event before committing.

The mutation and its audit event use the same application timestamp.
