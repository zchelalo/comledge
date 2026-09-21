package superadmin

import (
	"context"
	"testing"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/ports"
)

type guardStore struct {
	active bool
	count  int64
}

func (s *guardStore) LockPermission(context.Context, domain.PermissionID) error { return nil }

func (s *guardStore) IsActiveDirectSuperadmin(context.Context, domain.UserID, domain.PermissionID) (bool, error) {
	return s.active, nil
}

func (s *guardStore) IsDirectSuperadmin(context.Context, domain.UserID, domain.PermissionID) (bool, error) {
	return s.active, nil
}

func (s *guardStore) CountActiveDirectSuperadmins(context.Context, domain.PermissionID) (int64, error) {
	return s.count, nil
}

func TestEnsureCanRevokeLockedRejectsLastSuperadmin(t *testing.T) {
	permissionID, _ := domain.NewPermissionID(uuid.NewV7())
	targetID, _ := domain.NewUserID(uuid.NewV7())
	guard := NewGuard(&guardStore{active: true, count: 1}, permissionID)

	if err := guard.EnsureCanRevokeLocked(context.Background(), targetID); err != ports.ErrLastSuperadmin {
		t.Fatalf("error = %v, want %v", err, ports.ErrLastSuperadmin)
	}
}
