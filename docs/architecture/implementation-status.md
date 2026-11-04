# Implementation status

This document distinguishes the intended product behavior from what is currently
implemented.

| Capability | Schema | SQLC/repository | Policy/use case | HTTP/UI |
|---|---:|---:|---:|---:|
| Authentication and refresh tokens | Yes | Partial | Partial (login) | Yes |
| Users, profiles, and roles | Yes | Partial | Partial (profiles, list users, roles, grants) | Yes |
| Permission catalog | Yes | Partial | No | Partial (list) |
| Global role/user permissions | Yes | Partial | Partial (authorize, assign, remove) | Yes |
| Article type/level ACL | Yes | Yes | Yes | Yes, including web management |
| Article-specific ACL | Yes | Yes | Yes | Yes |
| Article/version lifecycle | Yes | Partial | Partial (create, publish, authorize) | Yes (list, create, read/edit, publish, archive, delete) |
| Article exports (Markdown, text, PDF) | N/A | N/A | Yes | Yes (Markdown in web; text/PDF over HTTP) |
| Markdown article import (web) | N/A | N/A | N/A | Yes (create form and existing article) |
| Article files and object storage | Yes | Yes | Yes | Yes (editor images, paginated attachments, download/delete) |
| Article external resource links | Yes | Yes | Yes | Yes (list, create, delete) |
| Article title and slug editing | Yes | Yes | Yes | Yes (identity modal, historical slug routes) |
| Article collections and contributor credits | Yes | Yes | Yes | Partial (HTTP) |
| Sections and catalog lists | Yes | Yes | Yes | Sections, types, and levels complete |
| Search and cursor pagination | Partial | Partial | Partial (ACL-filtered article search) | Yes (articles and administration catalogs) |
| Audit append/list | Yes | Partial | Partial (list by entity) | Yes |
| Workflows and task states | No | No | No | No |
| Custom fields | No | No | No | No |
| Multi-tenancy | No | No | No | No |

“Partial” means structural work exists but the complete application behavior is
not yet available. New features must update this table.

The current user administration slice includes active/inactive cursor lists,
profile editing, role and direct global permission assignment, audited account
creation and restoration, protected generated-password rotation, and role
definition management. Permission-definition screens remain partial. Any
authenticated user can change their own password from the profile page through
`POST /auth/change-password`; the operation verifies the current password,
increments the account credential version, revokes refresh tokens, and is
audited as `user.password_changed`. Both self-service changes and administrative
rotation invalidate previously issued access tokens through that version.

Article type and level administration includes searchable bidirectional cursor
lists, key-based browser URLs, create/edit/delete flows, behavior fields, and
contextual user/role ACL management. Article-specific ACL UI remains separate.
