# ADR 0002: Authorization resolution

## Decision

Comledge uses deny-by-default, scope-specific authorization. Article-specific
rules are more specific than type/level rules, which are more specific than
global rules. Direct user rules outrank role rules at the same scope, and deny
wins for conflicts at the same priority.

`system.admin` is an exceptional direct-user permission that bypasses ACL
resolution but not authentication, invariants, immutability, transactions, or
audit requirements.

## Rationale

This allows a company to define broad defaults while making precise exceptions
for sensitive documents or individual users.
