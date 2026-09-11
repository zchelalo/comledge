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
