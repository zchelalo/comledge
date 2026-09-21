package create

import (
	"context"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
)

func parseRoleIDs(values []uuid.UUID) ([]domain.RoleID, error) {
	seen := make(map[domain.RoleID]struct{}, len(values))
	result := make([]domain.RoleID, 0, len(values))
	for _, value := range values {
		id, err := domain.NewRoleID(value)
		if err != nil {
			return nil, ErrInvalidAssignments
		}
		if _, exists := seen[id]; exists {
			return nil, ErrInvalidAssignments
		}
		seen[id] = struct{}{}
		result = append(result, id)
	}
	return result, nil
}

func (uc *UseCase) prepareGrants(
	ctx context.Context,
	values []Grant,
) ([]preparedGrant, bool, error) {
	seen := make(map[domain.PermissionID]struct{}, len(values))
	result := make([]preparedGrant, 0, len(values))
	containsSystemAdmin := false
	for _, value := range values {
		id, err := domain.NewPermissionID(value.PermissionID)
		if err != nil || !value.Effect.Valid() {
			return nil, false, ErrInvalidAssignments
		}
		if _, exists := seen[id]; exists {
			return nil, false, ErrInvalidAssignments
		}
		seen[id] = struct{}{}
		permission, err := uc.permissions.ByID(ctx, id)
		if err != nil {
			return nil, false, err
		}
		key := permission.Key().String()
		if !permissions.AllowsScope(key, permissions.ScopeGlobalUser) {
			return nil, false, ErrInvalidAssignments
		}
		if key == permissions.SystemAdmin {
			containsSystemAdmin = true
			if value.Effect != enums.PermissionEffectAllow {
				return nil, false, ports.ErrSystemAdminAllowOnly
			}
		}
		result = append(result, preparedGrant{permission: permission, effect: value.Effect})
	}
	return result, containsSystemAdmin, nil
}
