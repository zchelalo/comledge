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
without sending a body. An actor holding only `article.publish_own` may publish
the article it currently owns, subject to the same content requirements.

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

Creation accepts an optional `Idempotency-Key` header. The attempt is reserved
in the same transaction as the article, its initial version, and the audit
event, and the immutable JSON snapshot of that original response is stored in
the same transaction. Repeating the same actor, key, and body returns that
snapshot instead of creating a second article, while reusing the key with a
different body is rejected as `idempotency_conflict`. The snapshot keeps a
replay from returning a later, mutable revision of the draft as if it were the
original response, which could otherwise be used to overwrite another editor's
work. The body hash is computed from the validated, normalized fields (canonical
JSON, versioned algorithm), so equivalent serializations of the same request
match. A replay is authorized by the current visibility of the stored article
(`article.view`), not by `article.create`: losing the permission to create must
not prevent recovering a creation that already happened. Attempts persisted
before snapshots existed cannot reconstruct the original response
without risking the same overwrite, so they answer
`idempotency_result_unavailable` instead of the current draft; there is no
backfill. Requests without the header keep the previous behavior.

The web treats a transport failure or server error on creation as an
*uncertain* outcome: it freezes the form and retries the exact same key and
body, so a response lost after the database commit cannot create a duplicate.
Before starting the POST it persists the key and the exact request body (never
files, binaries, or signed URLs) in `sessionStorage`, associated with the
authenticated actor. If the response is lost and the person reloads, the stored
attempt is recovered, the form stays frozen, and retrying uses the original key
and body. Only an error the server answers by rolling back the create
transaction — invalid input such as `invalid_slug`, `invalid_title`, or
`invalid_idempotency_key`, or a missing level or section that is re-checked
before the write — proves that no article was created and clears the stored
attempt. A recovered attempt restores its saved text into the form so the person
can correct the rejected field, but never the local files. A rejection that
could follow a committed creation — a lost permission, an article that is no
longer visible, a missing article type, or an unexpected conflict — keeps the
key and offers a manual check instead. A taken slug is the exception even though
it is a conflict: creating an article under an existing slug rolls back the
reservation, so the attempt is cleared and the person can pick another slug with
a new key. Because local files do not survive a
reload, a recovered attempt replays the stored request and does not apply old
inline content over a draft that another editor may have advanced; missing
images must be re-inserted.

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
- Archiving, deleting and reassigning an article may be restricted to the
  current owner through the `*_own` capabilities, which never grant access to
  other users' articles.
- Archive, publish, owner, and permission changes are auditable.
- Soft-deleted articles are excluded from normal lists and reads.
- Archived articles are excluded from normal lists and reads; their selected
  draft and published versions are archived and immutable together with the
  article.
- Contributors are derived from content creation, editing, and publication, not
  from current ACL grants. Removing a permission does not remove prior credit.
- The article type, level, and section are selected at creation and are not
  changed by the current content-editing flow. Browser reads use the canonical
  slug; mutations continue to use the immutable article ID.
- Title and slug are editable from the article identity action. The title belongs
  to the editable version, so changing it follows draft/publication semantics.
  The slug belongs to the article; changing it advances `metadata_revision` and
  keeps every previous slug resolvable through `article_slug_routes`. Previous
  URLs authorize and select the version exactly like the canonical URL, then the
  web replaces the address with the canonical slug.
- Renaming is atomic for title and slug. It requires `article.view` and
  `article.edit`, checks both the version revision and the article metadata
  revision, and appends `article.renamed` in the same transaction. A stale
  revision returns a conflict instead of overwriting another editor.
- The slug namespace is shared by current and historical slugs. Soft-deleting an
  article releases its routes; archived articles keep their routes but remain
  inaccessible through normal reads.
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
become labeled placeholders. Code points outside the Basic Multilingual Plane
(for example emoji) are replaced with the Unicode replacement character before
rendering, because the native PDF font tables only index the BMP. File-tree
lines are the exception: the folder (`📁`) and document (`📄`) icons are drawn
as native vector shapes, each row keeps its leading indentation even inside a
paragraph that mixes prose and `hardBreak` rows, and inline marks and links on
the row are preserved, so a directory scheme stays readable without a browser.

PDF metadata uses `Accept-Language` (`en` or `es`, default `en`) and
the IANA timezone from `X-Timezone` (default `UTC`). Contributor credits use the
structured display name, falling back to email for incomplete profiles. If a
valid TipTap document has no visible blocks, export
falls back to `content_text`; invalid TipTap JSON remains an error.

## Imports

Markdown import happens entirely in the web client, both while creating an
article and while editing an existing one. A `.md` or `.markdown` file is parsed
with the editor's configured Markdown extension and appended to the current draft
as TipTap blocks, separated from existing content by one empty paragraph. The
resulting document and plain text populate `content_json` and `content_text` like
any other draft input; importing never saves or publishes on its own. During
creation an empty title or slug is seeded from the file: a leading H1, otherwise
the file name, for the title, and the file name for the slug; existing values are
never overwritten. A leading H1 is removed from the body only when it supplies the
title; when the title already exists the heading stays in the appended content.
When editing an existing article the title and slug are always preserved and a
leading H1 stays in the appended content. Import does not bypass the edit
authorization, does not upload the original file, and does not interpret file
metadata as type, level, or section. Embedded images and frontmatter are rejected
before the draft changes because the editor cannot represent them; importing
several files in sequence therefore keeps the title and slug proposed by the
first file. The conversion normalizes Markdown soft line breaks to the space they
render as, so a wrapped paragraph does not become extra line breaks in the body,
plain text, or exports. Explicit hard breaks, paragraph separation, and line
breaks inside code blocks are preserved. Blank lines at the start or end of the
file are dropped instead of becoming empty paragraphs, because they add no
content and a leading one would hide the H1 used for the title.

## Article files

Article files are private objects stored behind the shared storage port. Uploads
use short-lived pre-signed PUT URLs and become visible only after confirmation
verifies that the object exists and that its actual storage size is within the
configured maximum. The confirmed metadata stores the real object size rather
than the client-declared size. Listing and download URL generation require
`article.view`; requesting, confirming, and deleting files additionally require
`article.edit`. File deletion is soft deletion in PostgreSQL: the request commits
the deleted state, the audit event, and a scheduled object deletion together, so
the response never fails because of the object store. The cleanup worker claims
the pending deletion, removes the object, and records it; a storage failure is
retried after a cooldown without repeating the audit event. The first attempt
waits for the signed upload window to elapse, so a PUT URL that was already
issued cannot recreate the object after it is removed. Download URLs issued
before the deletion cannot be revoked and stay valid until they expire. A file
referenced by any retained version, including a draft, cannot be deleted and
returns an `article_file_referenced` conflict. Unconfirmed uploads older than the
configured TTL are marked as errors and removed by the cleanup worker.

Unexpected object-storage failures while requesting an upload, inspecting or
confirming an object, or signing a download return `503 storage_unavailable`
without exposing infrastructure details; missing objects, invalid sizes, and
authorization denials keep their own responses, and request cancellation or a
deadline is preserved. A failed upload signing leaves the pending file row for
the existing cleanup path. If confirmation has already committed and signing
the download URL fails, retrying confirmation returns the confirmed file with a
new URL without repeating the stored update or the `article.file_uploaded`
audit event.

The upload limit is selected from the persisted classification, never from a
second client declaration: inline editor images keep the image limit, while
normal attachments use the attachment limit (25 MiB by default). Request and
confirmation validate the same limit, and confirmation still measures the real
object. Article detail reads expose the effective attachment limit so the client
rejects oversized files with the same value the API enforces. Attachments accept
any file type, including archives, scripts, and files without an extension or a
declared media type; a missing media type is stored as
`application/octet-stream`. The API only checks that the media type metadata is
well formed, because the attachment is stored and returned as an opaque binary
and is never executed, decompressed, or previewed. The attachment list is
paginated, excludes inline editor images, and is shown below the article content.
Attachment downloads are signed with a download disposition and a binary content
type, so a browser never renders an uploaded HTML page, SVG, or script as a
trusted document. Inline images keep their image allowlist and their inline
rendering. The article detail page offers upload, download, and removal after the
article has been created; the idempotent creation flow never carries local
binaries or signed URLs.

## External resource links

An article may also reference external resources, such as a Google Drive folder,
as a separate list from its body links. External links belong to the article,
not to a version, so editing, publishing, or restoring text does not duplicate
them. Each link stores a required label and an HTTPS URL, is created by an
authenticated actor, and is soft-deleted. Listing requires `article.view`;
creating and deleting additionally require `article.edit`. The API validates and
normalizes the URL, rejects embedded credentials and non-HTTPS schemes, and
records create and delete as audit events in the same transaction as the
mutation. Links are opened in a new tab with `rel="noopener noreferrer"`.
Comledge does not store, download, or enforce access to the remote resource;
its permissions remain owned by the external service.

Editors insert images from the toolbar. An image node stores the internal
attachment in `attrs.file_id` and its alternative text in `attrs.alt`; signed
download URLs and local `blob:` previews are used only for rendering and are
never persisted to `content_json`. Inserting an image asks for alternative text
or marks it decorative, and both attributes can be edited later without
re-uploading the file. The reader and editor resolve each `file_id` through the
authenticated file endpoint.

Uploads requested for inline insertion are marked as such; the classification is
stored with the file and is never inferred from the name, mime type, or client
state. A confirmed inline image that is older than the inline orphan grace and
is not referenced by any retained version is removed even when the tab that
created it is gone, while referenced images, normal attachments, and recent
uploads are preserved. Unconfirmed uploads keep the short abandoned-upload TTL
(one hour by default); the confirmed inline grace is separate and longer (seven
days by default) and is measured from the moment the file was confirmed, so a
late confirmation is not immediately eligible. Cleanup locks the article before
the file, re-checks the reference under that lock, and moves the file to a
recoverable state before deleting the object, so a storage failure is retried on
a later run. A failure while deleting one object never stops the other
candidates: the worker continues, reports every failure, and counts only the
deletions that actually finished. A file whose object deletion keeps failing is
deferred by a short retry cooldown and ordered behind candidates that were not
attempted recently, so a permanently failing object is retried without regaining
the front of the queue and starving the rest. Content updates and content-bearing
publications also verify, inside their transaction, that every referenced file
is an available file of that article; a write cannot attach a reference to a
file that cleanup is removing.

References are compared on their normalized UUID form, so a valid reference
written in uppercase, without hyphens, or wrapped in braces still counts as a
reference and keeps the file; historical versions are never rewritten. When a
write reports that an inline file is no longer available, the editor re-uploads
it only if the local file is still present and the file endpoint confirms it is
gone, then retries the write once with the same version precondition; an
uncertain answer never triggers a re-upload.

During article creation a selected image stays local until the article exists:
the text is created first, the file is uploaded and attached to the new article,
and the resulting document is saved as the initial draft. The client takes a
single immutable snapshot when submitting, uploads only images still present in
the document, and never sends an unresolved temporary node. Uploading files and
saving the document are independent steps: a retry uploads only missing files
and still saves the document when the first save did not succeed. If a later
phase fails, the created article is preserved and the retry reuses it instead of
creating a second article. Before reporting a save as failed, the client reads
the article back and compares its content, so a lost response is not mistaken
for a failure and the attached files are not discarded. Discarding an image
reports a cleanup failure instead of claiming success when the API refuses to
delete a referenced file. In an existing article, a selected image is uploaded
only when the document is saved, so undo, removal, or leaving without saving does
not leave an unattached object. A local file remains associated with its
temporary image while undo can still restore it, and is released when the
creation or edit session ends. Markdown import still rejects embedded images
because a relative path does not provide the private file; exporting Markdown
references internal images by `file_id` and does not embed the binaries.
