package list

import "uuid"

type Command struct {
	ActorID        uuid.UUID
	SectionID      *uuid.UUID
	SectionNone    bool
	ArticleTypeID  *uuid.UUID
	ArticleLevelID *uuid.UUID
	Search         string
	InContent      bool
	Collection     string
	Sort           string
	Cursor         string
	Limit          int32
}
