package postgres

import (
	"context"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"

	"github.com/zchelalo/comledge/apps/api/internal/db/pgerrors"
	articledb "github.com/zchelalo/comledge/apps/api/internal/db/sqlc/article"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	txpostgres "github.com/zchelalo/comledge/apps/api/internal/shared/tx/postgres"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
)

type AuthorizationReader struct {
	q interface {
		LoadArticleGlobalRules(context.Context, uuid.UUID) ([]articledb.LoadArticleGlobalRulesRow, error)
		LoadArticleTypeRules(context.Context, articledb.LoadArticleTypeRulesParams) ([]articledb.LoadArticleTypeRulesRow, error)
		LoadArticleScopeRules(context.Context, uuid.UUID) ([]articledb.LoadArticleScopeRulesRow, error)
		LoadArticleLevelRules(context.Context, articledb.LoadArticleLevelRulesParams) ([]articledb.LoadArticleLevelRulesRow, error)
		LoadArticleRules(context.Context, articledb.LoadArticleRulesParams) ([]articledb.LoadArticleRulesRow, error)
		LoadArticleRulesBatch(context.Context, articledb.LoadArticleRulesBatchParams) ([]articledb.LoadArticleRulesBatchRow, error)
	}
}

func NewAuthorizationReader(db articledb.DBTX) *AuthorizationReader {
	return &AuthorizationReader{q: articledb.New(txpostgres.NewContextDBTX(db))}
}

var _ ports.AuthorizationReader = (*AuthorizationReader)(nil)
var _ ports.AuthorizationBatchReader = (*AuthorizationReader)(nil)

type actorRules struct {
	actor ports.AuthorizationActor
}

func newActor(userID domain.UserID) *actorRules {
	return &actorRules{
		actor: ports.AuthorizationActor{
			UserID:      userID,
			RoleIDs:     make([]domain.RoleID, 0),
			Global:      make([]ports.AuthorizationRule, 0),
			RoleGlobal:  make(map[domain.RoleID][]ports.AuthorizationRule),
			ArticleUser: make(map[domain.ArticleID][]ports.AuthorizationRule),
			ArticleRole: make(map[domain.ArticleID]map[domain.RoleID][]ports.AuthorizationRule),
			TypeUser:    make(map[domain.ArticleTypeID][]ports.AuthorizationRule),
			TypeRole:    make(map[domain.ArticleTypeID]map[domain.RoleID][]ports.AuthorizationRule),
			LevelUser:   make(map[domain.ArticleLevelID][]ports.AuthorizationRule),
			LevelRole:   make(map[domain.ArticleLevelID]map[domain.RoleID][]ports.AuthorizationRule),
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
	rule := ports.AuthorizationRule{Permission: permission, Effect: effect}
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
			rules.actor.ArticleRole[articleID] = make(map[domain.RoleID][]ports.AuthorizationRule)
		}
		rules.actor.ArticleRole[articleID][id] = append(rules.actor.ArticleRole[articleID][id], rule)
	case "type":
		if rules.actor.TypeRole[typeID] == nil {
			rules.actor.TypeRole[typeID] = make(map[domain.RoleID][]ports.AuthorizationRule)
		}
		rules.actor.TypeRole[typeID][id] = append(rules.actor.TypeRole[typeID][id], rule)
	case "level":
		if rules.actor.LevelRole[levelID] == nil {
			rules.actor.LevelRole[levelID] = make(map[domain.RoleID][]ports.AuthorizationRule)
		}
		rules.actor.LevelRole[levelID][id] = append(rules.actor.LevelRole[levelID][id], rule)
	}
	return nil
}

func (reader *AuthorizationReader) GlobalRules(ctx context.Context, userID domain.UserID) (ports.AuthorizationActor, error) {
	rules := newActor(userID)
	rows, err := reader.q.LoadArticleGlobalRules(ctx, userID.UUID())
	if err != nil {
		return ports.AuthorizationActor{}, pgerrors.Map("article.AuthorizationReader.GlobalRules", err)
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
			return ports.AuthorizationActor{}, err
		}
	}
	return rules.actor, nil
}

func (reader *AuthorizationReader) TypeLevelRules(
	ctx context.Context,
	userID domain.UserID,
	typeID domain.ArticleTypeID,
	levelID domain.ArticleLevelID,
) (ports.AuthorizationActor, error) {
	rules, err := reader.GlobalRules(ctx, userID)
	if err != nil {
		return ports.AuthorizationActor{}, err
	}
	acc := &actorRules{actor: rules}
	typeRows, err := reader.q.LoadArticleTypeRules(
		ctx,
		articledb.LoadArticleTypeRulesParams{ID: userID.UUID(), ArticleTypeID: typeID.UUID()},
	)
	if err != nil {
		return ports.AuthorizationActor{}, pgerrors.Map("article.AuthorizationReader.TypeRules", err)
	}
	for _, row := range typeRows {
		if err := acc.add("type", row.PermissionKey, row.Effect, row.RoleID, domain.ArticleID{}, typeID, levelID); err != nil {
			return ports.AuthorizationActor{}, err
		}
	}
	levelRows, err := reader.q.LoadArticleLevelRules(
		ctx,
		articledb.LoadArticleLevelRulesParams{ID: userID.UUID(), ArticleLevelID: levelID.UUID()},
	)
	if err != nil {
		return ports.AuthorizationActor{}, pgerrors.Map("article.AuthorizationReader.LevelRules", err)
	}
	for _, row := range levelRows {
		if err := acc.add("level", row.PermissionKey, row.Effect, row.RoleID, domain.ArticleID{}, typeID, levelID); err != nil {
			return ports.AuthorizationActor{}, err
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
) (ports.AuthorizationActor, error) {
	rules, err := reader.TypeLevelRules(ctx, userID, typeID, levelID)
	if err != nil {
		return ports.AuthorizationActor{}, err
	}
	acc := &actorRules{actor: rules}
	rows, err := reader.q.LoadArticleRules(
		ctx,
		articledb.LoadArticleRulesParams{ID: userID.UUID(), ArticleID: articleID.UUID()},
	)
	if err != nil {
		return ports.AuthorizationActor{}, pgerrors.Map("article.AuthorizationReader.ArticleRules", err)
	}
	for _, row := range rows {
		if err := acc.add("article", row.PermissionKey, row.Effect, row.RoleID, articleID, typeID, levelID); err != nil {
			return ports.AuthorizationActor{}, err
		}
	}
	return acc.actor, nil
}

func (reader *AuthorizationReader) ScopeRules(
	ctx context.Context,
	userID domain.UserID,
) (ports.AuthorizationActor, error) {
	rows, err := reader.q.LoadArticleScopeRules(ctx, userID.UUID())
	if err != nil {
		return ports.AuthorizationActor{}, pgerrors.Map("article.AuthorizationReader.ScopeRules", err)
	}
	acc := newActor(userID)
	for _, row := range rows {
		articleTypeID := domain.ArticleTypeID{}
		articleLevelID := domain.ArticleLevelID{}
		switch row.Scope {
		case "global":
		case "type":
			if row.ScopeID == nil {
				return ports.AuthorizationActor{}, apperror.ErrMapping.At("article.AuthorizationReader.ScopeRules.scope_id")
			}
			articleTypeID, err = domain.NewArticleTypeID(*row.ScopeID)
		case "level":
			if row.ScopeID == nil {
				return ports.AuthorizationActor{}, apperror.ErrMapping.At("article.AuthorizationReader.ScopeRules.scope_id")
			}
			articleLevelID, err = domain.NewArticleLevelID(*row.ScopeID)
		default:
			return ports.AuthorizationActor{}, apperror.ErrMapping.At("article.AuthorizationReader.ScopeRules.scope")
		}
		if err != nil {
			return ports.AuthorizationActor{}, apperror.ErrMapping.At("article.AuthorizationReader.ScopeRules.scope_id").Because(err)
		}
		if err = acc.add(
			row.Scope,
			row.PermissionKey,
			row.Effect,
			row.RoleID,
			domain.ArticleID{},
			articleTypeID,
			articleLevelID,
		); err != nil {
			return ports.AuthorizationActor{}, err
		}
	}

	return acc.actor, nil
}

func (reader *AuthorizationReader) ArticleRulesForArticles(
	ctx context.Context,
	userID domain.UserID,
	articleIDs []domain.ArticleID,
	base ports.AuthorizationActor,
) (ports.AuthorizationActor, error) {
	if len(articleIDs) == 0 {
		return base, nil
	}
	ids := make([]uuid.UUID, 0, len(articleIDs))
	for _, articleID := range articleIDs {
		ids = append(ids, articleID.UUID())
	}
	base.RoleIDs = append([]domain.RoleID(nil), base.RoleIDs...)
	base.ArticleUser = make(map[domain.ArticleID][]ports.AuthorizationRule)
	base.ArticleRole = make(map[domain.ArticleID]map[domain.RoleID][]ports.AuthorizationRule)
	acc := &actorRules{actor: base}
	articleRows, err := reader.q.LoadArticleRulesBatch(
		ctx,
		articledb.LoadArticleRulesBatchParams{
			UserID:     userID.UUID(),
			ArticleIds: ids,
		},
	)
	if err != nil {
		return ports.AuthorizationActor{}, pgerrors.Map("article.AuthorizationReader.ArticleRulesBatch", err)
	}
	for _, row := range articleRows {
		articleID, mappingErr := domain.NewArticleID(row.ArticleID)
		if mappingErr != nil {
			return ports.AuthorizationActor{}, apperror.ErrMapping.At("article.AuthorizationReader.ArticleRulesBatch.article_id").Because(mappingErr)
		}
		if err = acc.add(
			"article",
			row.PermissionKey,
			row.Effect,
			row.RoleID,
			articleID,
			domain.ArticleTypeID{},
			domain.ArticleLevelID{},
		); err != nil {
			return ports.AuthorizationActor{}, err
		}
	}
	return acc.actor, nil
}
