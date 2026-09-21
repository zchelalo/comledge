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
	ActorID        domain.UserID
	Collection     domain.ArticleCollection
	Search         string
	InContent      bool
	AllowAllView   bool
	AllowAllEdit   bool
	ViewTypeIDs    []domain.ArticleTypeID
	ViewLevelIDs   []domain.ArticleLevelID
	EditTypeIDs    []domain.ArticleTypeID
	EditLevelIDs   []domain.ArticleLevelID
	Cursor         string
	Limit          int32
}

type ArticleListResult struct {
	Items      []ArticleListItem
	NextCursor string
	PrevCursor string
}

type ArticleListItem struct {
	Article     domain.Article
	ArticleType domain.ArticleType
	Title       string
}
