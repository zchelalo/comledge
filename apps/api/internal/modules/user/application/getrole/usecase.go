package getrole

import (
	"context"
	"errors"
	"uuid"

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
	if err := uc.authorizer.Check(ctx, actor, permissions.RoleManage); err != nil {
		return domain.Role{}, err
	}
	// Only a missing ID falls back to the key: a permission, validation, or
	// infrastructure failure must surface instead of triggering another lookup.
	if id, parseErr := uuid.Parse(cmd.Identifier); parseErr == nil {
		if id == uuid.Nil() {
			// A nil UUID is a path value the client chose: answer like any other
			// unknown identifier instead of failing while building the value.
			return domain.Role{}, ports.ErrRoleNotFound
		}
		roleID, idErr := domain.NewRoleID(id)
		if idErr != nil {
			return domain.Role{}, idErr
		}
		value, byIDErr := uc.roles.ByID(ctx, roleID)
		if byIDErr == nil {
			return value, nil
		}
		if !errors.Is(byIDErr, ports.ErrRoleNotFound) {
			return domain.Role{}, byIDErr
		}
	}
	key, keyErr := domain.NewRoleKey(cmd.Identifier)
	if keyErr != nil {
		return domain.Role{}, apperror.Wrap(
			"user.GetRole",
			apperror.InvalidArgument,
			"invalid_role_key",
			"invalid role key",
			keyErr,
		)
	}
	return uc.roles.ByKey(ctx, key)
}
