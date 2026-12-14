package authorize

import (
	"context"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
	"go.uber.org/zap"
)

func articleAllowed(
	actor ports.AuthorizationActor,
	actorID domain.UserID,
	article domain.Article,
	articleType domain.ArticleType,
	permission string,
) bool {
	if isSystemAdmin(actor, permission) {
		return true
	}
	if decision := decisionForRules(actor.ArticleUser[article.ID()], permission); decision != "" {
		return decision == enums.PermissionEffectAllow
	}
	if decision := decideArticleRoles(actor, article.ID(), permission); decision != "" {
		return decision == enums.PermissionEffectAllow
	}
	if article.OwnerID() == actorID && ownerAllows(articleType, permission) {
		return true
	}
	if decision := decideTypeAndLevel(
		actor,
		article.ArticleTypeID(),
		article.ArticleLevelID(),
		permission,
	); decision != "" {
		return decision == enums.PermissionEffectAllow
	}
	if decideGlobal(actor, permission) == enums.PermissionEffectAllow {
		return true
	}
	return ownerOwnAllowed(actor, actorID, article, permission)
}

func checkArticle(
	ctx context.Context,
	actor ports.AuthorizationActor,
	actorID domain.UserID,
	article domain.Article,
	articleType domain.ArticleType,
	permission string,
) error {
	if isSystemAdmin(actor, permission) {
		return nil
	}
	if decision := decisionForRules(actor.ArticleUser[article.ID()], permission); decision != "" {
		if decision == enums.PermissionEffectAllow {
			return nil
		}
		logDenied(ctx, "article_user", actorID, permission, article.ID().String())
		return ErrForbidden
	}
	if decision := decideArticleRoles(actor, article.ID(), permission); decision != "" {
		if decision == enums.PermissionEffectAllow {
			return nil
		}
		logDenied(ctx, "article_role", actorID, permission, article.ID().String())
		return ErrForbidden
	}
	if article.OwnerID() == actorID && ownerAllows(articleType, permission) {
		return nil
	}
	decision := decideTypeAndLevel(
		actor,
		article.ArticleTypeID(),
		article.ArticleLevelID(),
		permission,
	)
	if decision == enums.PermissionEffectAllow {
		return nil
	} else if decision == enums.PermissionEffectDeny {
		logDenied(ctx, "type_level", actorID, permission, article.ID().String())
		return ErrForbidden
	}
	if decideGlobal(actor, permission) == enums.PermissionEffectAllow {
		return nil
	}
	if ownerOwnAllowed(actor, actorID, article, permission) {
		return nil
	}
	logDenied(ctx, "global", actorID, permission, article.ID().String())
	return ErrForbidden
}

func isSystemAdmin(actor ports.AuthorizationActor, permission string) bool {
	return permission != permissions.SystemAdmin && decisionForRules(actor.Global, permissions.SystemAdmin) == enums.PermissionEffectAllow
}

func decideGlobal(actor ports.AuthorizationActor, permission string) enums.PermissionEffect {
	if decision := decisionForRules(actor.Global, permission); decision != "" {
		return decision
	}
	return decideRoleRules(actor.RoleIDs, actor.RoleGlobal, permission)
}

func decideTypeAndLevel(
	actor ports.AuthorizationActor,
	typeID domain.ArticleTypeID,
	levelID domain.ArticleLevelID,
	permission string,
) enums.PermissionEffect {
	userType := decisionForRules(actor.TypeUser[typeID], permission)
	userLevel := decisionForRules(actor.LevelUser[levelID], permission)
	if userType == enums.PermissionEffectDeny || userLevel == enums.PermissionEffectDeny {
		return enums.PermissionEffectDeny
	}
	if userType == enums.PermissionEffectAllow || userLevel == enums.PermissionEffectAllow {
		return enums.PermissionEffectAllow
	}
	roleType := decideRoleRules(actor.RoleIDs, actor.TypeRole[typeID], permission)
	roleLevel := decideRoleRules(actor.RoleIDs, actor.LevelRole[levelID], permission)
	if roleType == enums.PermissionEffectDeny || roleLevel == enums.PermissionEffectDeny {
		return enums.PermissionEffectDeny
	}
	if roleType == enums.PermissionEffectAllow || roleLevel == enums.PermissionEffectAllow {
		return enums.PermissionEffectAllow
	}
	return ""
}

func decideArticleRoles(actor ports.AuthorizationActor, articleID domain.ArticleID, permission string) enums.PermissionEffect {
	roleRules := make(map[domain.RoleID][]ports.AuthorizationRule)
	for _, roleID := range actor.RoleIDs {
		roleRules[roleID] = actor.ArticleRole[articleID][roleID]
	}
	return decideRoleRules(actor.RoleIDs, roleRules, permission)
}

func decideRoleRules(
	roleIDs []domain.RoleID,
	rules map[domain.RoleID][]ports.AuthorizationRule,
	permission string,
) enums.PermissionEffect {
	for _, roleID := range roleIDs {
		if decisionForRules(rules[roleID], permission) == enums.PermissionEffectDeny {
			return enums.PermissionEffectDeny
		}
	}
	for _, roleID := range roleIDs {
		if decisionForRules(rules[roleID], permission) == enums.PermissionEffectAllow {
			return enums.PermissionEffectAllow
		}
	}
	return ""
}

func decisionForRules(rules []ports.AuthorizationRule, permission string) enums.PermissionEffect {
	for _, rule := range rules {
		if rule.Permission == permission && rule.Effect == enums.PermissionEffectDeny {
			return enums.PermissionEffectDeny
		}
	}
	for _, rule := range rules {
		if rule.Permission == permission {
			return rule.Effect
		}
	}
	return ""
}

func hasAllow(rules []ports.AuthorizationRule, permission string) bool {
	for _, rule := range rules {
		if rule.Permission == permission && rule.Effect == enums.PermissionEffectAllow {
			return true
		}
	}
	return false
}

func hasRoleAllow(rules map[domain.RoleID][]ports.AuthorizationRule, permission string) bool {
	for _, roleRules := range rules {
		if hasAllow(roleRules, permission) {
			return true
		}
	}
	return false
}

func ownerAllows(articleType domain.ArticleType, permission string) bool {
	switch permission {
	case permissions.ArticleEdit:
		return articleType.OwnerCanEdit()
	case permissions.ArticleManagePermissions:
		return articleType.OwnerCanManagePermissions()
	default:
		return false
	}
}

// ownerOwnPermissions maps an article operation to the global capability that
// allows it only for the current owner.
var ownerOwnPermissions = map[string]string{
	permissions.ArticlePublish:       permissions.ArticlePublishOwn,
	permissions.ArticleArchive:       permissions.ArticleArchiveOwn,
	permissions.ArticleDelete:        permissions.ArticleDeleteOwn,
	permissions.ArticleReassignOwner: permissions.ArticleReassignOwnerOwn,
}

// ownerOwnAllowed grants an own-only operation for the current owner when the
// actor holds the matching global capability. It is evaluated after article,
// type and level rules, so an explicit deny at those scopes still wins.
func ownerOwnAllowed(
	actor ports.AuthorizationActor,
	actorID domain.UserID,
	article domain.Article,
	permission string,
) bool {
	ownPermission, ok := ownerOwnPermissions[permission]
	if !ok {
		return false
	}
	if article.OwnerID() != actorID {
		return false
	}
	return decideGlobal(actor, ownPermission) == enums.PermissionEffectAllow
}

func logDenied(ctx context.Context, scope string, actorID domain.UserID, permission, resourceID string) {
	log := middleware.LoggerFrom(ctx)
	fields := []zap.Field{
		zap.String("stage", "authorize"),
		zap.String("scope", scope),
		zap.String("actor_id", actorID.String()),
		zap.String("permission", permission),
	}
	if resourceID != "" {
		fields = append(fields, zap.String("resource_id", resourceID))
	}
	log.Warn("authorization denied", fields...)
}
