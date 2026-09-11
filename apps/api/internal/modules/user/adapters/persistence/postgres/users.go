package postgres

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/zchelalo/comledge/apps/api/internal/db/pgerrors"
	userdb "github.com/zchelalo/comledge/apps/api/internal/db/sqlc/user"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"github.com/zchelalo/comledge/apps/api/pkg/pagination"
	"uuid"
)

type userQueries interface {
	GetUserByID(context.Context, uuid.UUID) (userdb.GetUserByIDRow, error)
	GetUserByIDForUpdate(context.Context, uuid.UUID) (userdb.GetUserByIDForUpdateRow, error)
	GetUserByEmail(context.Context, string) (userdb.GetUserByEmailRow, error)
	ListUsers(context.Context, userdb.ListUsersParams) ([]userdb.ListUsersRow, error)
	UpdateUser(context.Context, userdb.UpdateUserParams) (int64, error)
}
type UserRepository struct{ q userQueries }

func NewUserRepository(db userdb.DBTX) *UserRepository {
	return &UserRepository{q: userdb.New(tx.NewContextDBTX(db))}
}

var _ ports.UserStore = (*UserRepository)(nil)

func (r *UserRepository) ByID(c context.Context, id domain.UserID) (domain.User, error) {
	v, e := r.q.GetUserByID(c, id.UUID())
	if errors.Is(e, pgx.ErrNoRows) {
		return domain.User{}, ports.ErrUserNotFound
	}
	if e != nil {
		return domain.User{}, pgerrors.Map("user.UserRepository.ByID", e)
	}
	x, e := userFrom(v)
	if e != nil {
		return domain.User{}, apperror.ErrMapping.At("user.UserRepository.ByID").Because(e)
	}
	return x, nil
}

func (r *UserRepository) ByIDForUpdate(c context.Context, id domain.UserID) (domain.User, error) {
	row, err := r.q.GetUserByIDForUpdate(c, id.UUID())
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, ports.ErrUserNotFound
	}
	if err != nil {
		return domain.User{}, pgerrors.Map("user.UserRepository.ByIDForUpdate", err)
	}
	user, err := userFrom(userdb.GetUserByIDRow{ID: row.ID, Email: row.Email, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt, DeletedAt: row.DeletedAt})
	if err != nil {
		return domain.User{}, apperror.ErrMapping.At("user.UserRepository.ByIDForUpdate").Because(err)
	}
	return user, nil
}

func (r *UserRepository) ByEmail(c context.Context, m domain.Email) (domain.User, error) {
	v, e := r.q.GetUserByEmail(c, m.String())
	if errors.Is(e, pgx.ErrNoRows) {
		return domain.User{}, ports.ErrUserNotFound
	}
	if e != nil {
		return domain.User{}, pgerrors.Map("user.UserRepository.ByEmail", e)
	}
	x, e := userFrom(userdb.GetUserByIDRow{ID: v.ID, Email: v.Email, CreatedAt: v.CreatedAt, UpdatedAt: v.UpdatedAt, DeletedAt: v.DeletedAt})
	if e != nil {
		return domain.User{}, apperror.ErrMapping.At("user.UserRepository.ByEmail").Because(e)
	}
	return x, nil
}

func (r *UserRepository) Update(c context.Context, u domain.User) error {
	affected, e := r.q.UpdateUser(c, userdb.UpdateUserParams{ID: u.ID().UUID(), Email: u.Email().String(), UpdatedAt: ts(u.UpdatedAt()), DeletedAt: nts(u.DeletedAt())})
	if e != nil {
		return pgerrors.Map("user.UserRepository.Update", e)
	}
	if affected == 0 {
		return ports.ErrUserNotFound
	}
	return nil
}

func (r *UserRepository) List(c context.Context, search, cursor string, limit int32) ([]domain.User, string, error) {
	if limit <= 0 {
		return nil, "", apperror.ErrInvalidLimit
	}

	var cursorID *uuid.UUID
	if cursor != "" {
		decoded, err := pagination.DecodeCursor(cursor)
		if err != nil {
			return nil, "", apperror.ErrInvalidCursor.At("user.UserRepository.List").Because(err)
		}
		cursorID = &decoded
	}

	rows, err := r.q.ListUsers(c, userdb.ListUsersParams{Search: searchText(search), CursorID: cursorID, LimitCount: limit + 1})
	if err != nil {
		return nil, "", pgerrors.Map("user.UserRepository.List", err)
	}

	next := ""
	if len(rows) > int(limit) {
		rows = rows[:limit]
		next = pagination.EncodeCursor(rows[len(rows)-1].ID)
	}
	users := make([]domain.User, 0, len(rows))
	for _, row := range rows {
		user, err := userFrom(userdb.GetUserByIDRow{ID: row.ID, Email: row.Email, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt, DeletedAt: row.DeletedAt})
		if err != nil {
			return nil, "", apperror.ErrMapping.At("user.UserRepository.List").Because(err)
		}
		users = append(users, user)
	}

	return users, next, nil
}
