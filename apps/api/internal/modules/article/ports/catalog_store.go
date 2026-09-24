package ports

import (
	"context"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
)

type CatalogStore interface {
	CreateArticleType(ctx context.Context, value domain.ArticleType) error
	ArticleTypeByID(ctx context.Context, id domain.ArticleTypeID) (domain.ArticleType, error)
	ArticleTypeByKey(ctx context.Context, key string) (domain.ArticleType, error)
	ArticleTypeByIDForUpdate(ctx context.Context, id domain.ArticleTypeID) (domain.ArticleType, error)
	UpdateArticleType(ctx context.Context, value domain.ArticleType) error
	CreateArticleLevel(ctx context.Context, value domain.ArticleLevel) error
	ArticleLevelByID(ctx context.Context, id domain.ArticleLevelID) (domain.ArticleLevel, error)
	ArticleLevelByKey(ctx context.Context, key string) (domain.ArticleLevel, error)
	ArticleLevelByIDForUpdate(ctx context.Context, id domain.ArticleLevelID) (domain.ArticleLevel, error)
	UpdateArticleLevel(ctx context.Context, value domain.ArticleLevel) error
	ListArticleTypes(ctx context.Context, search, cursor string, limit int32) ([]domain.ArticleType, string, string, error)
	ListArticleLevels(ctx context.Context, search, cursor string, limit int32) ([]domain.ArticleLevel, string, string, error)
}
