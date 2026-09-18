package confirmupload

import (
	"uuid"

	"github.com/zchelalo/comledge/apps/api/pkg/enums"
)

type Command struct {
	ActorID   uuid.UUID
	ArticleID uuid.UUID
	FileID    uuid.UUID
	Status    enums.ArticleFileStatus
}
