package listrolepermissions

import (
	"context"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
)

type (
	Command struct{ ActorID, RoleID uuid.UUID }
	UseCase struct {
		roles      ports.RoleStore
		grants     ports.RoleGrantReader
		authorizer *authorize.Checker
	}
)

func New(roles ports.RoleStore, grants ports.RoleGrantReader, authorizer *authorize.Checker) *UseCase {
	return &UseCase{roles: roles, grants: grants, authorizer: authorizer}
}

func (uc *UseCase) Execute(ctx context.Context, cmd Command) ([]ports.PermissionGrantView, error) {
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return nil, err
	}
	target, err := domain.NewRoleID(cmd.RoleID)
	if err != nil {
		return nil, err
	}
	if err = uc.authorizer.Check(ctx, actor, permissions.RoleManage); err != nil {
		return nil, err
	}
	if _, err = uc.roles.ByID(ctx, target); err != nil {
		return nil, err
	}
	return uc.grants.RolePermissions(ctx, target)
}
