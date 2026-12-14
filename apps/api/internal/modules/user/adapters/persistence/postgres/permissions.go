package postgres

import (
	"context"
	"errors"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/zchelalo/comledge/apps/api/internal/db/pgerrors"
	userdb "github.com/zchelalo/comledge/apps/api/internal/db/sqlc/user"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/ports"
	txpostgres "github.com/zchelalo/comledge/apps/api/internal/shared/tx/postgres"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"github.com/zchelalo/comledge/apps/api/pkg/pagination"
)

type permissionQueries interface {
	GetPermissionByID(context.Context, uuid.UUID) (userdb.Permission, error)
	GetPermissionByKey(context.Context, string) (userdb.Permission, error)
	ListPermissions(context.Context, userdb.ListPermissionsParams) ([]userdb.Permission, error)
	ListPermissionsPrevious(context.Context, userdb.ListPermissionsPreviousParams) ([]userdb.Permission, error)
}

type PermissionRepository struct{ q permissionQueries }

func NewPermissionRepository(db userdb.DBTX) *PermissionRepository {
	return &PermissionRepository{q: userdb.New(txpostgres.NewContextDBTX(db))}
}

var _ ports.PermissionStore = (*PermissionRepository)(nil)

func (r *PermissionRepository) ByID(c context.Context, id domain.PermissionID) (domain.Permission, error) {
	v, e := r.q.GetPermissionByID(c, id.UUID())
	return r.one(v, e)
}

func (r *PermissionRepository) ByKey(c context.Context, k domain.Key) (domain.Permission, error) {
	v, e := r.q.GetPermissionByKey(c, k.String())
	return r.one(v, e)
}

func (r *PermissionRepository) one(v userdb.Permission, e error) (domain.Permission, error) {
	if errors.Is(e, pgx.ErrNoRows) {
		return domain.Permission{}, ports.ErrPermissionNotFound
	}
	if e != nil {
		return domain.Permission{}, pgerrors.Map("user.PermissionRepository.Get", e)
	}
	x, e := permissionFrom(v)
	if e != nil {
		return domain.Permission{}, apperror.ErrMapping.At("user.PermissionRepository.Get").Because(e)
	}
	return x, nil
}

func (r *PermissionRepository) List(
	c context.Context,
	search, cursor string,
	limit int32,
) ([]domain.Permission, string, string, error) {
	if limit <= 0 {
		return nil, "", "", apperror.ErrInvalidLimit
	}
	direction := ""
	var cursorID uuid.UUID
	if cursor != "" {
		var e error
		direction, cursorID, e = pagination.DecodeDirected(cursor)
		if e != nil {
			return nil, "", "", apperror.ErrInvalidCursor.At("user.PermissionRepository.List").Because(e)
		}
	}
	var v []userdb.Permission
	var e error
	if direction == pagination.DirectionPrevious {
		v, e = r.q.ListPermissionsPrevious(
			c,
			userdb.ListPermissionsPreviousParams{CursorID: cursorID, Search: searchText(search), LimitCount: limit + 1},
		)
	} else {
		var id *uuid.UUID
		if direction == pagination.DirectionNext {
			id = &cursorID
		}
		v, e = r.q.ListPermissions(c, userdb.ListPermissionsParams{CursorID: id, Search: searchText(search), LimitCount: limit + 1})
	}
	if e != nil {
		return nil, "", "", pgerrors.Map("user.PermissionRepository.List", e)
	}
	more := len(v) > int(limit)
	if more {
		v = v[:limit]
	}
	if direction == pagination.DirectionPrevious {
		reversePermissions(v)
	}
	next, prev := permissionCursors(v, direction, more)
	out := make([]domain.Permission, 0, len(v))
	for _, row := range v {
		x, e := permissionFrom(row)
		if e != nil {
			return nil, "", "", apperror.ErrMapping.At("user.PermissionRepository.List").Because(e)
		}
		out = append(out, x)
	}
	return out, next, prev, nil
}

func permissionCursors(rows []userdb.Permission, direction string, more bool) (string, string) {
	if len(rows) == 0 {
		return "", ""
	}
	next, prev := "", ""
	if direction == pagination.DirectionNext {
		prev = pagination.EncodeDirected(pagination.DirectionPrevious, rows[0].ID)
		if more {
			next = pagination.EncodeDirected(pagination.DirectionNext, rows[len(rows)-1].ID)
		}
	} else if direction == pagination.DirectionPrevious {
		next = pagination.EncodeDirected(pagination.DirectionNext, rows[len(rows)-1].ID)
		if more {
			prev = pagination.EncodeDirected(pagination.DirectionPrevious, rows[0].ID)
		}
	} else if more {
		next = pagination.EncodeDirected(pagination.DirectionNext, rows[len(rows)-1].ID)
	}
	return next, prev
}

func reversePermissions(rows []userdb.Permission) {
	for left, right := 0, len(rows)-1; left < right; left, right = left+1, right-1 {
		rows[left], rows[right] = rows[right], rows[left]
	}
}
