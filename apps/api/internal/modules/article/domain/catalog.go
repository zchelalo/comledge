package domain

import "time"

type ArticleType struct {
	id                        ArticleTypeID
	key                       string
	name                      string
	description               string
	ownerCanEdit              bool
	ownerCanManagePermissions bool
	requiresPublication       bool
	createdAt                 time.Time
	updatedAt                 time.Time
	deletedAt                 *time.Time
}

func NewArticleType(
	id ArticleTypeID,
	key, name, description string,
	ownerCanEdit, ownerCanManagePermissions, requiresPublication bool,
	now time.Time,
) ArticleType {
	return ArticleType{
		id:                        id,
		key:                       key,
		name:                      name,
		description:               description,
		ownerCanEdit:              ownerCanEdit,
		ownerCanManagePermissions: ownerCanManagePermissions,
		requiresPublication:       requiresPublication,
		createdAt:                 now,
		updatedAt:                 now,
	}
}

func RehydrateArticleType(
	id ArticleTypeID,
	key, name, description string,
	ownerCanEdit, ownerCanManagePermissions, requiresPublication bool,
	createdAt, updatedAt time.Time,
	deletedAt *time.Time,
) ArticleType {
	return ArticleType{
		id:                        id,
		key:                       key,
		name:                      name,
		description:               description,
		ownerCanEdit:              ownerCanEdit,
		ownerCanManagePermissions: ownerCanManagePermissions,
		requiresPublication:       requiresPublication,
		createdAt:                 createdAt,
		updatedAt:                 updatedAt,
		deletedAt:                 deletedAt,
	}
}

func (catalog ArticleType) ID() ArticleTypeID               { return catalog.id }
func (catalog ArticleType) Key() string                     { return catalog.key }
func (catalog ArticleType) Name() string                    { return catalog.name }
func (catalog ArticleType) Description() string             { return catalog.description }
func (catalog ArticleType) OwnerCanEdit() bool              { return catalog.ownerCanEdit }
func (catalog ArticleType) OwnerCanManagePermissions() bool { return catalog.ownerCanManagePermissions }
func (catalog ArticleType) RequiresPublication() bool       { return catalog.requiresPublication }
func (catalog ArticleType) CreatedAt() time.Time            { return catalog.createdAt }
func (catalog ArticleType) UpdatedAt() time.Time            { return catalog.updatedAt }
func (catalog ArticleType) DeletedAt() *time.Time           { return catalog.deletedAt }

func (catalog *ArticleType) SoftDelete(now time.Time) {
	catalog.deletedAt = &now
	catalog.updatedAt = now
}

func (catalog *ArticleType) Change(
	key, name, description string,
	ownerCanEdit, ownerCanManagePermissions, requiresPublication bool,
	now time.Time,
) {
	catalog.key = key
	catalog.name = name
	catalog.description = description
	catalog.ownerCanEdit = ownerCanEdit
	catalog.ownerCanManagePermissions = ownerCanManagePermissions
	catalog.requiresPublication = requiresPublication
	catalog.updatedAt = now
}

type ArticleLevel struct {
	id          ArticleLevelID
	key         string
	name        string
	description string
	sortOrder   int
	createdAt   time.Time
	updatedAt   time.Time
	deletedAt   *time.Time
}

func NewArticleLevel(id ArticleLevelID, key, name, description string, sortOrder int, now time.Time) ArticleLevel {
	return ArticleLevel{
		id:          id,
		key:         key,
		name:        name,
		description: description,
		sortOrder:   sortOrder,
		createdAt:   now,
		updatedAt:   now,
	}
}

func RehydrateArticleLevel(
	id ArticleLevelID,
	key, name, description string,
	sortOrder int,
	createdAt, updatedAt time.Time,
	deletedAt *time.Time,
) ArticleLevel {
	return ArticleLevel{
		id:          id,
		key:         key,
		name:        name,
		description: description,
		sortOrder:   sortOrder,
		createdAt:   createdAt,
		updatedAt:   updatedAt,
		deletedAt:   deletedAt,
	}
}

func (level ArticleLevel) ID() ArticleLevelID    { return level.id }
func (level ArticleLevel) Key() string           { return level.key }
func (level ArticleLevel) Name() string          { return level.name }
func (level ArticleLevel) Description() string   { return level.description }
func (level ArticleLevel) SortOrder() int        { return level.sortOrder }
func (level ArticleLevel) CreatedAt() time.Time  { return level.createdAt }
func (level ArticleLevel) UpdatedAt() time.Time  { return level.updatedAt }
func (level ArticleLevel) DeletedAt() *time.Time { return level.deletedAt }

func (level *ArticleLevel) SoftDelete(now time.Time) {
	level.deletedAt = &now
	level.updatedAt = now
}

func (level *ArticleLevel) Change(key, name, description string, sortOrder int, now time.Time) {
	level.key = key
	level.name = name
	level.description = description
	level.sortOrder = sortOrder
	level.updatedAt = now
}
