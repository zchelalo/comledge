# Implementation status

This document distinguishes the intended product behavior from what is currently
implemented.

| Capability | Schema | SQLC/repository | Policy/use case | HTTP/UI |
|---|---:|---:|---:|---:|
| Authentication and refresh tokens | Yes | Partial | Partial (login) | No |
| Users and roles | Yes | Partial | Partial (list users, roles, grants) | No |
| Permission catalog | Yes | Partial | No | No |
| Global role/user permissions | Yes | Partial | Partial (authorize, assign, remove) | No |
| Article type/level ACL | Yes | Partial | No | No |
| Article-specific ACL | Yes | Partial | Partial (article grants) | No |
| Article/version lifecycle | Yes | Partial | Partial (create, publish, authorize) | No |
| Sections and catalog lists | Yes | Partial | No | No |
| Search and cursor pagination | Partial | Partial | No | No |
| Audit append/list | Yes | Partial | Partial (list by entity) | No |
| Workflows and task states | No | No | No | No |
| Custom fields | No | No | No | No |
| Multi-tenancy | No | No | No | No |

“Partial” means structural work exists but the complete application behavior is
not yet available. New features must update this table.
