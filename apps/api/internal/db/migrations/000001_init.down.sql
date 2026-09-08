DROP TABLE IF EXISTS "audit_events" CASCADE;
DROP TABLE IF EXISTS "article_version_links" CASCADE;
DROP TABLE IF EXISTS "article_role_permissions" CASCADE;
DROP TABLE IF EXISTS "article_user_permissions" CASCADE;
DROP TABLE IF EXISTS "articles" CASCADE;
DROP TABLE IF EXISTS "article_versions" CASCADE;
DROP TABLE IF EXISTS "sections" CASCADE;
DROP TABLE IF EXISTS "user_article_level_permissions" CASCADE;
DROP TABLE IF EXISTS "role_article_level_permissions" CASCADE;
DROP TABLE IF EXISTS "user_article_type_permissions" CASCADE;
DROP TABLE IF EXISTS "role_article_type_permissions" CASCADE;
DROP TABLE IF EXISTS "article_levels" CASCADE;
DROP TABLE IF EXISTS "article_types" CASCADE;
DROP TABLE IF EXISTS "refresh_tokens" CASCADE;
DROP TABLE IF EXISTS "user_permissions" CASCADE;
DROP TABLE IF EXISTS "user_roles" CASCADE;
DROP TABLE IF EXISTS "users" CASCADE;
DROP TABLE IF EXISTS "role_permissions" CASCADE;
DROP TABLE IF EXISTS "roles" CASCADE;
DROP TABLE IF EXISTS "permissions" CASCADE;

DROP TYPE IF EXISTS "article_version_status";
DROP TYPE IF EXISTS "permission_effect";

DROP EXTENSION IF EXISTS pg_trgm;
