// Permission keys used by the UI to decide which affordances to render. The
// API remains the authority for access checks; these constants only avoid
// scattering literal strings across components.
export const PermissionKey = {
  ArticleArchive: 'article.archive',
  ArticleDelete: 'article.delete',
  ArticleEdit: 'article.edit',
  ArticleExport: 'article.export',
  ArticleManagePermissions: 'article.manage_permissions',
  ArticlePublish: 'article.publish',
  ArticleReassignOwner: 'article.reassign_owner',
  SystemAdmin: 'system.admin',
} as const
