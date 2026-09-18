package domain

import "time"

type Section struct {
	id          SectionID
	parentID    *SectionID
	name        string
	slug        Slug
	description string
	sortOrder   int
	createdBy   UserID
	createdAt   time.Time
	updatedAt   time.Time
	deletedAt   *time.Time
}

func NewSection(
	id SectionID,
	parentID *SectionID,
	name string,
	slug Slug,
	description string,
	sortOrder int,
	createdBy UserID,
	now time.Time,
) Section {
	return Section{
		id:          id,
		parentID:    parentID,
		name:        name,
		slug:        slug,
		description: description,
		sortOrder:   sortOrder,
		createdBy:   createdBy,
		createdAt:   now,
		updatedAt:   now,
	}
}

func RehydrateSection(
	id SectionID,
	parentID *SectionID,
	name string,
	slug Slug,
	description string,
	sortOrder int,
	createdBy UserID,
	createdAt, updatedAt time.Time,
	deletedAt *time.Time,
) Section {
	return Section{
		id:          id,
		parentID:    parentID,
		name:        name,
		slug:        slug,
		description: description,
		sortOrder:   sortOrder,
		createdBy:   createdBy,
		createdAt:   createdAt,
		updatedAt:   updatedAt,
		deletedAt:   deletedAt,
	}
}

func (section Section) ID() SectionID         { return section.id }
func (section Section) ParentID() *SectionID  { return section.parentID }
func (section Section) Name() string          { return section.name }
func (section Section) Slug() Slug            { return section.slug }
func (section Section) Description() string   { return section.description }
func (section Section) SortOrder() int        { return section.sortOrder }
func (section Section) CreatedBy() UserID     { return section.createdBy }
func (section Section) CreatedAt() time.Time  { return section.createdAt }
func (section Section) UpdatedAt() time.Time  { return section.updatedAt }
func (section Section) DeletedAt() *time.Time { return section.deletedAt }

func (section *Section) SoftDelete(now time.Time) {
	section.deletedAt = &now
	section.updatedAt = now
}

func (section *Section) Change(
	parentID *SectionID,
	name string,
	slug Slug,
	description string,
	sortOrder int,
	now time.Time,
) {
	section.parentID = parentID
	section.name = name
	section.slug = slug
	section.description = description
	section.sortOrder = sortOrder
	section.updatedAt = now
}
