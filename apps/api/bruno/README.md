# Comledge API

Select the `local` environment and provide IDs from your database. Authentication uses mobile mode so login and refresh return tokens. Login stores both tokens as runtime collection variables without writing credentials to disk. List requests accept `cursor`; copy `meta.next_cursor` to move forward or `meta.prev_cursor` to return.

Run `pnpm nx run api:seed` from the repository root before the first login. The local seed matches the collection defaults: `admin@example.com` / `change-me` and the resource IDs in `environments/local.bru`.

The seed includes the `editor` role with `article.view` and `article.edit`. Use the GET permission requests to inspect global grants and contextual ACLs. To test article ACLs, create an article first and copy its ID into `articleId`.

Article exports require `article.export` in addition to `article.view`. Markdown
and PDF expect TipTap JSON (`{"type":"doc","content":[]}`); plain text uses
`content_text` directly.

For article files, run **Request article file upload**, PUT the exact file bytes
to the returned `uploadUrl` using the declared `Content-Type`, then run
**Confirm article file upload**. MinIO rejects a PUT whose signed content type
does not match. Confirmation reads the real object size from storage and rejects
objects larger than `STORAGE_MAX_UPLOAD_BYTES`.
