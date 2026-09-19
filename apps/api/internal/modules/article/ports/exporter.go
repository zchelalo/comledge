package ports

import (
	"context"
	"time"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
)

type Exporter interface {
	Export(
		ctx context.Context,
		article domain.Article,
		version domain.Version,
		format domain.ExportFormat,
		options ExportOptions,
	) (ExportedFile, error)
}

type ExportOptions struct {
	Language     string
	Location     *time.Location
	Contributors []string
}

type ExportedFile struct {
	Data        []byte
	Filename    string
	ContentType string
}
