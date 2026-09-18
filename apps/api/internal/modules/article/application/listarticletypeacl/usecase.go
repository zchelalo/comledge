package listarticletypeacl

import (
	"context"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
)

type (
	Command struct{ ActorID, TypeID uuid.UUID }
	Result  struct{ Users, Roles []ports.ACLGrant }
	UseCase struct {
		catalog    ports.CatalogStore
		grants     ports.ScopedPermissionStore
		authorizer *authorize.Checker
	}
)

func New(catalog ports.CatalogStore, grants ports.ScopedPermissionStore, authorizer *authorize.Checker) *UseCase {
	return &UseCase{catalog: catalog, grants: grants, authorizer: authorizer}
}

func (uc *UseCase) Execute(ctx context.Context, cmd Command) (Result, error) {
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return Result{}, err
	}
	id, err := domain.NewArticleTypeID(cmd.TypeID)
	if err != nil {
		return Result{}, err
	}
	if err = uc.authorizer.CheckGlobal(ctx, actor, permissions.ArticleTypeManage); err != nil {
		return Result{}, err
	}
	if _, err = uc.catalog.ArticleTypeByID(ctx, id); err != nil {
		return Result{}, err
	}
	users, err := uc.grants.ListUserTypePermissions(ctx, id)
	if err != nil {
		return Result{}, err
	}
	roles, err := uc.grants.ListRoleTypePermissions(ctx, id)
	if err != nil {
		return Result{}, err
	}
	return Result{Users: users, Roles: roles}, nil
}
