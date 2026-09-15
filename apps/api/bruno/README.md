# Comledge API

Select the `local` environment and provide IDs from your database. Authentication uses mobile mode so login and refresh return tokens. Login stores both tokens as runtime collection variables without writing credentials to disk. List requests accept `cursor`; copy `meta.next_cursor` to move forward or `meta.prev_cursor` to return.

Run `pnpm nx run api:seed` from the repository root before the first login. The local seed matches the collection defaults: `admin@example.com` / `change-me` and the resource IDs in `environments/local.bru`.

The seed includes the `editor` role with `article.view` and `article.edit`. Use the GET permission requests to inspect global grants and contextual ACLs. To test article ACLs, create an article first and copy its ID into `articleId`.
