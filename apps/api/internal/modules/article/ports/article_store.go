package ports

import (
	"context"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
)

type ArticleStore interface {
	Create(ctx context.Context, article domain.Article) error
	ByID(ctx context.Context, id domain.ArticleID) (domain.Article, error)
	ByIDForUpdate(ctx context.Context, id domain.ArticleID) (domain.Article, error)
	List(ctx context.Context, query ArticleListQuery) (ArticleListResult, error)
	Update(ctx context.Context, article domain.Article) error
}

type ArticleListQuery struct {
	SectionID      *domain.SectionID
	ArticleTypeID  *domain.ArticleTypeID
	ArticleLevelID *domain.ArticleLevelID
	OwnerID        *domain.UserID
	Search         string
	Cursor         string
	Limit          int32
}

type ArticleListResult struct {
	Articles   []domain.Article
	NextCursor string
	PrevCursor string
}
