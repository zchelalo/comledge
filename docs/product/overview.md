# Product overview

Comledge helps a company create, organize, search, maintain, and govern its
internal knowledge. It can document norms, nomenclature, procedures, guides,
architecture, ADRs, and structured tasks.

Each installation currently represents one company. Multi-tenancy is a future
architectural option and is not part of the current data model.

## Core concepts

- An **article** is the permanent identity of a document.
- A **version** owns the document content and its publication state.
- An **article type** describes what the document is, such as a guide or ADR.
- An **article level** describes sensitivity and access, such as Internal or
  Confidential.
- A **section** organizes navigation independently from type and level.
- An **article file** is a private attachment whose access follows its article.
- An **article external link** is a labeled HTTPS reference to a resource hosted
  elsewhere, such as a Drive folder; its access controls remain external.
- An **article contributor** is a user who created, edited, or published article
  content; contribution credit remains even if permissions later change.
- A **user profile** has a structured personal name. Users may update their own
  name; administrators with `user.manage` may update names and email addresses.
- A **role** is a configurable collection of permissions assigned to users.
- Permissions can be global, scoped by type, scoped by level, or scoped to an
  individual article.

The backend is the authorization boundary. The web UI may improve usability but
must never be trusted to enforce access.

## Design principles

- Configuration is data wherever possible; types, levels, roles, and sections
  are not application enums.
- Access is denied by default.
- Published and archived versions are immutable.
- References belong to versions, so draft references do not affect the current
  published document.
- Important mutations produce append-only audit events.
- Article discovery supports owned, editable-draft, and historically contributed
  collections without weakening `article.view` authorization.

## URL identity

- User administration uses the immutable user UUID in URLs.
- Role administration uses the active role key in browser URLs while API
  mutations continue to use the immutable role UUID.
- Article type and article level administration use the active catalog key in
  browser URLs while API mutations use the immutable catalog UUID.
- Articles and sections are expected to use their slugs in browser URLs. An
  article's slug may be edited by authorized users; previous article slugs remain
  valid and open the current canonical URL. An article version number identifies
  versioned content independently from the article's permanent identity.
