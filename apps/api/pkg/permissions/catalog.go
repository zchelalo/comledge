package permissions

type Scope string

const (
	ScopeGlobalUser   Scope = "global_user"
	ScopeGlobalRole   Scope = "global_role"
	ScopeArticleType  Scope = "article_type"
	ScopeArticleLevel Scope = "article_level"
	ScopeArticle      Scope = "article"
)

var catalogOrder = []string{
	SystemAdmin,
	ArticleCreate,
	ArticleView,
	ArticleEdit,
	ArticlePublish,
	ArticlePublishOwn,
	ArticleArchive,
	ArticleArchiveOwn,
	ArticleDelete,
	ArticleDeleteOwn,
	ArticleManagePermissions,
	ArticleViewAudit,
	ArticleReassignOwner,
	ArticleReassignOwnerOwn,
	ArticleExport,
	ArticleAssign,
	ArticleChangeStatus,
	UserManage,
	RoleManage,
	SectionManage,
	ArticleTypeManage,
	ArticleLevelManage,
}

var scopeOrder = []Scope{
	ScopeGlobalUser,
	ScopeGlobalRole,
	ScopeArticleType,
	ScopeArticleLevel,
	ScopeArticle,
}

const (
	SystemAdmin              = "system.admin"
	ArticleCreate            = "article.create"
	ArticleView              = "article.view"
	ArticleEdit              = "article.edit"
	ArticlePublish           = "article.publish"
	ArticlePublishOwn        = "article.publish_own"
	ArticleArchive           = "article.archive"
	ArticleArchiveOwn        = "article.archive_own"
	ArticleDelete            = "article.delete"
	ArticleDeleteOwn         = "article.delete_own"
	ArticleManagePermissions = "article.manage_permissions"
	ArticleViewAudit         = "article.view_audit"
	ArticleReassignOwner     = "article.reassign_owner"
	ArticleReassignOwnerOwn  = "article.reassign_owner_own"
	ArticleExport            = "article.export"
	ArticleAssign            = "article.assign"
	ArticleChangeStatus      = "article.change_status"
	UserManage               = "user.manage"
	RoleManage               = "role.manage"
	SectionManage            = "section.manage"
	ArticleTypeManage        = "article_type.manage"
	ArticleLevelManage       = "article_level.manage"
)

var scopes = map[string]map[Scope]struct{}{
	SystemAdmin: scopeSet(
		ScopeGlobalUser,
	), UserManage: scopeSet(ScopeGlobalUser, ScopeGlobalRole), RoleManage: scopeSet(ScopeGlobalUser, ScopeGlobalRole),
	SectionManage: scopeSet(
		ScopeGlobalUser,
		ScopeGlobalRole,
	), ArticleTypeManage: scopeSet(ScopeGlobalUser, ScopeGlobalRole), ArticleLevelManage: scopeSet(ScopeGlobalUser, ScopeGlobalRole),
	ArticleCreate: scopeSet(ScopeGlobalUser, ScopeGlobalRole, ScopeArticleType, ScopeArticleLevel),
	ArticleView: scopeSet(
		ScopeGlobalUser,
		ScopeGlobalRole,
		ScopeArticleType,
		ScopeArticleLevel,
		ScopeArticle,
	),
	ArticleEdit: scopeSet(
		ScopeGlobalUser,
		ScopeGlobalRole,
		ScopeArticleType,
		ScopeArticleLevel,
		ScopeArticle,
	),
	ArticlePublish: scopeSet(
		ScopeGlobalUser,
		ScopeGlobalRole,
		ScopeArticleType,
		ScopeArticleLevel,
		ScopeArticle,
	),
	// Publishing your own articles is a global capability: ownership is checked
	// against the article, not granted per article/type/level.
	ArticlePublishOwn: scopeSet(
		ScopeGlobalUser,
		ScopeGlobalRole,
	),
	// Owning a destructive action is likewise global; the owner check happens
	// against the article at authorization time.
	ArticleArchiveOwn: scopeSet(
		ScopeGlobalUser,
		ScopeGlobalRole,
	),
	ArticleDeleteOwn: scopeSet(
		ScopeGlobalUser,
		ScopeGlobalRole,
	),
	ArticleReassignOwnerOwn: scopeSet(
		ScopeGlobalUser,
		ScopeGlobalRole,
	),
	ArticleArchive: scopeSet(
		ScopeGlobalUser,
		ScopeGlobalRole,
		ScopeArticleType,
		ScopeArticleLevel,
		ScopeArticle,
	),
	ArticleDelete: scopeSet(
		ScopeGlobalUser,
		ScopeGlobalRole,
		ScopeArticleType,
		ScopeArticleLevel,
		ScopeArticle,
	),
	ArticleManagePermissions: scopeSet(
		ScopeGlobalUser,
		ScopeGlobalRole,
		ScopeArticleType,
		ScopeArticleLevel,
		ScopeArticle,
	),
	ArticleViewAudit: scopeSet(
		ScopeGlobalUser,
		ScopeGlobalRole,
		ScopeArticleType,
		ScopeArticleLevel,
		ScopeArticle,
	),
	ArticleReassignOwner: scopeSet(
		ScopeGlobalUser,
		ScopeGlobalRole,
		ScopeArticleType,
		ScopeArticleLevel,
		ScopeArticle,
	),
	ArticleExport: scopeSet(
		ScopeGlobalUser,
		ScopeGlobalRole,
		ScopeArticleType,
		ScopeArticleLevel,
		ScopeArticle,
	),
	ArticleAssign: scopeSet(
		ScopeGlobalUser,
		ScopeGlobalRole,
		ScopeArticleType,
		ScopeArticleLevel,
		ScopeArticle,
	),
	ArticleChangeStatus: scopeSet(
		ScopeGlobalUser,
		ScopeGlobalRole,
		ScopeArticleType,
		ScopeArticleLevel,
		ScopeArticle,
	),
}

func scopeSet(values ...Scope) map[Scope]struct{} {
	result := make(map[Scope]struct{}, len(values))
	for _, value := range values {
		result[value] = struct{}{}
	}
	return result
}

func Known(key string) bool { _, ok := scopes[key]; return ok }

func AllowsScope(key string, scope Scope) bool {
	allowed, ok := scopes[key]
	if !ok {
		return false
	}
	_, ok = allowed[scope]
	return ok
}

func Scopes(key string) []Scope {
	allowed, ok := scopes[key]
	if !ok {
		return nil
	}

	result := make([]Scope, 0, len(allowed))
	for _, scope := range scopeOrder {
		if _, ok := allowed[scope]; ok {
			result = append(result, scope)
		}
	}
	return result
}

func GlobalKeys() []string {
	result := make([]string, 0, len(catalogOrder))
	for _, key := range catalogOrder {
		if AllowsScope(key, ScopeGlobalUser) || AllowsScope(key, ScopeGlobalRole) {
			result = append(result, key)
		}
	}
	return result
}
