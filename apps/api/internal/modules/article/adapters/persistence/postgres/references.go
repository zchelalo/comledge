package postgres

import (
	"context"
	"github.com/zchelalo/comledge/apps/api/internal/db/pgerrors"
	articledb "github.com/zchelalo/comledge/apps/api/internal/db/sqlc/article"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"uuid"
)

type userRefQueries interface {
	ArticleUserExists(context.Context, uuid.UUID) (bool, error)
}
type roleRefQueries interface {
	ArticleRoleExists(context.Context, uuid.UUID) (bool, error)
}
type permissionRefQueries interface {
	ArticlePermissionExists(context.Context, uuid.UUID) (bool, error)
}
type UserReferenceRepository struct{ q userRefQueries }

func NewUserReferenceRepository(db articledb.DBTX) *UserReferenceRepository {
	return &UserReferenceRepository{q: articledb.New(db)}
}

var _ ports.UserReferenceRepository = (*UserReferenceRepository)(nil)

func (r *UserReferenceRepository) Exists(c context.Context, id domain.UserID) (bool, error) {
	v, e := r.q.ArticleUserExists(c, id.UUID())
	if e != nil {
		return false, pgerrors.Map("article.UserReferenceRepository.Exists", e)
	}
	return v, nil
}

type RoleReferenceRepository struct{ q roleRefQueries }

func NewRoleReferenceRepository(db articledb.DBTX) *RoleReferenceRepository {
	return &RoleReferenceRepository{q: articledb.New(db)}
}

var _ ports.RoleReferenceRepository = (*RoleReferenceRepository)(nil)

func (r *RoleReferenceRepository) Exists(c context.Context, id domain.RoleID) (bool, error) {
	v, e := r.q.ArticleRoleExists(c, id.UUID())
	if e != nil {
		return false, pgerrors.Map("article.RoleReferenceRepository.Exists", e)
	}
	return v, nil
}

type PermissionReferenceRepository struct{ q permissionRefQueries }

func NewPermissionReferenceRepository(db articledb.DBTX) *PermissionReferenceRepository {
	return &PermissionReferenceRepository{q: articledb.New(db)}
}

var _ ports.PermissionReferenceRepository = (*PermissionReferenceRepository)(nil)

func (r *PermissionReferenceRepository) Exists(c context.Context, id domain.PermissionID) (bool, error) {
	v, e := r.q.ArticlePermissionExists(c, id.UUID())
	if e != nil {
		return false, pgerrors.Map("article.PermissionReferenceRepository.Exists", e)
	}
	return v, nil
}
