ALTER TABLE articles
  ADD COLUMN metadata_revision integer NOT NULL DEFAULT 0;

DO $$
BEGIN
  IF EXISTS (
    SELECT 1
    FROM articles
    WHERE deleted_at IS NULL AND char_length(slug) > 100
  ) THEN
    RAISE EXCEPTION 'article slug longer than 100 characters cannot be backfilled';
  END IF;
END;
$$;

CREATE TABLE article_slug_routes (
  slug varchar(100) PRIMARY KEY,
  article_id uuid NOT NULL REFERENCES articles(id),
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX article_slug_routes_article_id_idx
  ON article_slug_routes (article_id);

INSERT INTO article_slug_routes (slug, article_id, created_at)
SELECT slug, id, COALESCE(updated_at, now())
FROM articles
WHERE deleted_at IS NULL;

CREATE FUNCTION sync_article_slug_route() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
  IF NEW.deleted_at IS NOT NULL THEN
    DELETE FROM article_slug_routes WHERE article_id = NEW.id;
    RETURN NEW;
  END IF;

  IF TG_OP = 'INSERT' OR NEW.slug IS DISTINCT FROM OLD.slug THEN
    INSERT INTO article_slug_routes (slug, article_id, created_at)
    VALUES (NEW.slug, NEW.id, now())
    ON CONFLICT (slug) DO NOTHING;

    IF NOT EXISTS (
      SELECT 1
      FROM article_slug_routes
      WHERE slug = NEW.slug AND article_id = NEW.id
    ) THEN
      RAISE EXCEPTION 'slug already belongs to another article'
        USING ERRCODE = '23505', CONSTRAINT = 'article_slug_routes_pkey';
    END IF;
  END IF;

  RETURN NEW;
END;
$$;

CREATE TRIGGER articles_slug_route_sync
AFTER INSERT OR UPDATE OF slug, deleted_at ON articles
FOR EACH ROW EXECUTE FUNCTION sync_article_slug_route();
