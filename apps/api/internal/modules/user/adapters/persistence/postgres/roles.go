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

type roleQueries interface {
	CreateRole(context.Context, userdb.CreateRoleParams) error
	GetRoleByID(context.Context, uuid.UUID) (userdb.Role, error)
	GetRoleByKey(context.Context, string) (userdb.Role, error)
	GetRoleByIDForUpdate(context.Context, uuid.UUID) (userdb.Role, error)
	ListRoles(context.Context, userdb.ListRolesParams) ([]userdb.Role, error)
	ListRolesPrevious(context.Context, userdb.ListRolesPreviousParams) ([]userdb.Role, error)
	UpdateRole(context.Context, userdb.UpdateRoleParams) (int64, error)
}

type RoleRepository struct{ q roleQueries }

func NewRoleRepository(db userdb.DBTX) *RoleRepository {
	return &RoleRepository{q: userdb.New(txpostgres.NewContextDBTX(db))}
}

var _ ports.RoleStore = (*RoleRepository)(nil)

func (r *RoleRepository) Create(c context.Context, x domain.Role) error {
	e := r.q.CreateRole(
		c,
		userdb.CreateRoleParams{
			ID:          x.ID().UUID(),
			Key:         x.Key().String(),
			Name:        x.Name().String(),
			Description: text(x.Description()),
			CreatedAt:   ts(x.CreatedAt()),
			UpdatedAt:   ts(x.UpdatedAt()),
			DeletedAt:   nts(x.DeletedAt()),
		},
	)
	if e != nil {
		return pgerrors.Map("user.RoleRepository.Create", e)
	}
	return nil
}

func (r *RoleRepository) ByID(c context.Context, id domain.RoleID) (domain.Role, error) {
	v, e := r.q.GetRoleByID(c, id.UUID())
	if errors.Is(e, pgx.ErrNoRows) {
		return domain.Role{}, ports.ErrRoleNotFound
	}
	if e != nil {
		return domain.Role{}, pgerrors.Map("user.RoleRepository.ByID", e)
	}
	x, e := roleFrom(v)
	if e != nil {
		return domain.Role{}, apperror.ErrMapping.At("user.RoleRepository.ByID").Because(e)
	}
	return x, nil
}

func (r *RoleRepository) ByKey(c context.Context, key domain.Key) (domain.Role, error) {
	v, e := r.q.GetRoleByKey(c, key.String())
	if errors.Is(e, pgx.ErrNoRows) {
		return domain.Role{}, ports.ErrRoleNotFound
	}
	if e != nil {
		return domain.Role{}, pgerrors.Map("user.RoleRepository.ByKey", e)
	}
	x, e := roleFrom(v)
	if e != nil {
		return domain.Role{}, apperror.ErrMapping.At("user.RoleRepository.ByKey").Because(e)
	}
	return x, nil
}

func (r *RoleRepository) ByIDForUpdate(c context.Context, id domain.RoleID) (domain.Role, error) {
	v, e := r.q.GetRoleByIDForUpdate(c, id.UUID())
	if errors.Is(e, pgx.ErrNoRows) {
		return domain.Role{}, ports.ErrRoleNotFound
	}
	if e != nil {
		return domain.Role{}, pgerrors.Map("user.RoleRepository.ByIDForUpdate", e)
	}
	x, e := roleFrom(v)
	if e != nil {
		return domain.Role{}, apperror.ErrMapping.At("user.RoleRepository.ByIDForUpdate").Because(e)
	}
	return x, nil
}

func (r *RoleRepository) List(
	c context.Context,
	search, cursor string,
	limit int32,
) ([]domain.Role, string, string, error) {
	if limit <= 0 {
		return nil, "", "", apperror.ErrInvalidLimit
	}
	direction := ""
	var cursorID uuid.UUID
	if cursor != "" {
		var e error
		direction, cursorID, e = pagination.DecodeDirected(cursor)
		if e != nil {
			return nil, "", "", apperror.ErrInvalidCursor.At("user.RoleRepository.List").Because(e)
		}
	}
	var v []userdb.Role
	var e error
	if direction == pagination.DirectionPrevious {
		v, e = r.q.ListRolesPrevious(
			c,
			userdb.ListRolesPreviousParams{CursorID: cursorID, Search: searchText(search), LimitCount: limit + 1},
		)
	} else {
		var id *uuid.UUID
		if direction == pagination.DirectionNext {
			id = &cursorID
		}
		v, e = r.q.ListRoles(c, userdb.ListRolesParams{CursorID: id, Search: searchText(search), LimitCount: limit + 1})
	}
	if e != nil {
		return nil, "", "", pgerrors.Map("user.RoleRepository.List", e)
	}
	more := len(v) > int(limit)
	if more {
		v = v[:limit]
	}
	if direction == pagination.DirectionPrevious {
		reverseRoles(v)
	}
	next, prev := roleCursors(v, direction, more)
	out := make([]domain.Role, 0, len(v))
	for _, row := range v {
		x, e := roleFrom(row)
		if e != nil {
			return nil, "", "", apperror.ErrMapping.At("user.RoleRepository.List").Because(e)
		}
		out = append(out, x)
	}
	return out, next, prev, nil
}

func roleCursors(rows []userdb.Role, direction string, more bool) (string, string) {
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

func reverseRoles(rows []userdb.Role) {
	for left, right := 0, len(rows)-1; left < right; left, right = left+1, right-1 {
		rows[left], rows[right] = rows[right], rows[left]
	}
}

func (r *RoleRepository) Update(c context.Context, x domain.Role) error {
	affected, e := r.q.UpdateRole(
		c,
		userdb.UpdateRoleParams{
			ID:          x.ID().UUID(),
			Key:         x.Key().String(),
			Name:        x.Name().String(),
			Description: text(x.Description()),
			UpdatedAt:   ts(x.UpdatedAt()),
			DeletedAt:   nts(x.DeletedAt()),
		},
	)
	if e != nil {
		return pgerrors.Map("user.RoleRepository.Update", e)
	}
	if affected == 0 {
		return ports.ErrRoleNotFound
	}
	return nil
}
