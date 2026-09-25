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
readers cannot see content that has not been published.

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

## Exports

PDF and plain-text exports require both `article.view` and `article.export` and
use the same effective version as article reads. PDF is generated from TipTap
`content_json`; plain text uses `content_text`. Markdown is serialized in the
web client from the document currently shown in the editor and is not a server
export format. PDF generation is native Go and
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
