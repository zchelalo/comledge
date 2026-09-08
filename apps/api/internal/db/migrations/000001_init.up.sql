CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE TYPE "permission_effect" AS ENUM (
  'allow',
  'deny'
);

CREATE TYPE "article_version_status" AS ENUM (
  'draft',
  'published',
  'archived'
);

CREATE TABLE "permissions" (
  "id" uuid PRIMARY KEY,
  "key" varchar(100) UNIQUE NOT NULL,
  "description" text NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT (now()),
  "updated_at" timestamptz NOT NULL DEFAULT (now())
);

CREATE TABLE "roles" (
  "id" uuid PRIMARY KEY,
  "key" varchar(50) NOT NULL,
  "name" varchar(100) NOT NULL,
  "description" text,
  "created_at" timestamptz NOT NULL DEFAULT (now()),
  "updated_at" timestamptz NOT NULL DEFAULT (now()),
  "deleted_at" timestamptz
);

CREATE TABLE "role_permissions" (
  "role_id" uuid NOT NULL,
  "permission_id" uuid NOT NULL,
  "effect" permission_effect NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT (now()),
  "updated_at" timestamptz NOT NULL DEFAULT (now()),
  PRIMARY KEY ("role_id", "permission_id")
);

CREATE TABLE "users" (
  "id" uuid PRIMARY KEY,
  "email" varchar(254) NOT NULL,
  "password_hash" text NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT (now()),
  "updated_at" timestamptz NOT NULL DEFAULT (now()),
  "deleted_at" timestamptz
);

CREATE TABLE "user_roles" (
  "user_id" uuid NOT NULL,
  "role_id" uuid NOT NULL,
  "assigned_by" uuid NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT (now()),
  PRIMARY KEY ("user_id", "role_id")
);

CREATE TABLE "user_permissions" (
  "user_id" uuid NOT NULL,
  "permission_id" uuid NOT NULL,
  "effect" permission_effect NOT NULL,
  "granted_by" uuid NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT (now()),
  "updated_at" timestamptz NOT NULL DEFAULT (now()),
  PRIMARY KEY ("user_id", "permission_id")
);

CREATE TABLE "refresh_tokens" (
  "id" uuid PRIMARY KEY,
  "user_id" uuid NOT NULL,
  "token_hash" text NOT NULL,
  "expires_at" timestamptz NOT NULL,
  "revoked_at" timestamptz,
  "created_at" timestamptz NOT NULL DEFAULT (now())
);

CREATE TABLE "article_types" (
  "id" uuid PRIMARY KEY,
  "key" varchar(50) NOT NULL,
  "name" varchar(100) NOT NULL,
  "description" text,
  "owner_can_edit" boolean NOT NULL DEFAULT true,
  "owner_can_manage_permissions" boolean NOT NULL DEFAULT true,
  "requires_publication" boolean NOT NULL DEFAULT true,
  "created_at" timestamptz NOT NULL DEFAULT (now()),
  "updated_at" timestamptz NOT NULL DEFAULT (now()),
  "deleted_at" timestamptz
);

CREATE TABLE "article_levels" (
  "id" uuid PRIMARY KEY,
  "key" varchar(50) NOT NULL,
  "name" varchar(100) NOT NULL,
  "description" text,
  "sort_order" integer NOT NULL DEFAULT 0,
  "created_at" timestamptz NOT NULL DEFAULT (now()),
  "updated_at" timestamptz NOT NULL DEFAULT (now()),
  "deleted_at" timestamptz
);

CREATE TABLE "role_article_type_permissions" (
  "role_id" uuid NOT NULL,
  "article_type_id" uuid NOT NULL,
  "permission_id" uuid NOT NULL,
  "effect" permission_effect NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT (now()),
  "updated_at" timestamptz NOT NULL DEFAULT (now()),
  PRIMARY KEY ("role_id", "article_type_id", "permission_id")
);

CREATE TABLE "user_article_type_permissions" (
  "user_id" uuid NOT NULL,
  "article_type_id" uuid NOT NULL,
  "permission_id" uuid NOT NULL,
  "effect" permission_effect NOT NULL,
  "granted_by" uuid NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT (now()),
  "updated_at" timestamptz NOT NULL DEFAULT (now()),
  PRIMARY KEY ("user_id", "article_type_id", "permission_id")
);

CREATE TABLE "role_article_level_permissions" (
  "role_id" uuid NOT NULL,
  "article_level_id" uuid NOT NULL,
  "permission_id" uuid NOT NULL,
  "effect" permission_effect NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT (now()),
  "updated_at" timestamptz NOT NULL DEFAULT (now()),
  PRIMARY KEY ("role_id", "article_level_id", "permission_id")
);

CREATE TABLE "user_article_level_permissions" (
  "user_id" uuid NOT NULL,
  "article_level_id" uuid NOT NULL,
  "permission_id" uuid NOT NULL,
  "effect" permission_effect NOT NULL,
  "granted_by" uuid NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT (now()),
  "updated_at" timestamptz NOT NULL DEFAULT (now()),
  PRIMARY KEY ("user_id", "article_level_id", "permission_id")
);

CREATE TABLE "sections" (
  "id" uuid PRIMARY KEY,
  "parent_id" uuid,
  "name" varchar(100) NOT NULL,
  "slug" varchar(100) NOT NULL,
  "description" text,
  "sort_order" integer NOT NULL DEFAULT 0,
  "created_by" uuid NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT (now()),
  "updated_at" timestamptz NOT NULL DEFAULT (now()),
  "deleted_at" timestamptz
);

CREATE TABLE "articles" (
  "id" uuid PRIMARY KEY,
  "slug" varchar(255) NOT NULL,
  "article_type_id" uuid NOT NULL,
  "article_level_id" uuid NOT NULL,
  "section_id" uuid,
  "created_by" uuid NOT NULL,
  "owner_id" uuid NOT NULL,
  "published_version_id" uuid,
  "draft_version_id" uuid,
  "sort_order" integer NOT NULL DEFAULT 0,
  "created_at" timestamptz NOT NULL DEFAULT (now()),
  "updated_at" timestamptz NOT NULL DEFAULT (now()),
  "archived_at" timestamptz,
  "deleted_at" timestamptz
);

CREATE TABLE "article_versions" (
  "id" uuid PRIMARY KEY,
  "article_id" uuid NOT NULL,
  "version_number" integer NOT NULL,
  "title" varchar(255) NOT NULL,
  "content_json" jsonb NOT NULL,
  "content_text" text NOT NULL,
  "status" article_version_status NOT NULL,
  "created_by" uuid NOT NULL,
  "last_updated_by" uuid NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT (now()),
  "updated_at" timestamptz NOT NULL DEFAULT (now()),
  "published_at" timestamptz,
  "archived_at" timestamptz
);

CREATE TABLE "article_user_permissions" (
  "article_id" uuid NOT NULL,
  "user_id" uuid NOT NULL,
  "permission_id" uuid NOT NULL,
  "effect" permission_effect NOT NULL,
  "granted_by" uuid NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT (now()),
  "updated_at" timestamptz NOT NULL DEFAULT (now()),
  PRIMARY KEY ("article_id", "user_id", "permission_id")
);

CREATE TABLE "article_role_permissions" (
  "article_id" uuid NOT NULL,
  "role_id" uuid NOT NULL,
  "permission_id" uuid NOT NULL,
  "effect" permission_effect NOT NULL,
  "granted_by" uuid NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT (now()),
  "updated_at" timestamptz NOT NULL DEFAULT (now()),
  PRIMARY KEY ("article_id", "role_id", "permission_id")
);

CREATE TABLE "article_version_links" (
  "source_version_id" uuid NOT NULL,
  "target_article_id" uuid NOT NULL,
  "created_at" timestamptz NOT NULL DEFAULT (now()),
  PRIMARY KEY ("source_version_id", "target_article_id")
);

CREATE TABLE "audit_events" (
  "id" uuid PRIMARY KEY,
  "actor_user_id" uuid,
  "action" varchar(100) NOT NULL,
  "entity_type" varchar(50) NOT NULL,
  "entity_id" uuid,
  "metadata" jsonb,
  "created_at" timestamptz NOT NULL DEFAULT (now())
);

CREATE UNIQUE INDEX "roles_key_active_idx" ON "roles" ("key")
  WHERE "deleted_at" IS NULL;

CREATE UNIQUE INDEX "roles_name_active_idx" ON "roles" ("name")
  WHERE "deleted_at" IS NULL;

CREATE INDEX ON "role_permissions" ("permission_id");

CREATE UNIQUE INDEX "users_email_active_idx" ON "users" ("email")
  WHERE "deleted_at" IS NULL;

CREATE INDEX ON "user_roles" ("role_id");

CREATE INDEX ON "user_permissions" ("permission_id");

CREATE UNIQUE INDEX ON "refresh_tokens" ("token_hash");

CREATE INDEX ON "refresh_tokens" ("user_id");

CREATE INDEX ON "refresh_tokens" ("expires_at");

CREATE UNIQUE INDEX "article_types_key_active_idx" ON "article_types" ("key")
  WHERE "deleted_at" IS NULL;

CREATE UNIQUE INDEX "article_types_name_active_idx" ON "article_types" ("name")
  WHERE "deleted_at" IS NULL;

CREATE UNIQUE INDEX "article_levels_key_active_idx" ON "article_levels" ("key")
  WHERE "deleted_at" IS NULL;

CREATE UNIQUE INDEX "article_levels_name_active_idx" ON "article_levels" ("name")
  WHERE "deleted_at" IS NULL;

CREATE INDEX ON "article_levels" ("sort_order");

CREATE INDEX ON "role_article_type_permissions" ("article_type_id");

CREATE INDEX ON "role_article_type_permissions" ("permission_id");

CREATE INDEX ON "user_article_type_permissions" ("article_type_id");

CREATE INDEX ON "user_article_type_permissions" ("permission_id");

CREATE INDEX ON "role_article_level_permissions" ("article_level_id");

CREATE INDEX ON "role_article_level_permissions" ("permission_id");

CREATE INDEX ON "user_article_level_permissions" ("article_level_id");

CREATE INDEX ON "user_article_level_permissions" ("permission_id");

CREATE UNIQUE INDEX "sections_slug_active_idx" ON "sections" ("slug")
  WHERE "deleted_at" IS NULL;

CREATE INDEX ON "sections" ("parent_id");

CREATE INDEX ON "sections" ("sort_order");

CREATE UNIQUE INDEX "articles_slug_active_idx" ON "articles" ("slug")
  WHERE "deleted_at" IS NULL;

CREATE INDEX ON "articles" ("article_type_id");

CREATE INDEX ON "articles" ("article_level_id");

CREATE INDEX ON "articles" ("section_id");

CREATE INDEX ON "articles" ("created_by");

CREATE INDEX ON "articles" ("owner_id");

CREATE INDEX ON "articles" ("published_version_id");

CREATE INDEX ON "articles" ("draft_version_id");

CREATE UNIQUE INDEX ON "article_versions" ("article_id", "version_number");

CREATE UNIQUE INDEX ON "article_versions" ("article_id", "id");

CREATE INDEX ON "article_versions" ("article_id");

CREATE INDEX ON "article_versions" ("status");

CREATE INDEX ON "article_versions" ("created_by");

CREATE INDEX ON "article_versions" ("last_updated_by");

CREATE INDEX ON "article_user_permissions" ("user_id");

CREATE INDEX ON "article_user_permissions" ("permission_id");

CREATE INDEX ON "article_role_permissions" ("role_id");

CREATE INDEX ON "article_role_permissions" ("permission_id");

CREATE INDEX ON "article_version_links" ("target_article_id");

CREATE INDEX ON "audit_events" ("actor_user_id");

CREATE INDEX ON "audit_events" ("entity_type", "entity_id");

CREATE INDEX ON "audit_events" ("action");

CREATE INDEX ON "audit_events" ("created_at");

-- Cursor pagination indexes. UUIDv7 values provide the stable ordering key.
CREATE INDEX "sections_parent_cursor_idx"
  ON "sections" ("parent_id", "sort_order", "id" DESC)
  WHERE "deleted_at" IS NULL;

CREATE INDEX "articles_section_cursor_idx"
  ON "articles" ("section_id", "id" DESC)
  WHERE "deleted_at" IS NULL;
CREATE INDEX "articles_type_cursor_idx"
  ON "articles" ("article_type_id", "id" DESC)
  WHERE "deleted_at" IS NULL;
CREATE INDEX "articles_level_cursor_idx"
  ON "articles" ("article_level_id", "id" DESC)
  WHERE "deleted_at" IS NULL;
CREATE INDEX "articles_owner_cursor_idx"
  ON "articles" ("owner_id", "id" DESC)
  WHERE "deleted_at" IS NULL;

CREATE INDEX "article_versions_article_cursor_idx"
  ON "article_versions" ("article_id", "id" DESC);
CREATE INDEX "article_versions_status_cursor_idx"
  ON "article_versions" ("article_id", "status", "id" DESC);
CREATE INDEX "audit_events_cursor_idx"
  ON "audit_events" ("id" DESC);

-- pg_trgm indexes support substring searches using ILIKE '%query%'.
CREATE INDEX "permissions_key_trgm_idx"
  ON "permissions" USING GIN ("key" gin_trgm_ops);
CREATE INDEX "users_email_trgm_idx"
  ON "users" USING GIN ("email" gin_trgm_ops)
  WHERE "deleted_at" IS NULL;
CREATE INDEX "roles_name_trgm_idx"
  ON "roles" USING GIN ("name" gin_trgm_ops)
  WHERE "deleted_at" IS NULL;
CREATE INDEX "sections_name_trgm_idx"
  ON "sections" USING GIN ("name" gin_trgm_ops)
  WHERE "deleted_at" IS NULL;
CREATE INDEX "sections_slug_trgm_idx"
  ON "sections" USING GIN ("slug" gin_trgm_ops)
  WHERE "deleted_at" IS NULL;
CREATE INDEX "article_types_name_trgm_idx"
  ON "article_types" USING GIN ("name" gin_trgm_ops)
  WHERE "deleted_at" IS NULL;
CREATE INDEX "article_versions_title_trgm_idx"
  ON "article_versions" USING GIN ("title" gin_trgm_ops);
CREATE INDEX "article_versions_content_text_trgm_idx"
  ON "article_versions" USING GIN ("content_text" gin_trgm_ops);

ALTER TABLE "role_permissions" ADD FOREIGN KEY ("role_id") REFERENCES "roles" ("id") ON DELETE CASCADE DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "role_permissions" ADD FOREIGN KEY ("permission_id") REFERENCES "permissions" ("id") ON DELETE CASCADE DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "user_roles" ADD FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON DELETE CASCADE DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "user_roles" ADD FOREIGN KEY ("role_id") REFERENCES "roles" ("id") ON DELETE CASCADE DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "user_roles" ADD FOREIGN KEY ("assigned_by") REFERENCES "users" ("id") ON DELETE RESTRICT DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "user_permissions" ADD FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON DELETE CASCADE DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "user_permissions" ADD FOREIGN KEY ("permission_id") REFERENCES "permissions" ("id") ON DELETE CASCADE DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "user_permissions" ADD FOREIGN KEY ("granted_by") REFERENCES "users" ("id") ON DELETE RESTRICT DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "refresh_tokens" ADD FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON DELETE CASCADE DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "role_article_type_permissions" ADD FOREIGN KEY ("role_id") REFERENCES "roles" ("id") ON DELETE CASCADE DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "role_article_type_permissions" ADD FOREIGN KEY ("article_type_id") REFERENCES "article_types" ("id") ON DELETE CASCADE DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "role_article_type_permissions" ADD FOREIGN KEY ("permission_id") REFERENCES "permissions" ("id") ON DELETE CASCADE DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "user_article_type_permissions" ADD FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON DELETE CASCADE DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "user_article_type_permissions" ADD FOREIGN KEY ("article_type_id") REFERENCES "article_types" ("id") ON DELETE CASCADE DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "user_article_type_permissions" ADD FOREIGN KEY ("permission_id") REFERENCES "permissions" ("id") ON DELETE CASCADE DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "user_article_type_permissions" ADD FOREIGN KEY ("granted_by") REFERENCES "users" ("id") ON DELETE RESTRICT DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "role_article_level_permissions" ADD FOREIGN KEY ("role_id") REFERENCES "roles" ("id") ON DELETE CASCADE DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "role_article_level_permissions" ADD FOREIGN KEY ("article_level_id") REFERENCES "article_levels" ("id") ON DELETE CASCADE DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "role_article_level_permissions" ADD FOREIGN KEY ("permission_id") REFERENCES "permissions" ("id") ON DELETE CASCADE DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "user_article_level_permissions" ADD FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON DELETE CASCADE DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "user_article_level_permissions" ADD FOREIGN KEY ("article_level_id") REFERENCES "article_levels" ("id") ON DELETE CASCADE DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "user_article_level_permissions" ADD FOREIGN KEY ("permission_id") REFERENCES "permissions" ("id") ON DELETE CASCADE DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "user_article_level_permissions" ADD FOREIGN KEY ("granted_by") REFERENCES "users" ("id") ON DELETE RESTRICT DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "sections" ADD FOREIGN KEY ("parent_id") REFERENCES "sections" ("id") ON DELETE RESTRICT DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "sections" ADD FOREIGN KEY ("created_by") REFERENCES "users" ("id") ON DELETE RESTRICT DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "articles" ADD FOREIGN KEY ("article_type_id") REFERENCES "article_types" ("id") ON DELETE RESTRICT DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "articles" ADD FOREIGN KEY ("article_level_id") REFERENCES "article_levels" ("id") ON DELETE RESTRICT DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "articles" ADD FOREIGN KEY ("section_id") REFERENCES "sections" ("id") ON DELETE SET NULL DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "articles" ADD FOREIGN KEY ("created_by") REFERENCES "users" ("id") ON DELETE RESTRICT DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "articles" ADD FOREIGN KEY ("owner_id") REFERENCES "users" ("id") ON DELETE RESTRICT DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "article_versions" ADD FOREIGN KEY ("article_id") REFERENCES "articles" ("id") ON DELETE CASCADE DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "article_versions" ADD FOREIGN KEY ("created_by") REFERENCES "users" ("id") ON DELETE RESTRICT DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "article_versions" ADD FOREIGN KEY ("last_updated_by") REFERENCES "users" ("id") ON DELETE RESTRICT DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "articles" ADD FOREIGN KEY ("id", "published_version_id") REFERENCES "article_versions" ("article_id", "id") ON DELETE RESTRICT DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "articles" ADD FOREIGN KEY ("id", "draft_version_id") REFERENCES "article_versions" ("article_id", "id") ON DELETE RESTRICT DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "article_user_permissions" ADD FOREIGN KEY ("article_id") REFERENCES "articles" ("id") ON DELETE CASCADE DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "article_user_permissions" ADD FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON DELETE CASCADE DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "article_user_permissions" ADD FOREIGN KEY ("permission_id") REFERENCES "permissions" ("id") ON DELETE CASCADE DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "article_user_permissions" ADD FOREIGN KEY ("granted_by") REFERENCES "users" ("id") ON DELETE RESTRICT DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "article_role_permissions" ADD FOREIGN KEY ("article_id") REFERENCES "articles" ("id") ON DELETE CASCADE DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "article_role_permissions" ADD FOREIGN KEY ("role_id") REFERENCES "roles" ("id") ON DELETE CASCADE DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "article_role_permissions" ADD FOREIGN KEY ("permission_id") REFERENCES "permissions" ("id") ON DELETE CASCADE DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "article_role_permissions" ADD FOREIGN KEY ("granted_by") REFERENCES "users" ("id") ON DELETE RESTRICT DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "article_version_links" ADD FOREIGN KEY ("source_version_id") REFERENCES "article_versions" ("id") ON DELETE CASCADE DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "article_version_links" ADD FOREIGN KEY ("target_article_id") REFERENCES "articles" ("id") ON DELETE CASCADE DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "audit_events" ADD FOREIGN KEY ("actor_user_id") REFERENCES "users" ("id") ON DELETE SET NULL DEFERRABLE INITIALLY IMMEDIATE;
