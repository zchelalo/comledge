DELETE FROM permissions
WHERE key IN (
  'system.admin',
  'article.create',
  'article.view',
  'article.edit',
  'article.publish',
  'article.archive',
  'article.delete',
  'article.manage_permissions',
  'article.view_audit',
  'article.reassign_owner',
  'article.export',
  'article.assign',
  'article.change_status',
  'user.manage',
  'role.manage',
  'section.manage',
  'article_type.manage',
  'article_level.manage'
);
