package ports

import (
	"context"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
)

// CreateOptionsStore provides the catalog reads needed to expose only the
// article type and level options the actor is allowed to create with.
type CreateOptionsStore interface {
	ActiveArticleTypeIDs(ctx context.Context) ([]domain.ArticleTypeID, error)
	ActiveArticleLevelIDs(ctx context.Context) ([]domain.ArticleLevelID, error)
	ListArticleTypesByIDs(
		ctx context.Context,
		ids []domain.ArticleTypeID,
		search, cursor string,
		limit int32,
	) ([]domain.ArticleType, string, string, error)
	ListArticleLevelsByIDs(
		ctx context.Context,
		ids []domain.ArticleLevelID,
		search, cursor string,
		limit int32,
	) ([]domain.ArticleLevel, string, string, error)
}
