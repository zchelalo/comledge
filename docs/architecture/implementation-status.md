# Implementation status

This document distinguishes the intended product behavior from what is currently
implemented.

| Capability | Schema | SQLC/repository | Policy/use case | HTTP/UI |
|---|---:|---:|---:|---:|
| Authentication and refresh tokens | Yes | Partial | No | No |
| Users and roles | Yes | Partial | No | No |
| Permission catalog | Yes | Partial | No | No |
| Global role/user permissions | Yes | Partial | No | No |
| Article type/level ACL | Yes | Partial | No | No |
| Article-specific ACL | Yes | Partial | No | No |
| Article/version lifecycle | Yes | Partial | Partial | No |
| Sections and catalog lists | Yes | Partial | No | No |
| Search and cursor pagination | Partial | Partial | No | No |
| Audit append/list | Yes | Partial | No | No |
| Workflows and task states | No | No | No | No |
| Custom fields | No | No | No | No |
| Multi-tenancy | No | No | No | No |

“Partial” means structural work exists but the complete application behavior is
not yet available. New features must update this table.
