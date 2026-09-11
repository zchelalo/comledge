package superadmin

import (
	"context"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/ports"
	"testing"
	"uuid"
)

type guardStore struct {
	active bool
	count  int64
	locked bool
}

func (s *guardStore) LockPermission(context.Context, domain.PermissionID) error {
	s.locked = true
	return nil
}
func (s *guardStore) IsActiveDirectSuperadmin(context.Context, domain.UserID, domain.PermissionID) (bool, error) {
	return s.active, nil
}
func (s *guardStore) CountActiveDirectSuperadmins(context.Context, domain.PermissionID) (int64, error) {
	return s.count, nil
}

func TestGuardRejectsLastSuperadmin(t *testing.T) {
	permissionID, _ := domain.NewPermissionID(uuid.NewV7())
	target, _ := domain.NewUserID(uuid.NewV7())
	store := &guardStore{active: true, count: 1}
	guard := NewGuard(store, permissionID)
	if err := guard.Lock(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := guard.EnsureCanRevokeLocked(context.Background(), target); err != ports.ErrLastSuperadmin {
		t.Fatalf("got %v, want ErrLastSuperadmin", err)
	}
	if !store.locked {
		t.Fatal("expected permission lock")
	}
}
