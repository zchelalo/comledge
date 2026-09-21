package listuserpermissions

import (
	"context"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
)

type Command struct{ ActorID, UserID uuid.UUID }

type UseCase struct {
	users      ports.UserStore
	grants     ports.UserGrantReader
	authorizer *authorize.Checker
}

func New(users ports.UserStore, grants ports.UserGrantReader, authorizer *authorize.Checker) *UseCase {
	return &UseCase{users: users, grants: grants, authorizer: authorizer}
}

func (uc *UseCase) Execute(ctx context.Context, cmd Command) ([]ports.PermissionGrantView, error) {
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return nil, err
	}
	target, err := domain.NewUserID(cmd.UserID)
	if err != nil {
		return nil, err
	}
	if err = uc.authorizer.Check(ctx, actor, permissions.UserManage); err != nil {
		return nil, err
	}
	if _, err = uc.users.ByIDIncludingDeleted(ctx, target); err != nil {
		return nil, err
	}
	return uc.grants.UserPermissions(ctx, target)
}
