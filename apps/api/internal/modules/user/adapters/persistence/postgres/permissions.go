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

type permissionQueries interface {
	GetPermissionByID(context.Context, uuid.UUID) (userdb.Permission, error)
	GetPermissionByKey(context.Context, string) (userdb.Permission, error)
	ListPermissions(context.Context, userdb.ListPermissionsParams) ([]userdb.Permission, error)
}
type PermissionRepository struct{ q permissionQueries }

func NewPermissionRepository(db userdb.DBTX) *PermissionRepository {
	return &PermissionRepository{q: userdb.New(tx.NewContextDBTX(db))}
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
func (r *PermissionRepository) List(c context.Context, search, cursor string, limit int32) ([]domain.Permission, string, error) {
	if limit <= 0 {
		return nil, "", apperror.ErrInvalidLimit
	}
	var id *uuid.UUID
	if cursor != "" {
		v, e := pagination.DecodeCursor(cursor)
		if e != nil {
			return nil, "", apperror.ErrInvalidCursor.At("user.PermissionRepository.List").Because(e)
		}
		id = &v
	}
	v, e := r.q.ListPermissions(c, userdb.ListPermissionsParams{CursorID: id, Search: searchText(search), LimitCount: limit + 1})
	if e != nil {
		return nil, "", pgerrors.Map("user.PermissionRepository.List", e)
	}
	next := ""
	if len(v) > int(limit) {
		v = v[:limit]
		next = pagination.EncodeCursor(v[len(v)-1].ID)
	}
	out := make([]domain.Permission, 0, len(v))
	for _, row := range v {
		x, e := permissionFrom(row)
		if e != nil {
			return nil, "", apperror.ErrMapping.At("user.PermissionRepository.List").Because(e)
		}
		out = append(out, x)
	}
	return out, next, nil
}
