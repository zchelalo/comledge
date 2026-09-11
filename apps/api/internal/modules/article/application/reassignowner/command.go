package reassignowner

import "uuid"

type Command struct{ ActorID, ArticleID, OwnerID uuid.UUID }
