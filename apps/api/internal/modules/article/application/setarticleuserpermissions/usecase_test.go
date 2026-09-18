package setarticleuserpermissions

import (
	"context"
	"testing"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
)

type permissionReferences struct{ key string }

func (references permissionReferences) KeyByID(context.Context, domain.PermissionID) (string, error) {
	return references.key, nil
}

type transactionRecorder struct{ calls int }

func (manager *transactionRecorder) Within(ctx context.Context, callback func(context.Context) error) error {
	manager.calls++
	return callback(ctx)
}

var _ tx.Manager = (*transactionRecorder)(nil)

type fixedClock struct{ now time.Time }

func (clock fixedClock) Now() time.Time { return clock.now }

func TestExecuteRejectsDuplicateBeforeTransaction(t *testing.T) {
	permissionID := uuid.NewV7()
	transactions := &transactionRecorder{}
	useCase := New(
		nil,
		nil,
		nil,
		permissionReferences{key: permissions.ArticleView},
		nil,
		nil,
		nil,
		transactions,
		fixedClock{now: time.Now()},
	)

	err := useCase.Execute(context.Background(), Command{
		ActorID: uuid.NewV7(), ArticleID: uuid.NewV7(), UserID: uuid.NewV7(),
		Grants: []Grant{
			{PermissionID: permissionID, Effect: enums.PermissionEffectAllow},
			{PermissionID: permissionID, Effect: enums.PermissionEffectDeny},
		},
	})
	if err != ErrInvalidBatch {
		t.Fatalf("error = %v, want %v", err, ErrInvalidBatch)
	}
	if transactions.calls != 0 {
		t.Fatalf("transaction calls = %d, want 0", transactions.calls)
	}
}

func TestExecuteRejectsPermissionOutsideArticleScope(t *testing.T) {
	transactions := &transactionRecorder{}
	useCase := New(
		nil,
		nil,
		nil,
		permissionReferences{key: permissions.UserManage},
		nil,
		nil,
		nil,
		transactions,
		fixedClock{now: time.Now()},
	)

	err := useCase.Execute(context.Background(), Command{
		ActorID: uuid.NewV7(), ArticleID: uuid.NewV7(), UserID: uuid.NewV7(),
		Grants: []Grant{{PermissionID: uuid.NewV7(), Effect: enums.PermissionEffectAllow}},
	})
	if err != apperror.ErrInvalidPermissionScope {
		t.Fatalf("error = %v, want %v", err, apperror.ErrInvalidPermissionScope)
	}
	if transactions.calls != 0 {
		t.Fatalf("transaction calls = %d, want 0", transactions.calls)
	}
}
