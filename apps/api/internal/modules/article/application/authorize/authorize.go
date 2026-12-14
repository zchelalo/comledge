package authorize

import (
	"context"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
)

var ErrForbidden = apperror.New(apperror.Forbidden, "forbidden", "the requested operation is not allowed")

var errListRulesUnavailable = apperror.New(
	apperror.Internal,
	"list_article_rules_unavailable",
	"list article authorization is not configured",
)

type Checker struct {
	reader      ports.AuthorizationReader
	batchReader ports.AuthorizationBatchReader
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
	reader ports.AuthorizationReader,
) *Checker {
	batchReader, _ := reader.(ports.AuthorizationBatchReader)
	return &Checker{
		reader:      reader,
		batchReader: batchReader,
	}
}

func (c *Checker) ScopeRules(
	ctx context.Context,
	userID domain.UserID,
) (ports.AuthorizationActor, error) {
	if c.batchReader == nil {
		return ports.AuthorizationActor{}, errListRulesUnavailable
	}
	return c.batchReader.ScopeRules(ctx, userID)
}

func (c *Checker) ArticleRulesForArticles(
	ctx context.Context,
	userID domain.UserID,
	articleIDs []domain.ArticleID,
	base ports.AuthorizationActor,
) (ports.AuthorizationActor, error) {
	if c.batchReader == nil {
		return ports.AuthorizationActor{}, errListRulesUnavailable
	}
	return c.batchReader.ArticleRulesForArticles(ctx, userID, articleIDs, base)
}

func (c *Checker) CandidateScopes(
	actor ports.AuthorizationActor,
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
	actor ports.AuthorizationActor,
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
