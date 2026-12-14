package v1

import (
	"net/http"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/setarticlerolepermissions"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/setarticleuserpermissions"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/setrolelevelpermissions"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/setroletypepermissions"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/setuserlevelpermissions"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/setusertypepermissions"
)

func (handler *Handler) SetArticleUserPermissionsHandler(w http.ResponseWriter, r *http.Request) {
	actorID, scope, target, ok := batchIDs(w, r, "userId")
	if !ok {
		return
	}
	grants, ok := parseBatch(w, r)
	if !ok {
		return
	}
	items := make([]setarticleuserpermissions.Grant, 0, len(grants))
	for _, g := range grants {
		items = append(items, setarticleuserpermissions.Grant{PermissionID: g.id, Effect: g.effect})
	}
	noContent(
		w,
		r,
		handler.SetArticleUserPermissions.Execute(
			r.Context(),
			setarticleuserpermissions.Command{ActorID: actorID, ArticleID: scope, UserID: target, Grants: items},
		),
	)
}

func (handler *Handler) SetArticleRolePermissionsHandler(w http.ResponseWriter, r *http.Request) {
	actorID, scope, target, ok := batchIDs(w, r, "roleId")
	if !ok {
		return
	}
	grants, ok := parseBatch(w, r)
	if !ok {
		return
	}
	items := make([]setarticlerolepermissions.Grant, 0, len(grants))
	for _, g := range grants {
		items = append(items, setarticlerolepermissions.Grant{PermissionID: g.id, Effect: g.effect})
	}
	noContent(
		w,
		r,
		handler.SetArticleRolePermissions.Execute(
			r.Context(),
			setarticlerolepermissions.Command{ActorID: actorID, ArticleID: scope, RoleID: target, Grants: items},
		),
	)
}

func (handler *Handler) SetUserTypePermissionsHandler(w http.ResponseWriter, r *http.Request) {
	actorID, scope, target, ok := batchIDs(w, r, "userId")
	if !ok {
		return
	}
	grants, ok := parseBatch(w, r)
	if !ok {
		return
	}
	items := make([]setusertypepermissions.Grant, 0, len(grants))
	for _, g := range grants {
		items = append(items, setusertypepermissions.Grant{PermissionID: g.id, Effect: g.effect})
	}
	noContent(
		w,
		r,
		handler.SetUserTypePermissions.Execute(
			r.Context(),
			setusertypepermissions.Command{ActorID: actorID, TypeID: scope, UserID: target, Grants: items},
		),
	)
}

func (handler *Handler) SetRoleTypePermissionsHandler(w http.ResponseWriter, r *http.Request) {
	actorID, scope, target, ok := batchIDs(w, r, "roleId")
	if !ok {
		return
	}
	grants, ok := parseBatch(w, r)
	if !ok {
		return
	}
	items := make([]setroletypepermissions.Grant, 0, len(grants))
	for _, g := range grants {
		items = append(items, setroletypepermissions.Grant{PermissionID: g.id, Effect: g.effect})
	}
	noContent(
		w,
		r,
		handler.SetRoleTypePermissions.Execute(
			r.Context(),
			setroletypepermissions.Command{ActorID: actorID, TypeID: scope, RoleID: target, Grants: items},
		),
	)
}

func (handler *Handler) SetUserLevelPermissionsHandler(w http.ResponseWriter, r *http.Request) {
	actorID, scope, target, ok := batchIDs(w, r, "userId")
	if !ok {
		return
	}
	grants, ok := parseBatch(w, r)
	if !ok {
		return
	}
	items := make([]setuserlevelpermissions.Grant, 0, len(grants))
	for _, g := range grants {
		items = append(items, setuserlevelpermissions.Grant{PermissionID: g.id, Effect: g.effect})
	}
	noContent(
		w,
		r,
		handler.SetUserLevelPermissions.Execute(
			r.Context(),
			setuserlevelpermissions.Command{ActorID: actorID, LevelID: scope, UserID: target, Grants: items},
		),
	)
}

func (handler *Handler) SetRoleLevelPermissionsHandler(w http.ResponseWriter, r *http.Request) {
	actorID, scope, target, ok := batchIDs(w, r, "roleId")
	if !ok {
		return
	}
	grants, ok := parseBatch(w, r)
	if !ok {
		return
	}
	items := make([]setrolelevelpermissions.Grant, 0, len(grants))
	for _, g := range grants {
		items = append(items, setrolelevelpermissions.Grant{PermissionID: g.id, Effect: g.effect})
	}
	noContent(
		w,
		r,
		handler.SetRoleLevelPermissions.Execute(
			r.Context(),
			setrolelevelpermissions.Command{ActorID: actorID, LevelID: scope, RoleID: target, Grants: items},
		),
	)
}

func batchIDs(w http.ResponseWriter, r *http.Request, targetName string) (uuid.UUID, uuid.UUID, uuid.UUID, bool) {
	actorID, ok := actor(w, r)
	if !ok {
		return uuid.Nil(), uuid.Nil(), uuid.Nil(), false
	}
	scope, ok := pathID(w, r, "id")
	if !ok {
		return uuid.Nil(), uuid.Nil(), uuid.Nil(), false
	}
	target, ok := pathID(w, r, targetName)
	return actorID, scope, target, ok
}
