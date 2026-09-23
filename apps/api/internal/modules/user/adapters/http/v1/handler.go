package v1

import (
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/assignrole"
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
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/update"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/updaterole"
)

type Handler struct {
	listUsersUC            *userlist.UseCase
	createUserUC           *create.UseCase
	getUserUC              *get.UseCase
	getRoleUC              *getrole.UseCase
	getRoleByKeyUC         *getrolebykey.UseCase
	updateUserUC           *update.UseCase
	deactivateUserUC       *deactivate.UseCase
	restoreUserUC          *restore.UseCase
	rotatePasswordUC       *rotatepassword.UseCase
	assignRoleUC           *assignrole.UseCase
	removeRoleUC           *removerole.UseCase
	setPermissionUC        *setpermission.UseCase
	setPermissionsUC       *setpermissions.UseCase
	removePermissionUC     *removepermission.UseCase
	listRolesUC            *listroles.UseCase
	createRoleUC           *createrole.UseCase
	updateRoleUC           *updaterole.UseCase
	deleteRoleUC           *deleterole.UseCase
	setRolePermissionUC    *setrolepermission.UseCase
	setRolePermissionsUC   *setrolepermissions.UseCase
	removeRolePermissionUC *removerolepermission.UseCase
	listPermissionsUC      *listpermissions.UseCase
	listUserPermissionsUC  *listuserpermissions.UseCase
	listUserRolesUC        *listuserroles.UseCase
	listRolePermissionsUC  *listrolepermissions.UseCase
	listSelfCapabilitiesUC *listselfcapabilities.UseCase
	defaultLimit           int32
}

type UseCases struct {
	ListUsers            *userlist.UseCase
	CreateUser           *create.UseCase
	GetUser              *get.UseCase
	GetRole              *getrole.UseCase
	GetRoleByKey         *getrolebykey.UseCase
	UpdateUser           *update.UseCase
	DeactivateUser       *deactivate.UseCase
	RestoreUser          *restore.UseCase
	RotatePassword       *rotatepassword.UseCase
	AssignRole           *assignrole.UseCase
	RemoveRole           *removerole.UseCase
	SetPermission        *setpermission.UseCase
	SetPermissions       *setpermissions.UseCase
	RemovePermission     *removepermission.UseCase
	ListRoles            *listroles.UseCase
	CreateRole           *createrole.UseCase
	UpdateRole           *updaterole.UseCase
	DeleteRole           *deleterole.UseCase
	SetRolePermission    *setrolepermission.UseCase
	SetRolePermissions   *setrolepermissions.UseCase
	RemoveRolePermission *removerolepermission.UseCase
	ListPermissions      *listpermissions.UseCase
	ListUserPermissions  *listuserpermissions.UseCase
	ListUserRoles        *listuserroles.UseCase
	ListRolePermissions  *listrolepermissions.UseCase
	ListSelfCapabilities *listselfcapabilities.UseCase
}

func NewHandler(useCases UseCases, defaultLimit int32) *Handler {
	return &Handler{
		listUsersUC:            useCases.ListUsers,
		createUserUC:           useCases.CreateUser,
		getUserUC:              useCases.GetUser,
		getRoleUC:              useCases.GetRole,
		getRoleByKeyUC:         useCases.GetRoleByKey,
		updateUserUC:           useCases.UpdateUser,
		deactivateUserUC:       useCases.DeactivateUser,
		restoreUserUC:          useCases.RestoreUser,
		rotatePasswordUC:       useCases.RotatePassword,
		assignRoleUC:           useCases.AssignRole,
		removeRoleUC:           useCases.RemoveRole,
		setPermissionUC:        useCases.SetPermission,
		setPermissionsUC:       useCases.SetPermissions,
		removePermissionUC:     useCases.RemovePermission,
		listRolesUC:            useCases.ListRoles,
		createRoleUC:           useCases.CreateRole,
		updateRoleUC:           useCases.UpdateRole,
		deleteRoleUC:           useCases.DeleteRole,
		setRolePermissionUC:    useCases.SetRolePermission,
		setRolePermissionsUC:   useCases.SetRolePermissions,
		removeRolePermissionUC: useCases.RemoveRolePermission,
		listPermissionsUC:      useCases.ListPermissions,
		defaultLimit:           defaultLimit,
		listUserPermissionsUC:  useCases.ListUserPermissions, listUserRolesUC: useCases.ListUserRoles,
		listRolePermissionsUC:  useCases.ListRolePermissions,
		listSelfCapabilitiesUC: useCases.ListSelfCapabilities,
	}
}
