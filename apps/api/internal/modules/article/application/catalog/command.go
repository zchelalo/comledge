package catalog

import "uuid"

type TypeCommand struct {
	ActorID, TypeID                                              uuid.UUID
	Key, Name, Description                                       string
	OwnerCanEdit, OwnerCanManagePermissions, RequiresPublication bool
}

type LevelCommand struct {
	ActorID, LevelID       uuid.UUID
	Key, Name, Description string
	SortOrder              int
}

type DeleteCommand struct {
	ActorID   uuid.UUID
	CatalogID uuid.UUID
}
