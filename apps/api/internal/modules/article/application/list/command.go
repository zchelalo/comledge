package list

import "uuid"

type Command struct {
	ActorID        uuid.UUID
	SectionID      *uuid.UUID
	ArticleTypeID  *uuid.UUID
	ArticleLevelID *uuid.UUID
	Search         string
	InContent      bool
	Cursor         string
	Limit          int32
}
