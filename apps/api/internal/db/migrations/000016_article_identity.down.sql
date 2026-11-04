DROP TRIGGER IF EXISTS articles_slug_route_sync ON articles;

DROP FUNCTION IF EXISTS sync_article_slug_route();

DROP INDEX IF EXISTS article_slug_routes_article_id_idx;

DROP TABLE IF EXISTS article_slug_routes;

ALTER TABLE articles
  DROP COLUMN IF EXISTS metadata_revision;
