package postgres

import (
	"context"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/db/pgerrors"
	userdb "github.com/zchelalo/comledge/apps/api/internal/db/sqlc/user"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"github.com/zchelalo/comledge/apps/api/pkg/pagination"
)

func (r *UserRepository) List(
	c context.Context,
	search, cursor, status string,
	limit int32,
) ([]domain.User, string, string, error) {
	if limit <= 0 {
		return nil, "", "", apperror.ErrInvalidLimit
	}

	direction := ""
	var cursorID uuid.UUID
	if cursor != "" {
		var err error
		direction, cursorID, err = pagination.DecodeDirected(cursor)
		if err != nil {
			return nil, "", "", apperror.ErrInvalidCursor.At("user.UserRepository.List").Because(err)
		}
	}

	var rows []userdb.ListUsersRow
	if direction == pagination.DirectionPrevious {
		previous, err := r.q.ListUsersPrevious(
			c,
			userdb.ListUsersPreviousParams{
				Status:     status,
				Search:     searchText(search),
				CursorID:   cursorID,
				LimitCount: limit + 1,
			},
		)
		if err != nil {
			return nil, "", "", pgerrors.Map("user.UserRepository.List", err)
		}
		rows = make([]userdb.ListUsersRow, len(previous))
		for i, row := range previous {
			rows[i] = userdb.ListUsersRow(row)
		}
	} else {
		var id *uuid.UUID
		if direction == pagination.DirectionNext {
			id = &cursorID
		}
		var err error
		rows, err = r.q.ListUsers(
			c,
			userdb.ListUsersParams{
				Status:     status,
				Search:     searchText(search),
				CursorID:   id,
				LimitCount: limit + 1,
			},
		)
		if err != nil {
			return nil, "", "", pgerrors.Map("user.UserRepository.List", err)
		}
	}

	more := len(rows) > int(limit)
	if more {
		rows = rows[:limit]
	}
	if direction == pagination.DirectionPrevious {
		reverseUsers(rows)
	}
	next, prev := userCursors(rows, direction, more)
	users := make([]domain.User, 0, len(rows))
	for _, row := range rows {
		user, err := userFrom(
			userdb.GetUserByIDRow{
				ID:             row.ID,
				Email:          row.Email,
				FirstName:      row.FirstName,
				SecondName:     row.SecondName,
				FirstLastName:  row.FirstLastName,
				SecondLastName: row.SecondLastName,
				CreatedAt:      row.CreatedAt,
				UpdatedAt:      row.UpdatedAt,
				DeletedAt:      row.DeletedAt,
			},
		)
		if err != nil {
			return nil, "", "", apperror.ErrMapping.At("user.UserRepository.List").Because(err)
		}
		users = append(users, user)
	}

	return users, next, prev, nil
}

func userCursors(rows []userdb.ListUsersRow, direction string, more bool) (string, string) {
	if len(rows) == 0 {
		return "", ""
	}
	next, prev := "", ""
	if direction != "" {
		if direction == pagination.DirectionPrevious || more {
			next = pagination.EncodeDirected(pagination.DirectionNext, rows[len(rows)-1].ID)
		}
		if direction == pagination.DirectionNext || more && direction == pagination.DirectionPrevious {
			prev = pagination.EncodeDirected(pagination.DirectionPrevious, rows[0].ID)
		}
	} else if more {
		next = pagination.EncodeDirected(pagination.DirectionNext, rows[len(rows)-1].ID)
	}
	return next, prev
}

func reverseUsers(rows []userdb.ListUsersRow) {
	for left, right := 0, len(rows)-1; left < right; left, right = left+1, right-1 {
		rows[left], rows[right] = rows[right], rows[left]
	}
}
