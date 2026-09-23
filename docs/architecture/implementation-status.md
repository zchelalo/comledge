# Implementation status

This document distinguishes the intended product behavior from what is currently
implemented.

| Capability | Schema | SQLC/repository | Policy/use case | HTTP/UI |
|---|---:|---:|---:|---:|
| Authentication and refresh tokens | Yes | Partial | Partial (login) | Yes |
| Users, profiles, and roles | Yes | Partial | Partial (profiles, list users, roles, grants) | Yes |
| Permission catalog | Yes | Partial | No | Partial (list) |
| Global role/user permissions | Yes | Partial | Partial (authorize, assign, remove) | Yes |
| Article type/level ACL | Yes | Partial | Partial | Yes |
| Article-specific ACL | Yes | Partial | Partial (article grants) | Yes |
| Article/version lifecycle | Yes | Partial | Partial (create, publish, authorize) | Yes |
| Article exports (Markdown, text, PDF) | N/A | N/A | Yes | Partial (HTTP) |
| Article files and object storage | Yes | Yes | Yes | Partial (HTTP) |
| Article collections and contributor credits | Yes | Yes | Yes | Partial (HTTP) |
| Sections and catalog lists | Yes | Partial | Partial (sections) | Partial (sections) |
| Search and cursor pagination | Partial | Partial | Partial (ACL-filtered article search) | Partial (articles) |
| Audit append/list | Yes | Partial | Partial (list by entity) | Yes |
| Workflows and task states | No | No | No | No |
| Custom fields | No | No | No | No |
| Multi-tenancy | No | No | No | No |

“Partial” means structural work exists but the complete application behavior is
not yet available. New features must update this table.

The current user administration slice includes active/inactive cursor lists,
profile editing, role and direct global permission assignment, audited account
creation and restoration, protected generated-password rotation, and role
definition management. Permission-definition screens remain partial.
