package ports

import (
	"context"
	"time"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
)

type ContributorStore interface {
	Upsert(ctx context.Context, articleID domain.ArticleID, userID domain.UserID, contributedAt time.Time) error
	ListByArticle(ctx context.Context, articleID domain.ArticleID) ([]domain.Contributor, error)
	LabelsByUserIDs(ctx context.Context, userIDs []domain.UserID) (map[domain.UserID]string, error)
}
