package ports

import (
	"context"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
)

type VersionStore interface {
	Create(ctx context.Context, version domain.Version) error
	ByID(ctx context.Context, id domain.VersionID) (domain.Version, error)
	ByIDForUpdate(ctx context.Context, id domain.VersionID) (domain.Version, error)
	ListByArticle(
		ctx context.Context,
		articleID domain.ArticleID,
		search, cursor string,
		limit int32,
	) ([]domain.Version, string, error)
	NextVersionNumber(ctx context.Context, articleID domain.ArticleID) (int, error)
	Update(ctx context.Context, version domain.Version) error
}
