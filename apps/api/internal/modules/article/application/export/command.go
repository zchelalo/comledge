package exportarticle

import (
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
)

type Command struct {
	ActorID   uuid.UUID
	ArticleID uuid.UUID
	Format    domain.ExportFormat
	Language  string
	Timezone  string
}
