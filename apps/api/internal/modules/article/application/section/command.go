package section

import "uuid"

type Command struct {
	ActorID                 uuid.UUID
	SectionID               uuid.UUID
	ParentID                *uuid.UUID
	Name, Slug, Description string
	SortOrder               int
}

type ListCommand struct {
	ActorID        uuid.UUID
	ParentID       *uuid.UUID
	Search, Cursor string
	Limit          int32
}

type DeleteCommand struct{ ActorID, SectionID uuid.UUID }
