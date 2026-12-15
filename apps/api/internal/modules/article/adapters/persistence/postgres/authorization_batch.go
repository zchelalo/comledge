package postgres

import (
	"context"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/db/pgerrors"
	articledb "github.com/zchelalo/comledge/apps/api/internal/db/sqlc/article"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
)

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
