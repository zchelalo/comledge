ALTER TABLE "users"
  DROP CONSTRAINT IF EXISTS "users_credential_version_nonnegative";

ALTER TABLE "users"
  DROP COLUMN IF EXISTS "credential_version";
