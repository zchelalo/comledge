package bootstrap

import (
	"context"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	authpg "github.com/zchelalo/comledge/apps/api/internal/modules/auth/adapters/persistence/postgres"
	userhttp "github.com/zchelalo/comledge/apps/api/internal/modules/user/adapters/http/v1"
	userpg "github.com/zchelalo/comledge/apps/api/internal/modules/user/adapters/persistence/postgres"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/assignrole"
	userauthorize "github.com/zchelalo/comledge/apps/api/internal/modules/user/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/create"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/createrole"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/deactivate"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/deleterole"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/get"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/getrole"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/getrolebykey"
	userlist "github.com/zchelalo/comledge/apps/api/internal/modules/user/application/list"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/listpermissions"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/listrolepermissions"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/listroles"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/listselfcapabilities"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/listuserpermissions"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/listuserroles"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/removepermission"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/removerole"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/removerolepermission"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/restore"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/rotatepassword"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/setpermission"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/setpermissions"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/setrolepermission"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/setrolepermissions"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/superadmin"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/update"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/updaterole"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
	"github.com/zchelalo/comledge/apps/api/internal/shared/crypto/password"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
)

func wireUser(
	ctx context.Context,
	deps dependencies,
	mdw *middleware.Middleware,
	cfg Config,
) (*userhttp.Router, error) {
	users := userpg.NewUserRepository(deps.db)
	roles := userpg.NewRoleRepository(deps.db)
	permissionStore := userpg.NewPermissionRepository(deps.db)
	grants := userpg.NewGrantRepository(deps.db)
	rolePermissions := userpg.NewRolePermissionRepository(deps.db)
	refreshes := authpg.NewRefreshTokenRepository(deps.db)
	hasher := password.NewBcryptHasher(12)
	authorizer := userauthorize.NewChecker(grants)
	auditStore := newAuditStore(deps)
	audit := NewUserAuditAppender(auditStore, deps.ids)

	systemAdminKey, err := domain.NewKey(permissions.SystemAdmin)
	if err != nil {
		return nil, err
	}
	systemAdminPermission, err := permissionStore.ByKey(ctx, systemAdminKey)
	if err != nil {
		return nil, err
	}
	guard := superadmin.NewGuard(grants, systemAdminPermission.ID())

	useCases := userhttp.UseCases{
		ListUsers: userlist.New(users, authorizer),
		CreateUser: create.New(
			users,
			roles,
			permissionStore,
			grants,
			authorizer,
			guard,
			audit,
			deps.transactions,
			hasher,
			deps.ids,
			deps.clock,
		),
		GetUser:      get.New(users, authorizer),
		GetRole:      getrole.New(roles, authorizer),
		GetRoleByKey: getrolebykey.New(roles, authorizer),
		UpdateUser:   update.New(users, authorizer, audit, deps.transactions, deps.clock),
		DeactivateUser: deactivate.New(
			users,
			authorizer,
			guard,
			refreshes,
			audit,
			deps.transactions,
			deps.clock,
		),
		RestoreUser: restore.New(
			users,
			authorizer,
			guard,
			audit,
			deps.transactions,
			deps.clock,
		),
		RotatePassword: rotatepassword.New(
			users,
			authorizer,
			guard,
			refreshes,
			audit,
			deps.transactions,
			hasher,
			deps.clock,
		),
		AssignRole: assignrole.New(grants, users, roles, authorizer, audit, deps.transactions, deps.clock),
		RemoveRole: removerole.New(grants, authorizer, audit, deps.transactions, deps.clock),
		SetPermission: setpermission.New(
			grants,
			users,
			permissionStore,
			authorizer,
			guard,
			audit,
			deps.transactions,
			deps.clock,
		),
		SetPermissions: setpermissions.New(
			grants,
			users,
			permissionStore,
			authorizer,
			guard,
			audit,
			deps.transactions,
			deps.clock,
		),
		RemovePermission: removepermission.New(
			grants,
			permissionStore,
			authorizer,
			guard,
			audit,
			deps.transactions,
			deps.clock,
		),
		ListRoles: listroles.New(
			roles,
			authorizer,
		), CreateRole: createrole.New(roles, authorizer, audit, deps.transactions, deps.ids, deps.clock),
		UpdateRole: updaterole.New(
			roles,
			authorizer,
			audit,
			deps.transactions,
			deps.clock,
		), DeleteRole: deleterole.New(roles, authorizer, audit, deps.transactions, deps.clock),
		SetRolePermission: setrolepermission.New(
			rolePermissions,
			roles,
			permissionStore,
			authorizer,
			audit,
			deps.transactions,
			deps.clock,
		),
		SetRolePermissions: setrolepermissions.New(
			rolePermissions,
			roles,
			permissionStore,
			authorizer,
			audit,
			deps.transactions,
			deps.clock,
		),
		RemoveRolePermission: removerolepermission.New(
			rolePermissions,
			permissionStore,
			authorizer,
			audit,
			deps.transactions,
			deps.clock,
		),
		ListPermissions:      listpermissions.New(permissionStore, authorizer),
		ListUserPermissions:  listuserpermissions.New(users, grants, authorizer),
		ListUserRoles:        listuserroles.New(users, grants, authorizer),
		ListRolePermissions:  listrolepermissions.New(roles, rolePermissions, authorizer),
		ListSelfCapabilities: listselfcapabilities.New(authorizer),
	}
	return userhttp.NewRouter(userhttp.NewHandler(useCases, int32(cfg.PaginatorLimitDefault)), mdw), nil
}
