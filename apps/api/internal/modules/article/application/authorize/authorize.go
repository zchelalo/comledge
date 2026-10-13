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

var errListRulesUnavailable = apperror.New(
	apperror.Internal,
	"list_article_rules_unavailable",
	"list article authorization is not configured",
)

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

type BatchReader interface {
	ScopeRules(
		ctx context.Context,
		userID domain.UserID,
	) (Actor, error)
	ArticleRulesForArticles(
		ctx context.Context,
		userID domain.UserID,
		articleIDs []domain.ArticleID,
		base Actor,
	) (Actor, error)
}

type Checker struct {
	reader      Reader
	batchReader BatchReader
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
	batchReader, _ := reader.(BatchReader)
	return &Checker{
		reader:      reader,
		batchReader: batchReader,
	}
}

func (c *Checker) ScopeRules(
	ctx context.Context,
	userID domain.UserID,
) (Actor, error) {
	if c.batchReader == nil {
		return Actor{}, errListRulesUnavailable
	}
	return c.batchReader.ScopeRules(ctx, userID)
}

func (c *Checker) ArticleRulesForArticles(
	ctx context.Context,
	userID domain.UserID,
	articleIDs []domain.ArticleID,
	base Actor,
) (Actor, error) {
	if c.batchReader == nil {
		return Actor{}, errListRulesUnavailable
	}
	return c.batchReader.ArticleRulesForArticles(ctx, userID, articleIDs, base)
}

func (c *Checker) CandidateScopes(
	actor Actor,
	permission string,
) (bool, []domain.ArticleTypeID, []domain.ArticleLevelID) {
	if isSystemAdmin(actor, permission) || decideGlobal(actor, permission) == enums.PermissionEffectAllow {
		return true, nil, nil
	}
	typeIDs := make([]domain.ArticleTypeID, 0)
	for typeID, rules := range actor.TypeUser {
		if hasAllow(rules, permission) || hasRoleAllow(actor.TypeRole[typeID], permission) {
			typeIDs = append(typeIDs, typeID)
		}
	}
	for typeID, roleRules := range actor.TypeRole {
		if _, exists := actor.TypeUser[typeID]; !exists && hasRoleAllow(roleRules, permission) {
			typeIDs = append(typeIDs, typeID)
		}
	}
	levelIDs := make([]domain.ArticleLevelID, 0)
	for levelID, rules := range actor.LevelUser {
		if hasAllow(rules, permission) || hasRoleAllow(actor.LevelRole[levelID], permission) {
			levelIDs = append(levelIDs, levelID)
		}
	}
	for levelID, roleRules := range actor.LevelRole {
		if _, exists := actor.LevelUser[levelID]; !exists && hasRoleAllow(roleRules, permission) {
			levelIDs = append(levelIDs, levelID)
		}
	}
	return false, typeIDs, levelIDs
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

// AllowsTypeLevel reports whether an already-loaded actor may perform the
// permission for the given type and level pair. It applies the same precedence
// as CheckTypeLevel without querying the database again, so callers can filter
// catalog options without a per-option round trip.
func (c *Checker) AllowsTypeLevel(
	actor Actor,
	typeID domain.ArticleTypeID,
	levelID domain.ArticleLevelID,
	permission string,
) bool {
	if isSystemAdmin(actor, permission) {
		return true
	}
	switch decideTypeAndLevel(actor, typeID, levelID, permission) {
	case enums.PermissionEffectAllow:
		return true
	case enums.PermissionEffectDeny:
		return false
	}
	return decideGlobal(actor, permission) == enums.PermissionEffectAllow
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
	return c.CheckVisibleArticleWithActor(ctx, actor, actorID, article, articleType, permission)
}

func (c *Checker) CheckVisibleArticleWithActor(
	ctx context.Context,
	actor Actor,
	actorID domain.UserID,
	article domain.Article,
	articleType domain.ArticleType,
	permission string,
) error {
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

func (c *Checker) EffectiveArticleCapabilities(
	ctx context.Context,
	actorID domain.UserID,
	article domain.Article,
	articleType domain.ArticleType,
	keys []string,
) ([]string, error) {
	actor, err := c.reader.ArticleRules(
		ctx,
		actorID,
		article.ID(),
		article.ArticleTypeID(),
		article.ArticleLevelID(),
	)
	if err != nil {
		return nil, err
	}
	if !articleAllowed(actor, actorID, article, articleType, permissions.ArticleView) {
		return nil, ports.ErrArticleNotFound
	}
	result := make([]string, 0, len(keys))
	for _, key := range keys {
		if articleAllowed(actor, actorID, article, articleType, key) {
			result = append(result, key)
		}
	}
	return result, nil
}

// CheckArticlePermission loads the article rules once, enforces the required
// permission through CheckVisibleArticleWithActor, and reports whether the
// optional permission is also granted. The optional permission is never
// required and its absence is not logged as a denial, so callers can branch on
// an optional capability without noisy audit logs.
func (c *Checker) CheckArticlePermission(
	ctx context.Context,
	actorID domain.UserID,
	article domain.Article,
	articleType domain.ArticleType,
	required, optional string,
) (bool, error) {
	actor, err := c.reader.ArticleRules(
		ctx,
		actorID,
		article.ID(),
		article.ArticleTypeID(),
		article.ArticleLevelID(),
	)
	if err != nil {
		return false, err
	}
	if err := c.CheckVisibleArticleWithActor(ctx, actor, actorID, article, articleType, required); err != nil {
		return false, err
	}
	if optional == "" {
		return false, nil
	}
	return articleAllowed(actor, actorID, article, articleType, optional), nil
}

func articleAllowed(
	actor Actor,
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
	if ownerOwnAllowed(actor, actorID, article, permission) {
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

func hasAllow(rules []Rule, permission string) bool {
	for _, rule := range rules {
		if rule.Permission == permission && rule.Effect == enums.PermissionEffectAllow {
			return true
		}
	}
	return false
}

func hasRoleAllow(rules map[domain.RoleID][]Rule, permission string) bool {
	for _, roleRules := range rules {
		if hasAllow(roleRules, permission) {
			return true
		}
	}
	return false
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
	actor Actor,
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
