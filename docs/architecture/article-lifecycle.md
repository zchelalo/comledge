# Article lifecycle

An article has a stable identity. Its editable and visible content is held by
versions.

## Required publication

For `requires_publication=true`:

1. Creation produces an article and a draft version.
2. Editors modify the draft.
3. Readers see only `published_version_id`.
4. Publishing makes the draft immutable and selects it as the published version.
5. A later edit creates a new draft from the published version.
6. Archiving makes a version historical and immutable.

Before the first publication, authorized editors may see the draft, while normal
readers cannot see content that has not been published. Publishing with content
is an edit as well as a publication, so it requires `article.edit` in addition to
`article.publish`; an actor that may only publish promotes the existing draft
without sending a body.

Edits and content publication require the version they were loaded from as
`base_version_id` **and** `base_revision`; a content request without both is
rejected as invalid. The server compares the version id against the article's
current draft, falling back to the published version, and the revision against
that locked version — the draft, or the published version when no draft exists —
returning `version_conflict` without writing when either differs. The revision
advances on every content update and publication, so two edits to the same draft
are distinguishable even though the version id does not change. Clients keep the
base fixed while they have unsaved changes and refresh instead of retrying, so a
stale view can never overwrite a newer draft. Publishing without a body promotes
the current draft and does not require the precondition.

## Optional publication

For `requires_publication=false`:

- the draft is the effective visible version while it exists;
- authorized readers may see draft changes;
- editing remains possible while it is a draft;
- publishing creates an immutable snapshot when a stable snapshot is desired;
- further edits create a new draft from that snapshot.

If both a draft and a published snapshot exist, the draft is the effective
version for readers with `article.view`; exports and search use that same
effective version.

## Invariants

- Published and archived versions cannot be edited.
- Version numbers are unique per article and allocated transactionally.
- A selected draft or published version must belong to its article.
- Article ownership changes do not change the historical creator.
- Archive, publish, owner, and permission changes are auditable.
- Soft-deleted articles are excluded from normal lists and reads.
- Archived articles are excluded from normal lists and reads; their selected
  draft and published versions are archived and immutable together with the
  article.
- Contributors are derived from content creation, editing, and publication, not
  from current ACL grants. Removing a permission does not remove prior credit.
- The article slug, type, level, and section are selected at creation and are
  not changed by the current content-editing flow. Browser reads use the slug;
  mutations continue to use the immutable article ID.
- Article discovery treats sections as the navigation hierarchy. Omitting the
  section filter lists every visible article; `section_id=none` lists visible
  articles that have no section.

## Article collections

Article lists may request one actor-relative collection while retaining all
normal filters and `article.view` checks:

- `owned`: the actor is the current owner;
- `continue`: the article has a draft and the actor currently has `article.edit`;
- `contributed`: the actor has historical contributor credit.

The `continue` collection is ordered by most recent article update. Other
collections preserve the normal article-ID ordering.

The article workspace requests `sort=updated` for its recent landing page and
section pages. This orders visible articles by `(updated_at, id)` descending
with cursor pagination, without applying the `continue` collection's draft and
editability filters. Section pages contain only articles assigned directly to
that section; subsections are navigated separately.

## Exports

Every export format requires both `article.view` and `article.export`. Markdown,
PDF, and plain text use the same effective version as article reads. PDF is
generated from TipTap `content_json`; plain text uses `content_text`. Markdown is
serialized in the web client from the document currently shown in the editor and
is not a server export format, but the web client still hides it without the
`article.export` capability so the UI matches the authorization model. PDF
generation is native Go and
does not use HTML, a browser, external processes, or temporary files. TipTap
image nodes identify internal attachments with `attrs.file_id`; available PNG
and JPEG files are embedded directly, while GIF and WebP files are converted to
PNG for PDF output. Missing, corrupt, PDF, or unsupported image references
become labeled placeholders.

PDF metadata uses `Accept-Language` (`en` or `es`, default `en`) and
the IANA timezone from `X-Timezone` (default `UTC`). Contributor credits use the
structured display name, falling back to email for incomplete profiles. If a
valid TipTap document has no visible blocks, export
falls back to `content_text`; invalid TipTap JSON remains an error.

## Imports

Markdown import happens entirely in the web client during article creation. A
`.md` or `.markdown` file is parsed with the editor's configured Markdown
extension and appended to the current draft as TipTap blocks, separated from
existing content by one empty paragraph. The resulting document and plain text
populate `content_json` and `content_text` like any other draft input. An empty
title or slug is seeded from the file: a leading H1, otherwise the file name,
for the title, and the file name for the slug; existing values are never
overwritten. A leading H1 is removed from the body only when it supplies the
title; when the title already exists the heading stays in the appended content.
Import does not bypass creation authorization, does not upload the original
file, and does not interpret file metadata as type, level, or section. Embedded
images and frontmatter are rejected before the draft changes because the editor
cannot represent them; importing several files in sequence therefore keeps the
title and slug proposed by the first file.

## Article files

Article files are private objects stored behind the shared storage port. Uploads
use short-lived pre-signed PUT URLs and become visible only after confirmation
verifies that the object exists and that its actual storage size is within the
configured maximum. The confirmed metadata stores the real object size rather
than the client-declared size. Listing and download URL generation require
`article.view`; requesting, confirming, and deleting files additionally require
`article.edit`. File deletion is soft deletion in PostgreSQL and object deletion
in storage. Unconfirmed uploads older than the configured TTL are marked as
errors and removed by the cleanup worker.
