package ports

import (
	"context"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
)

type AuthorizationRule struct {
	Permission string
	Effect     enums.PermissionEffect
}

type AuthorizationActor struct {
	UserID      domain.UserID
	RoleIDs     []domain.RoleID
	Global      []AuthorizationRule
	RoleGlobal  map[domain.RoleID][]AuthorizationRule
	ArticleUser map[domain.ArticleID][]AuthorizationRule
	ArticleRole map[domain.ArticleID]map[domain.RoleID][]AuthorizationRule
	TypeUser    map[domain.ArticleTypeID][]AuthorizationRule
	TypeRole    map[domain.ArticleTypeID]map[domain.RoleID][]AuthorizationRule
	LevelUser   map[domain.ArticleLevelID][]AuthorizationRule
	LevelRole   map[domain.ArticleLevelID]map[domain.RoleID][]AuthorizationRule
}

type AuthorizationReader interface {
	GlobalRules(ctx context.Context, userID domain.UserID) (AuthorizationActor, error)
	TypeLevelRules(
		ctx context.Context,
		userID domain.UserID,
		typeID domain.ArticleTypeID,
		levelID domain.ArticleLevelID,
	) (AuthorizationActor, error)
	ArticleRules(
		ctx context.Context,
		userID domain.UserID,
		articleID domain.ArticleID,
		typeID domain.ArticleTypeID,
		levelID domain.ArticleLevelID,
	) (AuthorizationActor, error)
}

type AuthorizationBatchReader interface {
	ScopeRules(ctx context.Context, userID domain.UserID) (AuthorizationActor, error)
	ArticleRulesForArticles(
		ctx context.Context,
		userID domain.UserID,
		articleIDs []domain.ArticleID,
		base AuthorizationActor,
	) (AuthorizationActor, error)
}
