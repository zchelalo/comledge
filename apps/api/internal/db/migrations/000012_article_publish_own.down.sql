-- Refuse to remove the permission while any role or user still holds it: the
-- foreign keys cascade, so deleting it would silently drop active grants.
DO $$
BEGIN
  IF EXISTS (
    SELECT 1
    FROM role_permissions rp
    JOIN permissions p ON p.id = rp.permission_id
    WHERE p.key = 'article.publish_own'
  ) OR EXISTS (
    SELECT 1
    FROM user_permissions up
    JOIN permissions p ON p.id = up.permission_id
    WHERE p.key = 'article.publish_own'
  ) THEN
    RAISE EXCEPTION 'article.publish_own still has grants; revoke them before rolling back this migration';
  END IF;
END
$$;

DELETE FROM permissions WHERE key = 'article.publish_own';
