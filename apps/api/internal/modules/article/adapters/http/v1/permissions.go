package v1

import (
	"net/http"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listarticleacl"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listarticlelevelacl"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listarticletypeacl"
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
