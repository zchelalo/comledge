-- Object deletion for article files is asynchronous: the row is scheduled when
-- the file is soft-deleted and the cleanup worker claims, retries, and records
-- the object removal. storage_delete_after holds the next attempt (or the claim
-- deadline) and becomes NULL once the object is gone; storage_deleted_at records
-- the successful removal.
ALTER TABLE article_files
  ADD COLUMN storage_delete_after timestamptz,
  ADD COLUMN storage_deleted_at timestamptz;

CREATE INDEX article_files_storage_cleanup_idx
  ON article_files (storage_delete_after, id)
  WHERE storage_delete_after IS NOT NULL AND storage_deleted_at IS NULL;

-- Reconcile files that were soft-deleted before object deletion was scheduled.
-- Deleting a missing object is idempotent, so a file whose object was already
-- removed is completed by the first worker pass instead of needing a one-off
-- job. The delay keeps a signed upload URL that was already issued from
-- recreating the object right after it is removed.
UPDATE article_files
SET storage_delete_after = GREATEST(deleted_at + interval '15 minutes', now())
WHERE deleted_at IS NOT NULL
  AND storage_deleted_at IS NULL
  AND storage_delete_after IS NULL;
