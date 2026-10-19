ALTER TABLE "users"
  ADD COLUMN "credential_version" bigint NOT NULL DEFAULT 0;

ALTER TABLE "users"
  ADD CONSTRAINT "users_credential_version_nonnegative"
  CHECK ("credential_version" >= 0);
