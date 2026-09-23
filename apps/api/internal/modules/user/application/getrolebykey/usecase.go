package getrolebykey

import (
	"context"

	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
)

type UseCase struct {
	roles      ports.RoleStore
	authorizer *authorize.Checker
}

func New(roles ports.RoleStore, authorizer *authorize.Checker) *UseCase {
	return &UseCase{roles: roles, authorizer: authorizer}
}

func (uc *UseCase) Execute(ctx context.Context, cmd Command) (domain.Role, error) {
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return domain.Role{}, err
	}
	key, err := domain.NewRoleKey(cmd.RoleKey)
	if err != nil {
		return domain.Role{}, apperror.Wrap(
			"user.GetRoleByKey",
			apperror.InvalidArgument,
			"invalid_role_key",
			"invalid role key",
			err,
		)
	}
	if err := uc.authorizer.Check(ctx, actor, permissions.RoleManage); err != nil {
		return domain.Role{}, err
	}
	return uc.roles.ByKey(ctx, key)
}
