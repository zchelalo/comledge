package ports

import (
	"context"
	"time"
	"uuid"
)

type DirectoryUser struct {
	ID          uuid.UUID
	Email       string
	DisplayName string
}

type DirectoryRole struct {
	ID          uuid.UUID
	Key         string
	Name        string
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type DirectoryPermission struct {
	ID          uuid.UUID
	Key         string
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type DirectoryPage[T any] struct {
	Items      []T
	NextCursor string
	PrevCursor string
}

type DirectoryStore interface {
	Users(ctx context.Context, search, cursor string, limit int32) (DirectoryPage[DirectoryUser], error)
	Roles(ctx context.Context, search, cursor string, limit int32) (DirectoryPage[DirectoryRole], error)
	Permissions(ctx context.Context, search, cursor string, limit int32) (DirectoryPage[DirectoryPermission], error)
}
