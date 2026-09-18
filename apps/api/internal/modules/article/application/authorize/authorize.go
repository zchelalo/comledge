package authorize

import (
	"context"
	"errors"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
	"go.uber.org/zap"
)

var ErrForbidden = apperror.New(apperror.Forbidden, "forbidden", "the requested operation is not allowed")

type Rule struct {
	Permission string
	Effect     enums.PermissionEffect
}

type Actor struct {
	UserID      domain.UserID
	RoleIDs     []domain.RoleID
	Global      []Rule
	RoleGlobal  map[domain.RoleID][]Rule
	ArticleUser map[domain.ArticleID][]Rule
	ArticleRole map[domain.ArticleID]map[domain.RoleID][]Rule
	TypeUser    map[domain.ArticleTypeID][]Rule
	TypeRole    map[domain.ArticleTypeID]map[domain.RoleID][]Rule
	LevelUser   map[domain.ArticleLevelID][]Rule
	LevelRole   map[domain.ArticleLevelID]map[domain.RoleID][]Rule
}

type Reader interface {
	GlobalRules(ctx context.Context, userID domain.UserID) (Actor, error)
	TypeLevelRules(
		ctx context.Context,
		userID domain.UserID,
		typeID domain.ArticleTypeID,
		levelID domain.ArticleLevelID,
	) (Actor, error)
	ArticleRules(
		ctx context.Context,
		userID domain.UserID,
		articleID domain.ArticleID,
		typeID domain.ArticleTypeID,
		levelID domain.ArticleLevelID,
	) (Actor, error)
}

type Checker struct {
	reader Reader
}

func (c *Checker) CheckGlobal(ctx context.Context, userID domain.UserID, permission string) error {
	actor, err := c.reader.GlobalRules(ctx, userID)
	if err != nil {
		return err
	}
	if isSystemAdmin(actor, permission) || decideGlobal(actor, permission) == enums.PermissionEffectAllow {
		return nil
	}
	logDenied(ctx, "global", userID, permission, "")
	return ErrForbidden
}

func NewChecker(
	reader Reader,
) *Checker {
	return &Checker{
		reader: reader,
	}
}

func (c *Checker) CheckTypeLevel(
	ctx context.Context,
	userID domain.UserID,
	typeID domain.ArticleTypeID,
	levelID domain.ArticleLevelID,
	permission string,
) error {
	actor, err := c.reader.TypeLevelRules(ctx, userID, typeID, levelID)
	if err != nil {
		return err
	}
	if isSystemAdmin(actor, permission) {
		return nil
	}
	if decision := decideTypeAndLevel(actor, typeID, levelID, permission); decision == enums.PermissionEffectAllow {
		return nil
	} else if decision == enums.PermissionEffectDeny {
		logDenied(ctx, "type_level", userID, permission, typeID.String()+":"+levelID.String())
		return ErrForbidden
	}
	if decideGlobal(actor, permission) == enums.PermissionEffectAllow {
		return nil
	}
	logDenied(ctx, "type_level", userID, permission, typeID.String()+":"+levelID.String())
	return ErrForbidden
}

func (c *Checker) CheckArticle(
	ctx context.Context,
	actorID domain.UserID,
	article domain.Article,
	articleType domain.ArticleType,
	permission string,
) error {
	actor, err := c.reader.ArticleRules(ctx, actorID, article.ID(), article.ArticleTypeID(), article.ArticleLevelID())
	if err != nil {
		return err
	}
	return checkArticle(ctx, actor, actorID, article, articleType, permission)
}

func (c *Checker) CheckVisibleArticle(
	ctx context.Context,
	actorID domain.UserID,
	article domain.Article,
	articleType domain.ArticleType,
	permission string,
) error {
	actor, err := c.reader.ArticleRules(ctx, actorID, article.ID(), article.ArticleTypeID(), article.ArticleLevelID())
	if err != nil {
		return err
	}
	if err := checkArticle(ctx, actor, actorID, article, articleType, permissions.ArticleView); err != nil {
		if errors.Is(err, ErrForbidden) {
			return ports.ErrArticleNotFound
		}
		return err
	}
	if permission == permissions.ArticleView {
		return nil
	}
	return checkArticle(ctx, actor, actorID, article, articleType, permission)
}

func checkArticle(
	ctx context.Context,
	actor Actor,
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
	logDenied(ctx, "global", actorID, permission, article.ID().String())
	return ErrForbidden
}

func isSystemAdmin(actor Actor, permission string) bool {
	return permission != "system.admin" && decisionForRules(actor.Global, "system.admin") == enums.PermissionEffectAllow
}

func decideGlobal(actor Actor, permission string) enums.PermissionEffect {
	if decision := decisionForRules(actor.Global, permission); decision != "" {
		return decision
	}
	return decideRoleRules(actor.RoleIDs, actor.RoleGlobal, permission)
}

func decideTypeAndLevel(
	actor Actor,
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

func decideArticleRoles(actor Actor, articleID domain.ArticleID, permission string) enums.PermissionEffect {
	roleRules := make(map[domain.RoleID][]Rule)
	for _, roleID := range actor.RoleIDs {
		roleRules[roleID] = actor.ArticleRole[articleID][roleID]
	}
	return decideRoleRules(actor.RoleIDs, roleRules, permission)
}

func decideRoleRules(
	roleIDs []domain.RoleID,
	rules map[domain.RoleID][]Rule,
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

func decisionForRules(rules []Rule, permission string) enums.PermissionEffect {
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

func ownerAllows(articleType domain.ArticleType, permission string) bool {
	switch permission {
	case "article.edit":
		return articleType.OwnerCanEdit()
	case "article.manage_permissions":
		return articleType.OwnerCanManagePermissions()
	default:
		return false
	}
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
