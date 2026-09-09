package domain

import "time"

type Permission struct {
	id          PermissionID
	key         Key
	description string
	createdAt   time.Time
	updatedAt   time.Time
}

func NewPermission(id PermissionID, key Key, description string, now time.Time) Permission {
	return Permission{id: id, key: key, description: description, createdAt: now, updatedAt: now}
}

func RehydratePermission(id PermissionID, key Key, description string, createdAt, updatedAt time.Time) Permission {
	return Permission{id: id, key: key, description: description, createdAt: createdAt, updatedAt: updatedAt}
}

func (permission Permission) ID() PermissionID     { return permission.id }
func (permission Permission) Key() Key             { return permission.key }
func (permission Permission) Description() string  { return permission.description }
func (permission Permission) CreatedAt() time.Time { return permission.createdAt }
func (permission Permission) UpdatedAt() time.Time { return permission.updatedAt }
