CREATE INDEX "articles_recent_cursor_idx"
  ON "articles" ("updated_at" DESC, "id" DESC)
  WHERE "deleted_at" IS NULL AND "archived_at" IS NULL;

CREATE INDEX "articles_section_recent_cursor_idx"
  ON "articles" ("section_id", "updated_at" DESC, "id" DESC)
  WHERE "deleted_at" IS NULL AND "archived_at" IS NULL;
