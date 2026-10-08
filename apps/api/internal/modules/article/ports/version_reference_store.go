package ports

import (
	"context"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
)

type VersionReferenceStore interface {
	ReferencesFile(
		ctx context.Context,
		articleID domain.ArticleID,
		fileID domain.ArticleFileID,
	) (bool, error)
}
