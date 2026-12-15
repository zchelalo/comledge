package postgres

import (
	"context"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/db/pgerrors"
	articledb "github.com/zchelalo/comledge/apps/api/internal/db/sqlc/article"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	txpostgres "github.com/zchelalo/comledge/apps/api/internal/shared/tx/postgres"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"github.com/zchelalo/comledge/apps/api/pkg/pagination"
)

type directoryQueries interface {
	ListArticleDirectoryUsers(
		context.Context,
		articledb.ListArticleDirectoryUsersParams,
	) ([]articledb.ListArticleDirectoryUsersRow, error)
	ListArticleDirectoryUsersPrevious(context.Context, articledb.ListArticleDirectoryUsersPreviousParams) ([]articledb.ListArticleDirectoryUsersPreviousRow, error)
	ListArticleDirectoryRoles(
		context.Context,
		articledb.ListArticleDirectoryRolesParams,
	) ([]articledb.ListArticleDirectoryRolesRow, error)
	ListArticleDirectoryRolesPrevious(context.Context, articledb.ListArticleDirectoryRolesPreviousParams) ([]articledb.ListArticleDirectoryRolesPreviousRow, error)
	ListArticleDirectoryPermissions(
		context.Context,
		articledb.ListArticleDirectoryPermissionsParams,
	) ([]articledb.Permission, error)
	ListArticleDirectoryPermissionsPrevious(context.Context, articledb.ListArticleDirectoryPermissionsPreviousParams) ([]articledb.Permission, error)
}

type DirectoryRepository struct{ queries directoryQueries }

func NewDirectoryRepository(db articledb.DBTX) *DirectoryRepository {
	return &DirectoryRepository{queries: articledb.New(txpostgres.NewContextDBTX(db))}
}

var _ ports.DirectoryStore = (*DirectoryRepository)(nil)

func (repository *DirectoryRepository) Users(
	ctx context.Context,
	search, cursor string,
	limit int32,
) (ports.DirectoryPage[ports.DirectoryUser], error) {
	if limit <= 0 {
		return ports.DirectoryPage[ports.DirectoryUser]{}, apperror.ErrInvalidLimit
	}
	rows, direction, err := directoryRowsUsers(ctx, repository.queries, search, cursor, limit+1)
	if err != nil {
		return ports.DirectoryPage[ports.DirectoryUser]{}, mapDirectoryError("article.DirectoryRepository.Users", err)
	}
	more := len(rows) > int(limit)
	if more {
		rows = rows[:limit]
	}
	if direction == pagination.DirectionPrevious {
		reverseUsers(rows)
	}
	result := make([]ports.DirectoryUser, 0, len(rows))
	for _, row := range rows {
		result = append(result, ports.DirectoryUser{
			ID:          row.ID,
			Email:       row.Email,
			DisplayName: row.DisplayName,
		})
	}
	if len(rows) == 0 {
		return ports.DirectoryPage[ports.DirectoryUser]{Items: result}, nil
	}
	return directoryPage(result, direction, more, rows[0].ID, rows[len(rows)-1].ID), nil
}

func (repository *DirectoryRepository) Roles(
	ctx context.Context,
	search, cursor string,
	limit int32,
) (ports.DirectoryPage[ports.DirectoryRole], error) {
	if limit <= 0 {
		return ports.DirectoryPage[ports.DirectoryRole]{}, apperror.ErrInvalidLimit
	}
	rows, direction, err := directoryRowsRoles(ctx, repository.queries, search, cursor, limit+1)
	if err != nil {
		return ports.DirectoryPage[ports.DirectoryRole]{}, mapDirectoryError("article.DirectoryRepository.Roles", err)
	}
	more := len(rows) > int(limit)
	if more {
		rows = rows[:limit]
	}
	if direction == pagination.DirectionPrevious {
		reverseRoles(rows)
	}
	result := make([]ports.DirectoryRole, 0, len(rows))
	for _, row := range rows {
		createdAt, createdErr := timeOf(row.CreatedAt)
		updatedAt, updatedErr := timeOf(row.UpdatedAt)
		if createdErr != nil || updatedErr != nil {
			return ports.DirectoryPage[ports.DirectoryRole]{}, apperror.ErrMapping.At("article.DirectoryRepository.Roles.time").Because(
				firstError(createdErr, updatedErr),
			)
		}
		result = append(result, ports.DirectoryRole{
			ID: row.ID, Key: row.Key, Name: row.Name, Description: row.Description.String,
			CreatedAt: createdAt, UpdatedAt: updatedAt,
		})
	}
	if len(rows) == 0 {
		return ports.DirectoryPage[ports.DirectoryRole]{Items: result}, nil
	}
	return directoryPage(result, direction, more, rows[0].ID, rows[len(rows)-1].ID), nil
}

func (repository *DirectoryRepository) Permissions(
	ctx context.Context,
	search, cursor string,
	limit int32,
) (ports.DirectoryPage[ports.DirectoryPermission], error) {
	if limit <= 0 {
		return ports.DirectoryPage[ports.DirectoryPermission]{}, apperror.ErrInvalidLimit
	}
	rows, direction, err := directoryRowsPermissions(ctx, repository.queries, search, cursor, limit+1)
	if err != nil {
		return ports.DirectoryPage[ports.DirectoryPermission]{}, mapDirectoryError("article.DirectoryRepository.Permissions", err)
	}
	more := len(rows) > int(limit)
	if more {
		rows = rows[:limit]
	}
	if direction == pagination.DirectionPrevious {
		reversePermissions(rows)
	}
	result := make([]ports.DirectoryPermission, 0, len(rows))
	for _, row := range rows {
		createdAt, createdErr := timeOf(row.CreatedAt)
		updatedAt, updatedErr := timeOf(row.UpdatedAt)
		if createdErr != nil || updatedErr != nil {
			return ports.DirectoryPage[ports.DirectoryPermission]{}, apperror.ErrMapping.At("article.DirectoryRepository.Permissions.time").Because(
				firstError(createdErr, updatedErr),
			)
		}
		result = append(result, ports.DirectoryPermission{
			ID: row.ID, Key: row.Key, Description: row.Description,
			CreatedAt: createdAt, UpdatedAt: updatedAt,
		})
	}
	if len(rows) == 0 {
		return ports.DirectoryPage[ports.DirectoryPermission]{Items: result}, nil
	}
	return directoryPage(result, direction, more, rows[0].ID, rows[len(rows)-1].ID), nil
}

func directoryCursor(cursor string) (string, *uuid.UUID, error) {
	if cursor == "" {
		return "", nil, nil
	}
	direction, id, err := pagination.DecodeDirected(cursor)
	if err != nil {
		return "", nil, err
	}
	return direction, &id, nil
}

func directoryPage[T any](items []T, direction string, more bool, first, last uuid.UUID) ports.DirectoryPage[T] {
	result := ports.DirectoryPage[T]{Items: items}
	if direction == pagination.DirectionNext {
		result.PrevCursor = pagination.EncodeDirected(pagination.DirectionPrevious, first)
		if more {
			result.NextCursor = pagination.EncodeDirected(pagination.DirectionNext, last)
		}
	} else if direction == pagination.DirectionPrevious {
		result.NextCursor = pagination.EncodeDirected(pagination.DirectionNext, last)
		if more {
			result.PrevCursor = pagination.EncodeDirected(pagination.DirectionPrevious, first)
		}
	} else if more {
		result.NextCursor = pagination.EncodeDirected(pagination.DirectionNext, last)
	}
	return result
}

func directoryRowsUsers(ctx context.Context, q directoryQueries, search, cursor string, limit int32) ([]articledb.ListArticleDirectoryUsersRow, string, error) {
	direction, id, err := directoryCursor(cursor)
	if err != nil {
		return nil, "", err
	}
	if direction == pagination.DirectionPrevious {
		previous, e := q.ListArticleDirectoryUsersPrevious(ctx, articledb.ListArticleDirectoryUsersPreviousParams{
			CursorID:   *id,
			Search:     searchText(search),
			LimitCount: limit,
		})
		rows := make([]articledb.ListArticleDirectoryUsersRow, len(previous))
		for index, row := range previous {
			rows[index] = articledb.ListArticleDirectoryUsersRow{
				ID:          row.ID,
				Email:       row.Email,
				DisplayName: row.DisplayName,
			}
		}
		return rows, direction, e
	}
	rows, err := q.ListArticleDirectoryUsers(ctx, articledb.ListArticleDirectoryUsersParams{
		CursorID:   id,
		Search:     searchText(search),
		LimitCount: limit,
	})
	return rows, direction, err
}

func directoryRowsRoles(ctx context.Context, q directoryQueries, search, cursor string, limit int32) ([]articledb.ListArticleDirectoryRolesRow, string, error) {
	direction, id, err := directoryCursor(cursor)
	if err != nil {
		return nil, "", err
	}
	if direction == pagination.DirectionPrevious {
		previous, e := q.ListArticleDirectoryRolesPrevious(ctx, articledb.ListArticleDirectoryRolesPreviousParams{
			CursorID:   *id,
			Search:     searchText(search),
			LimitCount: limit,
		})
		rows := make([]articledb.ListArticleDirectoryRolesRow, len(previous))
		for index, row := range previous {
			rows[index] = articledb.ListArticleDirectoryRolesRow{
				ID:          row.ID,
				Key:         row.Key,
				Name:        row.Name,
				Description: row.Description,
				CreatedAt:   row.CreatedAt,
				UpdatedAt:   row.UpdatedAt,
			}
		}
		return rows, direction, e
	}
	rows, err := q.ListArticleDirectoryRoles(ctx, articledb.ListArticleDirectoryRolesParams{
		CursorID:   id,
		Search:     searchText(search),
		LimitCount: limit,
	})
	return rows, direction, err
}

func directoryRowsPermissions(ctx context.Context, q directoryQueries, search, cursor string, limit int32) ([]articledb.Permission, string, error) {
	direction, id, err := directoryCursor(cursor)
	if err != nil {
		return nil, "", err
	}
	if direction == pagination.DirectionPrevious {
		rows, e := q.ListArticleDirectoryPermissionsPrevious(ctx, articledb.ListArticleDirectoryPermissionsPreviousParams{
			CursorID:   *id,
			Search:     searchText(search),
			LimitCount: limit,
		})
		return rows, direction, e
	}
	rows, err := q.ListArticleDirectoryPermissions(ctx, articledb.ListArticleDirectoryPermissionsParams{
		CursorID:   id,
		Search:     searchText(search),
		LimitCount: limit,
	})
	return rows, direction, err
}

func reverseUsers(rows []articledb.ListArticleDirectoryUsersRow) {
	for i, j := 0, len(rows)-1; i < j; i, j = i+1, j-1 {
		rows[i], rows[j] = rows[j], rows[i]
	}
}

func reverseRoles(rows []articledb.ListArticleDirectoryRolesRow) {
	for i, j := 0, len(rows)-1; i < j; i, j = i+1, j-1 {
		rows[i], rows[j] = rows[j], rows[i]
	}
}

func reversePermissions(rows []articledb.Permission) {
	for i, j := 0, len(rows)-1; i < j; i, j = i+1, j-1 {
		rows[i], rows[j] = rows[j], rows[i]
	}
}

func firstError(first, second error) error {
	if first != nil {
		return first
	}
	return second
}

func mapDirectoryError(op string, err error) error {
	if _, ok := apperror.As(err); ok {
		return err
	}
	return pgerrors.Map(op, err)
}
