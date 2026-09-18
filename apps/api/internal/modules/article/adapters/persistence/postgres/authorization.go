package postgres

import (
	"context"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/db/pgerrors"
	articledb "github.com/zchelalo/comledge/apps/api/internal/db/sqlc/article"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
)

type AuthorizationReader struct {
	q interface {
		LoadArticleGlobalRules(context.Context, uuid.UUID) ([]articledb.LoadArticleGlobalRulesRow, error)
		LoadArticleTypeRules(context.Context, articledb.LoadArticleTypeRulesParams) ([]articledb.LoadArticleTypeRulesRow, error)
		LoadArticleLevelRules(context.Context, articledb.LoadArticleLevelRulesParams) ([]articledb.LoadArticleLevelRulesRow, error)
		LoadArticleRules(context.Context, articledb.LoadArticleRulesParams) ([]articledb.LoadArticleRulesRow, error)
	}
}

func NewAuthorizationReader(db articledb.DBTX) *AuthorizationReader {
	return &AuthorizationReader{q: articledb.New(tx.NewContextDBTX(db))}
}

var _ authorize.Reader = (*AuthorizationReader)(nil)

type actorRules struct {
	actor authorize.Actor
}

func newActor(userID domain.UserID) *actorRules {
	return &actorRules{
		actor: authorize.Actor{
			UserID:      userID,
			RoleIDs:     make([]domain.RoleID, 0),
			Global:      make([]authorize.Rule, 0),
			RoleGlobal:  make(map[domain.RoleID][]authorize.Rule),
			ArticleUser: make(map[domain.ArticleID][]authorize.Rule),
			ArticleRole: make(map[domain.ArticleID]map[domain.RoleID][]authorize.Rule),
			TypeUser:    make(map[domain.ArticleTypeID][]authorize.Rule),
			TypeRole:    make(map[domain.ArticleTypeID]map[domain.RoleID][]authorize.Rule),
			LevelUser:   make(map[domain.ArticleLevelID][]authorize.Rule),
			LevelRole:   make(map[domain.ArticleLevelID]map[domain.RoleID][]authorize.Rule),
		},
	}
}

func (rules *actorRules) addRole(id domain.RoleID) {
	for _, existing := range rules.actor.RoleIDs {
		if existing == id {
			return
		}
	}
	rules.actor.RoleIDs = append(rules.actor.RoleIDs, id)
}

func (rules *actorRules) add(
	scope string,
	permission string,
	effect enums.PermissionEffect,
	roleID *uuid.UUID,
	articleID domain.ArticleID,
	typeID domain.ArticleTypeID,
	levelID domain.ArticleLevelID,
) error {
	rule := authorize.Rule{Permission: permission, Effect: effect}
	if roleID == nil {
		switch scope {
		case "global":
			rules.actor.Global = append(rules.actor.Global, rule)
		case "article":
			rules.actor.ArticleUser[articleID] = append(rules.actor.ArticleUser[articleID], rule)
		case "type":
			rules.actor.TypeUser[typeID] = append(rules.actor.TypeUser[typeID], rule)
		case "level":
			rules.actor.LevelUser[levelID] = append(rules.actor.LevelUser[levelID], rule)
		}
		return nil
	}
	id, err := domain.NewRoleID(*roleID)
	if err != nil {
		return apperror.ErrMapping.At("article.AuthorizationReader.role_id").Because(err)
	}
	rules.addRole(id)
	switch scope {
	case "global":
		rules.actor.RoleGlobal[id] = append(rules.actor.RoleGlobal[id], rule)
	case "article":
		if rules.actor.ArticleRole[articleID] == nil {
			rules.actor.ArticleRole[articleID] = make(map[domain.RoleID][]authorize.Rule)
		}
		rules.actor.ArticleRole[articleID][id] = append(rules.actor.ArticleRole[articleID][id], rule)
	case "type":
		if rules.actor.TypeRole[typeID] == nil {
			rules.actor.TypeRole[typeID] = make(map[domain.RoleID][]authorize.Rule)
		}
		rules.actor.TypeRole[typeID][id] = append(rules.actor.TypeRole[typeID][id], rule)
	case "level":
		if rules.actor.LevelRole[levelID] == nil {
			rules.actor.LevelRole[levelID] = make(map[domain.RoleID][]authorize.Rule)
		}
		rules.actor.LevelRole[levelID][id] = append(rules.actor.LevelRole[levelID][id], rule)
	}
	return nil
}

func (reader *AuthorizationReader) GlobalRules(ctx context.Context, userID domain.UserID) (authorize.Actor, error) {
	rules := newActor(userID)
	rows, err := reader.q.LoadArticleGlobalRules(ctx, userID.UUID())
	if err != nil {
		return authorize.Actor{}, pgerrors.Map("article.AuthorizationReader.GlobalRules", err)
	}
	for _, row := range rows {
		err := rules.add(
			"global",
			row.PermissionKey,
			row.Effect,
			row.RoleID,
			domain.ArticleID{},
			domain.ArticleTypeID{},
			domain.ArticleLevelID{},
		)
		if err != nil {
			return authorize.Actor{}, err
		}
	}
	return rules.actor, nil
}

func (reader *AuthorizationReader) TypeLevelRules(
	ctx context.Context,
	userID domain.UserID,
	typeID domain.ArticleTypeID,
	levelID domain.ArticleLevelID,
) (authorize.Actor, error) {
	rules, err := reader.GlobalRules(ctx, userID)
	if err != nil {
		return authorize.Actor{}, err
	}
	acc := &actorRules{actor: rules}
	typeRows, err := reader.q.LoadArticleTypeRules(
		ctx,
		articledb.LoadArticleTypeRulesParams{ID: userID.UUID(), ArticleTypeID: typeID.UUID()},
	)
	if err != nil {
		return authorize.Actor{}, pgerrors.Map("article.AuthorizationReader.TypeRules", err)
	}
	for _, row := range typeRows {
		if err := acc.add("type", row.PermissionKey, row.Effect, row.RoleID, domain.ArticleID{}, typeID, levelID); err != nil {
			return authorize.Actor{}, err
		}
	}
	levelRows, err := reader.q.LoadArticleLevelRules(
		ctx,
		articledb.LoadArticleLevelRulesParams{ID: userID.UUID(), ArticleLevelID: levelID.UUID()},
	)
	if err != nil {
		return authorize.Actor{}, pgerrors.Map("article.AuthorizationReader.LevelRules", err)
	}
	for _, row := range levelRows {
		if err := acc.add("level", row.PermissionKey, row.Effect, row.RoleID, domain.ArticleID{}, typeID, levelID); err != nil {
			return authorize.Actor{}, err
		}
	}
	return acc.actor, nil
}

func (reader *AuthorizationReader) ArticleRules(
	ctx context.Context,
	userID domain.UserID,
	articleID domain.ArticleID,
	typeID domain.ArticleTypeID,
	levelID domain.ArticleLevelID,
) (authorize.Actor, error) {
	rules, err := reader.TypeLevelRules(ctx, userID, typeID, levelID)
	if err != nil {
		return authorize.Actor{}, err
	}
	acc := &actorRules{actor: rules}
	rows, err := reader.q.LoadArticleRules(
		ctx,
		articledb.LoadArticleRulesParams{ID: userID.UUID(), ArticleID: articleID.UUID()},
	)
	if err != nil {
		return authorize.Actor{}, pgerrors.Map("article.AuthorizationReader.ArticleRules", err)
	}
	for _, row := range rows {
		if err := acc.add("article", row.PermissionKey, row.Effect, row.RoleID, articleID, typeID, levelID); err != nil {
			return authorize.Actor{}, err
		}
	}
	return acc.actor, nil
}
