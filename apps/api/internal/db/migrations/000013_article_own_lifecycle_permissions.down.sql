-- Refuse to remove the permissions while any role or user still holds one of
-- them: the foreign keys cascade, so deleting them would silently drop grants.
DO $$
BEGIN
  IF EXISTS (
    SELECT 1
    FROM role_permissions rp
    JOIN permissions p ON p.id = rp.permission_id
    WHERE p.key IN (
      'article.archive_own',
      'article.delete_own',
      'article.reassign_owner_own'
    )
  ) OR EXISTS (
    SELECT 1
    FROM user_permissions up
    JOIN permissions p ON p.id = up.permission_id
    WHERE p.key IN (
      'article.archive_own',
      'article.delete_own',
      'article.reassign_owner_own'
    )
  ) THEN
    RAISE EXCEPTION 'own-lifecycle permissions still have grants; revoke them before rolling back this migration';
  END IF;
END
$$;

DELETE FROM permissions
WHERE key IN (
  'article.archive_own',
  'article.delete_own',
  'article.reassign_owner_own'
);
