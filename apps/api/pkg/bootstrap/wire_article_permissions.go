package bootstrap

import (
	articlehttp "github.com/zchelalo/comledge/apps/api/internal/modules/article/adapters/http/v1"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/removerolelevelpermission"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/removerolepermission"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/removeroletypepermission"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/removeuserlevelpermission"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/removeuserpermission"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/removeusertypepermission"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/setarticlerolepermissions"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/setarticleuserpermissions"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/setrolelevelpermission"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/setrolelevelpermissions"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/setrolepermission"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/setroletypepermission"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/setroletypepermissions"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/setuserlevelpermission"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/setuserlevelpermissions"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/setuserpermission"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/setusertypepermission"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/setusertypepermissions"
)

func wireArticlePermissionUseCases(useCases *articlehttp.UseCases, w articleWiring) {
	useCases.SetUserPermission = setuserpermission.New(
		w.articles,
		w.catalog,
		w.permissionStore,
		w.permissionReferences,
		w.userReferences,
		w.authorizer,
		w.audit,
		w.deps.transactions,
		w.deps.clock,
	)
	useCases.RemoveUserPermission = removeuserpermission.New(
		w.articles,
		w.catalog,
		w.permissionStore,
		w.permissionReferences,
		w.authorizer,
		w.audit,
		w.deps.transactions,
		w.deps.clock,
	)
	useCases.SetRolePermission = setrolepermission.New(
		w.articles,
		w.catalog,
		w.permissionStore,
		w.permissionReferences,
		w.roleReferences,
		w.authorizer,
		w.audit,
		w.deps.transactions,
		w.deps.clock,
	)
	useCases.RemoveRolePermission = removerolepermission.New(
		w.articles,
		w.catalog,
		w.permissionStore,
		w.permissionReferences,
		w.authorizer,
		w.audit,
		w.deps.transactions,
		w.deps.clock,
	)
	useCases.SetUserTypePermission = setusertypepermission.New(
		w.permissionStore,
		w.permissionReferences,
		w.userReferences,
		w.catalog,
		w.authorizer,
		w.audit,
		w.deps.transactions,
		w.deps.clock,
	)
	useCases.RemoveUserTypePermission = removeusertypepermission.New(
		w.permissionStore,
		w.permissionReferences,
		w.authorizer,
		w.audit,
		w.deps.transactions,
		w.deps.clock,
	)
	useCases.SetRoleTypePermission = setroletypepermission.New(
		w.permissionStore,
		w.permissionReferences,
		w.roleReferences,
		w.catalog,
		w.authorizer,
		w.audit,
		w.deps.transactions,
		w.deps.clock,
	)
	useCases.RemoveRoleTypePermission = removeroletypepermission.New(
		w.permissionStore,
		w.permissionReferences,
		w.authorizer,
		w.audit,
		w.deps.transactions,
		w.deps.clock,
	)
	useCases.SetUserLevelPermission = setuserlevelpermission.New(
		w.permissionStore,
		w.permissionReferences,
		w.userReferences,
		w.catalog,
		w.authorizer,
		w.audit,
		w.deps.transactions,
		w.deps.clock,
	)
	useCases.RemoveUserLevelPermission = removeuserlevelpermission.New(
		w.permissionStore,
		w.permissionReferences,
		w.authorizer,
		w.audit,
		w.deps.transactions,
		w.deps.clock,
	)
	useCases.SetRoleLevelPermission = setrolelevelpermission.New(
		w.permissionStore,
		w.permissionReferences,
		w.roleReferences,
		w.catalog,
		w.authorizer,
		w.audit,
		w.deps.transactions,
		w.deps.clock,
	)
	useCases.RemoveRoleLevelPermission = removerolelevelpermission.New(
		w.permissionStore,
		w.permissionReferences,
		w.authorizer,
		w.audit,
		w.deps.transactions,
		w.deps.clock,
	)
	useCases.SetArticleUserPermissions = setarticleuserpermissions.New(
		w.articles,
		w.catalog,
		w.permissionStore,
		w.permissionReferences,
		w.userReferences,
		w.authorizer,
		w.audit,
		w.deps.transactions,
		w.deps.clock,
	)
	useCases.SetArticleRolePermissions = setarticlerolepermissions.New(
		w.articles,
		w.catalog,
		w.permissionStore,
		w.permissionReferences,
		w.roleReferences,
		w.authorizer,
		w.audit,
		w.deps.transactions,
		w.deps.clock,
	)
	useCases.SetUserTypePermissions = setusertypepermissions.New(
		w.permissionStore,
		w.permissionReferences,
		w.userReferences,
		w.catalog,
		w.authorizer,
		w.audit,
		w.deps.transactions,
		w.deps.clock,
	)
	useCases.SetRoleTypePermissions = setroletypepermissions.New(
		w.permissionStore,
		w.permissionReferences,
		w.roleReferences,
		w.catalog,
		w.authorizer,
		w.audit,
		w.deps.transactions,
		w.deps.clock,
	)
	useCases.SetUserLevelPermissions = setuserlevelpermissions.New(
		w.permissionStore,
		w.permissionReferences,
		w.userReferences,
		w.catalog,
		w.authorizer,
		w.audit,
		w.deps.transactions,
		w.deps.clock,
	)
	useCases.SetRoleLevelPermissions = setrolelevelpermissions.New(
		w.permissionStore,
		w.permissionReferences,
		w.roleReferences,
		w.catalog,
		w.authorizer,
		w.audit,
		w.deps.transactions,
		w.deps.clock,
	)
}
