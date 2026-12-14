package ports

import (
	"context"

	"github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
)

type AuthorizationRule struct {
	Key    string
	Effect enums.PermissionEffect
}

type AuthorizationGrants struct {
	Direct  []AuthorizationRule
	RoleIDs []domain.RoleID
	Roles   map[domain.RoleID][]AuthorizationRule
}

type AuthorizationReader interface {
	GlobalRules(ctx context.Context, userID domain.UserID) (AuthorizationGrants, error)
}
