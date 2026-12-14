package rotatepassword

import (
	"context"
	"testing"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/superadmin"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
)

type rotateAuthorizationReader struct{}

func (rotateAuthorizationReader) GlobalRules(
	context.Context,
	domain.UserID,
) (ports.AuthorizationGrants, error) {
	return ports.AuthorizationGrants{
		Direct: []ports.AuthorizationRule{
			{Key: permissions.UserManage, Effect: enums.PermissionEffectAllow},
		},
		Roles: map[domain.RoleID][]ports.AuthorizationRule{},
	}, nil
}

type rotateUserStore struct{ ports.UserStore }

func (rotateUserStore) ByIDForUpdateIncludingDeleted(
	context.Context,
	domain.UserID,
) (domain.User, error) {
	return domain.User{}, nil
}

type rotateSuperadminStore struct{ ports.SuperadminStore }

func (rotateSuperadminStore) LockPermission(context.Context, domain.PermissionID) error {
	return nil
}

func (rotateSuperadminStore) IsDirectSuperadmin(
	context.Context,
	domain.UserID,
	domain.PermissionID,
) (bool, error) {
	return true, nil
}

type rotateTransactions struct{}

func (rotateTransactions) Within(ctx context.Context, execute func(context.Context) error) error {
	return execute(ctx)
}

type rotateHasher struct{}

func (rotateHasher) Hash(context.Context, string) (string, error) { return "hash", nil }

func (rotateHasher) Compare(context.Context, string, string) error { return nil }

type rotateClock struct{}

func (rotateClock) Now() time.Time { return time.Unix(1_700_000_000, 0).UTC() }

func TestExecuteRejectsOwnPasswordRotation(t *testing.T) {
	userID := uuid.NewV7()
	useCase := &UseCase{}

	_, err := useCase.Execute(
		context.Background(),
		Command{ActorID: userID, UserID: userID},
	)
	if err != ports.ErrCannotRotateOwnPassword {
		t.Fatalf("Execute() error = %v, want %v", err, ports.ErrCannotRotateOwnPassword)
	}
}

func TestExecuteRequiresSystemAdminToRotateDirectSuperadmin(t *testing.T) {
	permissionID, _ := domain.NewPermissionID(uuid.NewV7())
	useCase := New(
		rotateUserStore{},
		authorize.NewChecker(rotateAuthorizationReader{}),
		superadmin.NewGuard(rotateSuperadminStore{}, permissionID),
		nil,
		nil,
		rotateTransactions{},
		rotateHasher{},
		rotateClock{},
	)

	_, err := useCase.Execute(
		context.Background(),
		Command{ActorID: uuid.NewV7(), UserID: uuid.NewV7()},
	)
	if err != ports.ErrSystemAdminRequiresSuperadmin {
		t.Fatalf("Execute() error = %v, want %v", err, ports.ErrSystemAdminRequiresSuperadmin)
	}
}
