package v1

import (
	"net/http"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listarticleacl"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listarticlelevelacl"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listarticletypeacl"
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
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"github.com/zchelalo/comledge/apps/api/pkg/parse"
	"github.com/zchelalo/comledge/apps/api/pkg/response"
)

type aclGrantResponse struct {
	PermissionID string                 `json:"permission_id"`
	Key          string                 `json:"key"`
	Effect       enums.PermissionEffect `json:"effect"`
	GrantedBy    *string                `json:"granted_by,omitempty"`
	CreatedAt    string                 `json:"created_at"`
	UpdatedAt    string                 `json:"updated_at"`
}

type userACLResponse struct {
	UserID      string             `json:"user_id"`
	DisplayName string             `json:"display_name"`
	Email       string             `json:"email"`
	Inactive    bool               `json:"inactive"`
	Grants      []aclGrantResponse `json:"grants"`
}

type roleACLResponse struct {
	RoleID   string             `json:"role_id"`
	Name     string             `json:"name"`
	Key      string             `json:"key"`
	Inactive bool               `json:"inactive"`
	Grants   []aclGrantResponse `json:"grants"`
}

type aclBatchRequest struct {
	Grants []struct {
		PermissionID string `json:"permission_id"`
		Effect       string `json:"effect"`
	} `json:"grants"`
}

type parsedGrant struct {
	id     uuid.UUID
	effect enums.PermissionEffect
}

func (handler *Handler) ListArticleACLHandler(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	result, err := handler.ListArticleACL.Execute(r.Context(), listarticleacl.Command{ActorID: actorID, ArticleID: id})
	if err != nil {
		response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
		return
	}
	writeACL(w, r, result.Users, result.Roles)
}

func (handler *Handler) ListArticleTypeACLHandler(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	result, err := handler.ListArticleTypeACL.Execute(
		r.Context(),
		listarticletypeacl.Command{ActorID: actorID, TypeID: id},
	)
	if err != nil {
		response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
		return
	}
	writeACL(w, r, result.Users, result.Roles)
}

func (handler *Handler) ListArticleLevelACLHandler(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	result, err := handler.ListArticleLevelACL.Execute(
		r.Context(),
		listarticlelevelacl.Command{ActorID: actorID, LevelID: id},
	)
	if err != nil {
		response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
		return
	}
	writeACL(w, r, result.Users, result.Roles)
}

func writeACL(w http.ResponseWriter, r *http.Request, users, roles []ports.ACLGrant) {
	userMap := map[uuid.UUID]int{}
	userItems := []userACLResponse{}
	for _, g := range users {
		i, ok := userMap[g.PrincipalID]
		if !ok {
			i = len(userItems)
			userMap[g.PrincipalID] = i
			userItems = append(
				userItems,
				userACLResponse{
					UserID:      g.PrincipalID.String(),
					DisplayName: g.PrincipalName,
					Email:       g.PrincipalDetail,
					Inactive:    g.PrincipalInactive,
					Grants:      []aclGrantResponse{},
				},
			)
		}
		userItems[i].Grants = append(userItems[i].Grants, toACLGrant(g))
	}
	roleMap := map[uuid.UUID]int{}
	roleItems := []roleACLResponse{}
	for _, g := range roles {
		i, ok := roleMap[g.PrincipalID]
		if !ok {
			i = len(roleItems)
			roleMap[g.PrincipalID] = i
			roleItems = append(
				roleItems,
				roleACLResponse{
					RoleID:   g.PrincipalID.String(),
					Name:     g.PrincipalName,
					Key:      g.PrincipalDetail,
					Inactive: g.PrincipalInactive,
					Grants:   []aclGrantResponse{},
				},
			)
		}
		roleItems[i].Grants = append(roleItems[i].Grants, toACLGrant(g))
	}
	response.WriteJSON(
		w,
		http.StatusOK,
		map[string]any{"users": userItems, "roles": roleItems},
		nil,
		middleware.RequestIDFrom(r.Context()),
	)
}

func toACLGrant(g ports.ACLGrant) aclGrantResponse {
	result := aclGrantResponse{
		PermissionID: g.PermissionID.String(),
		Key:          g.PermissionKey,
		Effect:       g.Effect,
		CreatedAt:    g.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:    g.UpdatedAt.UTC().Format(time.RFC3339),
	}
	if g.GrantedBy != nil {
		s := g.GrantedBy.String()
		result.GrantedBy = &s
	}
	return result
}

func parseBatch(w http.ResponseWriter, r *http.Request) ([]parsedGrant, bool) {
	var body aclBatchRequest
	if !decode(w, r, &body) {
		return nil, false
	}
	out := make([]parsedGrant, 0, len(body.Grants))
	for _, g := range body.Grants {
		id, err := parse.UUID(g.PermissionID)
		if err != nil {
			response.WriteError(
				w,
				400,
				response.APIError{Code: "invalid_id", Message: "invalid permission id"},
				middleware.RequestIDFrom(r.Context()),
			)
			return nil, false
		}
		effect, err := enums.ParsePermissionEffect(g.Effect)
		if err != nil {
			response.WriteError(
				w,
				400,
				response.APIError{
					Code:    "invalid_permission_effect",
					Message: "permission effect must be allow or deny",
				},
				middleware.RequestIDFrom(r.Context()),
			)
			return nil, false
		}
		out = append(out, parsedGrant{id, effect})
	}
	return out, true
}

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

func (handler *Handler) SetArticleUserPermission(w http.ResponseWriter, r *http.Request) {
	actorID, articleID, targetID, permissionID, ok := permissionIDs(w, r, "userId")
	if !ok {
		return
	}
	value, ok := effect(w, r)
	if !ok {
		return
	}
	noContent(
		w,
		r,
		handler.SetUserPermission.Execute(
			r.Context(),
			setuserpermission.Command{
				ActorID:      actorID,
				ArticleID:    articleID,
				UserID:       targetID,
				PermissionID: permissionID,
				Effect:       value,
			},
		),
	)
}

func (handler *Handler) RemoveArticleUserPermission(w http.ResponseWriter, r *http.Request) {
	actorID, articleID, targetID, permissionID, ok := permissionIDs(w, r, "userId")
	if !ok {
		return
	}
	noContent(
		w,
		r,
		handler.RemoveUserPermission.Execute(
			r.Context(),
			removeuserpermission.Command{
				ActorID:      actorID,
				ArticleID:    articleID,
				UserID:       targetID,
				PermissionID: permissionID,
			},
		),
	)
}

func (handler *Handler) SetArticleRolePermission(w http.ResponseWriter, r *http.Request) {
	actorID, articleID, targetID, permissionID, ok := permissionIDs(w, r, "roleId")
	if !ok {
		return
	}
	value, ok := effect(w, r)
	if !ok {
		return
	}
	noContent(
		w,
		r,
		handler.SetRolePermission.Execute(
			r.Context(),
			setrolepermission.Command{
				ActorID:      actorID,
				ArticleID:    articleID,
				RoleID:       targetID,
				PermissionID: permissionID,
				Effect:       value,
			},
		),
	)
}

func (handler *Handler) RemoveArticleRolePermission(w http.ResponseWriter, r *http.Request) {
	actorID, articleID, targetID, permissionID, ok := permissionIDs(w, r, "roleId")
	if !ok {
		return
	}
	noContent(
		w,
		r,
		handler.RemoveRolePermission.Execute(
			r.Context(),
			removerolepermission.Command{
				ActorID:      actorID,
				ArticleID:    articleID,
				RoleID:       targetID,
				PermissionID: permissionID,
			},
		),
	)
}

func (handler *Handler) SetUserTypePermissionHandler(w http.ResponseWriter, r *http.Request) {
	actorID, scopeID, targetID, permissionID, ok := permissionIDs(w, r, "userId")
	if !ok {
		return
	}
	value, ok := effect(w, r)
	if !ok {
		return
	}
	noContent(
		w,
		r,
		handler.SetUserTypePermission.Execute(
			r.Context(),
			setusertypepermission.Command{
				ActorID:      actorID,
				TypeID:       scopeID,
				UserID:       targetID,
				PermissionID: permissionID,
				Effect:       value,
			},
		),
	)
}

func (handler *Handler) RemoveUserTypePermissionHandler(w http.ResponseWriter, r *http.Request) {
	actorID, scopeID, targetID, permissionID, ok := permissionIDs(w, r, "userId")
	if !ok {
		return
	}
	noContent(
		w,
		r,
		handler.RemoveUserTypePermission.Execute(
			r.Context(),
			removeusertypepermission.Command{
				ActorID:      actorID,
				TypeID:       scopeID,
				UserID:       targetID,
				PermissionID: permissionID,
			},
		),
	)
}

func (handler *Handler) SetRoleTypePermissionHandler(w http.ResponseWriter, r *http.Request) {
	actorID, scopeID, targetID, permissionID, ok := permissionIDs(w, r, "roleId")
	if !ok {
		return
	}
	value, ok := effect(w, r)
	if !ok {
		return
	}
	noContent(
		w,
		r,
		handler.SetRoleTypePermission.Execute(
			r.Context(),
			setroletypepermission.Command{
				ActorID:      actorID,
				TypeID:       scopeID,
				RoleID:       targetID,
				PermissionID: permissionID,
				Effect:       value,
			},
		),
	)
}

func (handler *Handler) RemoveRoleTypePermissionHandler(w http.ResponseWriter, r *http.Request) {
	actorID, scopeID, targetID, permissionID, ok := permissionIDs(w, r, "roleId")
	if !ok {
		return
	}
	noContent(
		w,
		r,
		handler.RemoveRoleTypePermission.Execute(
			r.Context(),
			removeroletypepermission.Command{
				ActorID:      actorID,
				TypeID:       scopeID,
				RoleID:       targetID,
				PermissionID: permissionID,
			},
		),
	)
}

func (handler *Handler) SetUserLevelPermissionHandler(w http.ResponseWriter, r *http.Request) {
	actorID, scopeID, targetID, permissionID, ok := permissionIDs(w, r, "userId")
	if !ok {
		return
	}
	value, ok := effect(w, r)
	if !ok {
		return
	}
	noContent(
		w,
		r,
		handler.SetUserLevelPermission.Execute(
			r.Context(),
			setuserlevelpermission.Command{
				ActorID:      actorID,
				LevelID:      scopeID,
				UserID:       targetID,
				PermissionID: permissionID,
				Effect:       value,
			},
		),
	)
}

func (handler *Handler) RemoveUserLevelPermissionHandler(w http.ResponseWriter, r *http.Request) {
	actorID, scopeID, targetID, permissionID, ok := permissionIDs(w, r, "userId")
	if !ok {
		return
	}
	noContent(
		w,
		r,
		handler.RemoveUserLevelPermission.Execute(
			r.Context(),
			removeuserlevelpermission.Command{
				ActorID:      actorID,
				LevelID:      scopeID,
				UserID:       targetID,
				PermissionID: permissionID,
			},
		),
	)
}

func (handler *Handler) SetRoleLevelPermissionHandler(w http.ResponseWriter, r *http.Request) {
	actorID, scopeID, targetID, permissionID, ok := permissionIDs(w, r, "roleId")
	if !ok {
		return
	}
	value, ok := effect(w, r)
	if !ok {
		return
	}
	noContent(
		w,
		r,
		handler.SetRoleLevelPermission.Execute(
			r.Context(),
			setrolelevelpermission.Command{
				ActorID:      actorID,
				LevelID:      scopeID,
				RoleID:       targetID,
				PermissionID: permissionID,
				Effect:       value,
			},
		),
	)
}

func (handler *Handler) RemoveRoleLevelPermissionHandler(w http.ResponseWriter, r *http.Request) {
	actorID, scopeID, targetID, permissionID, ok := permissionIDs(w, r, "roleId")
	if !ok {
		return
	}
	noContent(
		w,
		r,
		handler.RemoveRoleLevelPermission.Execute(
			r.Context(),
			removerolelevelpermission.Command{
				ActorID:      actorID,
				LevelID:      scopeID,
				RoleID:       targetID,
				PermissionID: permissionID,
			},
		),
	)
}

func permissionIDs(
	w http.ResponseWriter,
	r *http.Request,
	targetName string,
) (actorID, scopeID, targetID, permissionID uuid.UUID, ok bool) {
	actorID, ok = actor(w, r)
	if !ok {
		return
	}
	scopeID, ok = pathID(w, r, "id")
	if !ok {
		return
	}
	targetID, ok = pathID(w, r, targetName)
	if !ok {
		return
	}
	permissionID, ok = pathID(w, r, "permissionId")
	return
}
