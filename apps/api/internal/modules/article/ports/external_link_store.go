package ports

import (
	"context"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
)

type ExternalLinkStore interface {
	Create(ctx context.Context, link domain.ArticleExternalLink) error
	ByIDForUpdate(
		ctx context.Context,
		id domain.ArticleExternalLinkID,
	) (domain.ArticleExternalLink, error)
	ListByArticle(
		ctx context.Context,
		articleID domain.ArticleID,
		cursor string,
		limit int32,
	) ([]domain.ArticleExternalLink, string, error)
	Update(ctx context.Context, link domain.ArticleExternalLink) error
}
