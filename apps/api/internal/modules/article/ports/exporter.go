package ports

import (
	"context"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
)

type Exporter interface {
	Export(
		ctx context.Context,
		article domain.Article,
		version domain.Version,
		format domain.ExportFormat,
	) (ExportedFile, error)
}

type ExportedFile struct {
	Data        []byte
	Filename    string
	ContentType string
}
