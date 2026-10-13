DELETE FROM permissions
WHERE key IN (
  'article.archive_own',
  'article.delete_own',
  'article.reassign_owner_own'
);
