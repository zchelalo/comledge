package ports

import (
	"context"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
)

type Exporter interface {
	Export(ctx context.Context, version domain.Version, format domain.ExportFormat) ([]byte, string, error)
}
