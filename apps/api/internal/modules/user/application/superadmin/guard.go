package superadmin

import (
	"context"

	"github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/ports"
)

type Guard struct {
	store        ports.SuperadminStore
	permissionID domain.PermissionID
}

func NewGuard(
	store ports.SuperadminStore,
	permissionID domain.PermissionID,
) *Guard {
	return &Guard{
		store:        store,
		permissionID: permissionID,
	}
}

func (guard *Guard) Lock(ctx context.Context) error {
	return guard.store.LockPermission(ctx, guard.permissionID)
}

func (guard *Guard) EnsureCanRevokeLocked(ctx context.Context, targetID domain.UserID) error {
	return guard.ensureCanRemoveLocked(ctx, targetID)
}

func (guard *Guard) EnsureCanDeactivateLocked(ctx context.Context, targetID domain.UserID) error {
	return guard.ensureCanRemoveLocked(ctx, targetID)
}

func (guard *Guard) ensureCanRemoveLocked(ctx context.Context, targetID domain.UserID) error {
	active, err := guard.store.IsActiveDirectSuperadmin(ctx, targetID, guard.permissionID)
	if err != nil {
		return err
	}
	if !active {
		return nil
	}
	count, err := guard.store.CountActiveDirectSuperadmins(ctx, guard.permissionID)
	if err != nil {
		return err
	}
	if count <= 1 {
		return ports.ErrLastSuperadmin
	}
	return nil
}

func (guard *Guard) IsActive(ctx context.Context, targetID domain.UserID) (bool, error) {
	return guard.store.IsActiveDirectSuperadmin(ctx, targetID, guard.permissionID)
}

func (guard *Guard) IsDirect(ctx context.Context, targetID domain.UserID) (bool, error) {
	return guard.store.IsDirectSuperadmin(ctx, targetID, guard.permissionID)
}
