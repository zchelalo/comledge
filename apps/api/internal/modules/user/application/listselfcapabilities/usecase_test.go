package listselfcapabilities

import (
	"context"
	"testing"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/user/ports"

	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
)

type capabilityRules struct {
	grants ports.AuthorizationGrants
	loads  *int
}

func (reader capabilityRules) GlobalRules(
	context.Context,
	domain.UserID,
) (ports.AuthorizationGrants, error) {
	(*reader.loads)++
	return reader.grants, nil
}

func TestExecuteReturnsAllGlobalCapabilitiesForSystemAdmin(t *testing.T) {
	loads := 0
	useCase := New(authorize.NewChecker(capabilityRules{
		grants: ports.AuthorizationGrants{
			Direct: []ports.AuthorizationRule{
				{
					Key:    permissions.SystemAdmin,
					Effect: enums.PermissionEffectAllow,
				},
			},
		},
		loads: &loads,
	}))

	result, err := useCase.Execute(
		context.Background(),
		Command{ActorID: uuid.NewV7()},
	)
	if err != nil {
		t.Fatal(err)
	}
	if loads != 1 {
		t.Fatalf("global rule loads=%d", loads)
	}
	if len(result) != len(permissions.GlobalKeys()) {
		t.Fatalf("capabilities=%v", result)
	}
}

func TestExecuteAppliesDirectDenyBeforeRoleAllow(t *testing.T) {
	loads := 0
	roleID, _ := domain.NewRoleID(uuid.NewV7())
	useCase := New(authorize.NewChecker(capabilityRules{
		grants: ports.AuthorizationGrants{
			Direct: []ports.AuthorizationRule{
				{
					Key:    permissions.UserManage,
					Effect: enums.PermissionEffectDeny,
				},
			},
			RoleIDs: []domain.RoleID{roleID},
			Roles: map[domain.RoleID][]ports.AuthorizationRule{
				roleID: {
					{
						Key:    permissions.UserManage,
						Effect: enums.PermissionEffectAllow,
					},
				},
			},
		},
		loads: &loads,
	}))

	result, err := useCase.Execute(
		context.Background(),
		Command{ActorID: uuid.NewV7()},
	)
	if err != nil {
		t.Fatal(err)
	}
	for _, capability := range result {
		if capability == permissions.UserManage {
			t.Fatalf("capabilities=%v", result)
		}
	}
}
