package postgres

import (
	"context"
	"errors"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/zchelalo/comledge/apps/api/internal/db/pgerrors"
	articledb "github.com/zchelalo/comledge/apps/api/internal/db/sqlc/article"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	txpostgres "github.com/zchelalo/comledge/apps/api/internal/shared/tx/postgres"
)

type userRefQueries interface {
	LockArticleUserReference(context.Context, uuid.UUID) (uuid.UUID, error)
}

type roleRefQueries interface {
	LockArticleRoleReference(context.Context, uuid.UUID) (uuid.UUID, error)
}

type permissionRefQueries interface {
	ArticlePermissionKeyByID(context.Context, uuid.UUID) (string, error)
}

type UserReferenceRepository struct{ q userRefQueries }

func NewUserReferenceRepository(db articledb.DBTX) *UserReferenceRepository {
	return &UserReferenceRepository{q: articledb.New(txpostgres.NewContextDBTX(db))}
}

var _ ports.UserReferenceRepository = (*UserReferenceRepository)(nil)

func (r *UserReferenceRepository) Lock(c context.Context, id domain.UserID) error {
	_, err := r.q.LockArticleUserReference(c, id.UUID())
	if errors.Is(err, pgx.ErrNoRows) {
		return ports.ErrUserNotFound
	}
	if err != nil {
		return pgerrors.Map("article.UserReferenceRepository.Lock", err)
	}
	return nil
}

type RoleReferenceRepository struct{ q roleRefQueries }

func NewRoleReferenceRepository(db articledb.DBTX) *RoleReferenceRepository {
	return &RoleReferenceRepository{q: articledb.New(txpostgres.NewContextDBTX(db))}
}

var _ ports.RoleReferenceRepository = (*RoleReferenceRepository)(nil)

func (r *RoleReferenceRepository) Lock(c context.Context, id domain.RoleID) error {
	_, err := r.q.LockArticleRoleReference(c, id.UUID())
	if errors.Is(err, pgx.ErrNoRows) {
		return ports.ErrRoleNotFound
	}
	if err != nil {
		return pgerrors.Map("article.RoleReferenceRepository.Lock", err)
	}
	return nil
}

type PermissionReferenceRepository struct{ q permissionRefQueries }

func NewPermissionReferenceRepository(db articledb.DBTX) *PermissionReferenceRepository {
	return &PermissionReferenceRepository{q: articledb.New(txpostgres.NewContextDBTX(db))}
}

var _ ports.PermissionReferenceRepository = (*PermissionReferenceRepository)(nil)

func (r *PermissionReferenceRepository) KeyByID(c context.Context, id domain.PermissionID) (string, error) {
	key, err := r.q.ArticlePermissionKeyByID(c, id.UUID())
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ports.ErrPermissionNotFound
	}
	if err != nil {
		return "", pgerrors.Map("article.PermissionReferenceRepository.KeyByID", err)
	}
	return key, nil
}
