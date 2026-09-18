package domain

import "time"

type Role struct {
	id          RoleID
	key         Key
	name        Name
	description string
	createdAt   time.Time
	updatedAt   time.Time
	deletedAt   *time.Time
}

func NewRole(id RoleID, key Key, name Name, description string, now time.Time) Role {
	return Role{id: id, key: key, name: name, description: description, createdAt: now, updatedAt: now}
}

func RehydrateRole(
	id RoleID,
	key Key,
	name Name,
	description string,
	createdAt, updatedAt time.Time,
	deletedAt *time.Time,
) Role {
	return Role{
		id:          id,
		key:         key,
		name:        name,
		description: description,
		createdAt:   createdAt,
		updatedAt:   updatedAt,
		deletedAt:   deletedAt,
	}
}

func (role Role) ID() RoleID            { return role.id }
func (role Role) Key() Key              { return role.key }
func (role Role) Name() Name            { return role.name }
func (role Role) Description() string   { return role.description }
func (role Role) CreatedAt() time.Time  { return role.createdAt }
func (role Role) UpdatedAt() time.Time  { return role.updatedAt }
func (role Role) DeletedAt() *time.Time { return role.deletedAt }

func (role *Role) SoftDelete(now time.Time) {
	role.deletedAt = &now
	role.updatedAt = now
}

func (role *Role) Change(key Key, name Name, description string, now time.Time) {
	role.key = key
	role.name = name
	role.description = description
	role.updatedAt = now
}
