# Authorization model

Authorization is evaluated by the backend for every operation. The UI is not an
authorization boundary. Access is denied unless an effective allow exists.

## Scope precedence

For one permission, the scopes are evaluated from most specific to least
specific:

1. Direct user rule on the article.
2. Role rule on the article.
3. Owner capabilities configured by the article type.
4. Direct user rules for article level or type.
5. Role rules for article level or type.
6. Direct user global rule.
7. Role global rule.
8. Deny by default.

An explicit rule at a more specific scope prevents lower scopes from changing
the result. Type and level have equal priority: a deny in either one wins.

Within the same scope, a direct user rule takes precedence over role rules. If
multiple applicable roles disagree, `deny` wins. If a scope has no applicable
rule, evaluation continues to the next scope.

Permissions are independent. Having `article.edit` does not imply
`article.view`; a use case must require every capability it needs.

Article mutations require `article.view` as well as their operation permission.
When the actor cannot view an article, the application returns the article-not-found
error whether or not the article exists. After visibility is established, an actor
without the operation permission receives forbidden. Article mutation flows lock the
article before this check and lock user or role targets only after authorization.

Publishing an existing draft without a body requires only `article.publish`.
Publishing with content additionally modifies the draft, so it requires both
`article.publish` and `article.edit`, checked after visibility. A publish request
body is all-or-nothing: it must carry `title`, `content_json`, and `content_text`
together, and a partial body is rejected as invalid.

`article.publish_own` is a separate global capability that allows publishing an
article **only when the actor is its current owner**. It never grants view or
edit, and it is evaluated after article, type and level rules, so an explicit
deny at those scopes still wins. `article.publish` keeps its broader editorial
meaning for reviewers and publishing roles. Reassigning the owner transfers the
effective own-publish capability immediately, without per-article grants.

`article.archive_own`, `article.delete_own` and `article.reassign_owner_own`
follow the same rule for their operations: global-only grants that become
effective solely for the current owner, evaluated after the more specific
scopes. They do not replace the broad `article.archive`, `article.delete` or
`article.reassign_owner` capabilities, which remain available to editorial and
administrative roles. A `deny` of the broad permission at article, type or level
still blocks the owner. Reassigning ownership removes these capabilities from
the previous owner and grants them to the new one only when that user's role
holds the matching own capability.

## Exceptional administrator

`system.admin` is an application-controlled permission assigned directly to
exceptional users. It bypasses normal ACL resolution, but does not bypass:

- authentication;
- data and domain invariants;
- version immutability;
- transaction and audit requirements;
- soft deletion semantics.

Granting or removing this permission requires an existing `system.admin` user and
must be audited.

Initial provisioning is the only exception to the previous rule:
`comledge-bootstrap-admin` may create the first direct `system.admin` grant, but
only while the database has zero users. It is idempotent: once an active direct
superadmin exists it makes no changes. It never restores or elevates an existing
account, and a database with users but no superadmin requires manual recovery.

## Security requirements

Authorization must be applied before returning lists, search results, versions,
exports, references, backlinks, or audit data. The API must not reveal the
existence, title, content, or metadata of an inaccessible article.

Article lists load global, type, and level rules once per request, then load only
article-scoped rules for each candidate page. List SQL applies an over-inclusive
ALLOW-only candidate filter; the application checker remains responsible for
the canonical precedence and removes false positives caused by a more specific
deny. Persistence queries must not perform one authorization query per article
or independently implement deny precedence. Normal partial-page refills are
bounded to three candidate batches. A separate, higher budget continues through
fully denied batches until the first visible article or SQL exhaustion. Only
exhausting that higher safety budget returns an unavailable error, avoiding both
unbounded database work and ambiguous empty pages with continuation cursors.

Soft-deleted users and roles do not contribute permissions. Every authenticated
request revalidates the account state after the access token is verified, so a
soft-deleted or deactivated account cannot keep operating with a still-valid
access token. Access tokens also carry the account credential version, and the
verifier rejects any token whose version no longer matches the stored value, so
changing or rotating a password invalidates previously issued access tokens
immediately instead of waiting for them to expire.

`GET /users/me/capabilities` exposes the actor's effective global capabilities
for navigation and other UI affordances. It is not an authorization boundary;
every API operation still performs its own authorization check.

Users may read and update their own profile without `user.manage`. Self-service
updates cannot change email unless the actor also has `user.manage`. Reading or
updating another user's profile requires `user.manage`.

Users may change their own password through `POST /auth/change-password` by
proving the current password. This self-service operation does not require
`user.manage`, increments the account credential version, revokes the account's
refresh tokens, and is audited as `user.password_changed`. It is distinct from
administrative credential rotation. The profile UI is limited to this operation;
names and email remain read-only there.

Administrators with `article_type.manage` or `article_level.manage` may list and
search active users, roles, and the permission catalog needed to configure the
matching contextual ACL. This read access does not allow inactive-user listing,
individual profile reads, or any user, role, or global-grant mutation.

Authenticated users may list the active article type, article level, and section
labels exposed by `/article-options/*`. These are navigation metadata and do not
grant access to any article or expose catalog ACLs. With `intent=create`,
`/article-options/types` returns only active types that have at least one active
level the actor may create with, and
`/article-options/levels?article_type_id=<id>` returns only the levels allowed
for that type. This filtering reuses the canonical `article.create` precedence
and is advisory UI metadata: it never grants creation, and `POST /articles`
revalidates the selected pair. Without `intent=create`, the endpoints keep
returning the unfiltered active catalog. An actor with effective
`article.manage_permissions` on one visible article may list the active users,
roles, and article-scoped permission definitions through that article's
directory endpoints. This contextual directory access does not grant profile,
role-management, or global-directory access.

User administrators with `user.manage` may also read the role and permission
catalogs needed to assign access to users. Mutating role definitions still
requires `role.manage`. Creating, restoring, deactivating, rotating credentials,
and changing another user's roles or direct global permissions require
`user.manage`. Users cannot deactivate themselves or rotate their own password
through administration; they change their own password through the self-service
endpoint instead. Credential rotation and deactivation revoke the target's
active refresh tokens.

The web client hides administration navigation and guards administration routes
with the corresponding effective global capability. These guards are usability
controls only; API authorization remains mandatory for every operation.

## Initial permission catalog

The application owns the catalog. The initial intended keys are:

- `system.admin`
- `article.create`, `article.view`, `article.edit`, `article.publish`,
  `article.publish_own`
- `article.archive`, `article.archive_own`, `article.delete`,
  `article.delete_own`, `article.export`
- `article.manage_permissions`, `article.reassign_owner`,
  `article.reassign_owner_own`
- `article.view_audit`, `article.assign`, `article.change_status`
- `section.manage`, `article_type.manage`, `article_level.manage`
- `user.manage`, `role.manage`

The catalog is seeded by migration. Each key is restricted to the scopes declared
in `pkg/permissions`; the API exposes those scopes with each permission so clients
can filter valid choices. Global user and role grants support both single upserts
and atomic batch upserts. Batch operations do not remove omitted grants.

The API exposes current global grants for users and roles, and complete ACL views
for articles, article types, and article levels. Contextual ACLs are grouped by
user and role. Every contextual scope supports atomic batch upserts of up to 32
unique permissions for one principal; omitted permissions remain unchanged.
