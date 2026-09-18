package ports

import (
	"context"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
)

type LinkStore interface {
	Create(ctx context.Context, link domain.VersionLink) error
	ListByVersion(
		ctx context.Context,
		versionID domain.VersionID,
		cursor string,
		limit int32,
	) ([]domain.VersionLink, string, error)
}
