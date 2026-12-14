package authorize

import (
	"context"
	"testing"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
)

type staticReader struct {
	grants ports.AuthorizationGrants
}

func (reader staticReader) GlobalRules(context.Context, domain.UserID) (ports.AuthorizationGrants, error) {
	return reader.grants, nil
}

func TestCheckAnyAllowsOneMatchingCapability(t *testing.T) {
	id, err := domain.NewUserID(uuid.MustParse("01995ac1-bbe4-7ef2-a3c1-f718f3682a01"))
	if err != nil {
		t.Fatal(err)
	}
	checker := NewChecker(staticReader{grants: ports.AuthorizationGrants{
		Direct: []ports.AuthorizationRule{{Key: "user.manage", Effect: enums.PermissionEffectAllow}},
		Roles:  map[domain.RoleID][]ports.AuthorizationRule{},
	}})

	if err = checker.CheckAny(context.Background(), id, "role.manage", "user.manage"); err != nil {
		t.Fatalf("CheckAny() error = %v", err)
	}
}

func TestCheckAnyDeniesWhenNoCapabilityMatches(t *testing.T) {
	id, err := domain.NewUserID(uuid.MustParse("01995ac1-bbe4-7ef2-a3c1-f718f3682a01"))
	if err != nil {
		t.Fatal(err)
	}
	checker := NewChecker(staticReader{grants: ports.AuthorizationGrants{Roles: map[domain.RoleID][]ports.AuthorizationRule{}}})

	if err = checker.CheckAny(context.Background(), id, "role.manage", "user.manage"); err != ErrForbidden {
		t.Fatalf("CheckAny() error = %v, want ErrForbidden", err)
	}
}
