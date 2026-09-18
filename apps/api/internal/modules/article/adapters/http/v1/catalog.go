package v1

import (
	"net/http"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/createlevel"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/createtype"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/deletelevel"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/deletetype"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/updatelevel"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/updatetype"
	"github.com/zchelalo/comledge/apps/api/pkg/response"
)

type typeBody struct {
	Key                       string `json:"key"`
	Name                      string `json:"name"`
	Description               string `json:"description"`
	OwnerCanEdit              bool   `json:"owner_can_edit"`
	OwnerCanManagePermissions bool   `json:"owner_can_manage_permissions"`
	RequiresPublication       bool   `json:"requires_publication"`
}

type levelBody struct {
	Key         string `json:"key"`
	Name        string `json:"name"`
	Description string `json:"description"`
	SortOrder   int    `json:"sort_order"`
}

func (handler *Handler) CreateTypeHandler(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	var body typeBody
	if !decode(w, r, &body) {
		return
	}
	result, err := handler.CreateType.Execute(
		r.Context(),
		createtype.Command{
			ActorID:                   actorID,
			Key:                       body.Key,
			Name:                      body.Name,
			Description:               body.Description,
			OwnerCanEdit:              body.OwnerCanEdit,
			OwnerCanManagePermissions: body.OwnerCanManagePermissions,
			RequiresPublication:       body.RequiresPublication,
		},
	)
	if err != nil {
		response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
		return
	}
	response.WriteJSON(
		w,
		201,
		map[string]any{"article_type": toType(result)},
		nil,
		middleware.RequestIDFrom(r.Context()),
	)
}

func (handler *Handler) UpdateTypeHandler(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	var body typeBody
	if !decode(w, r, &body) {
		return
	}
	noContent(
		w,
		r,
		handler.UpdateType.Execute(
			r.Context(),
			updatetype.Command{
				ActorID:                   actorID,
				TypeID:                    id,
				Key:                       body.Key,
				Name:                      body.Name,
				Description:               body.Description,
				OwnerCanEdit:              body.OwnerCanEdit,
				OwnerCanManagePermissions: body.OwnerCanManagePermissions,
				RequiresPublication:       body.RequiresPublication,
			},
		),
	)
}

func (handler *Handler) DeleteTypeHandler(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	noContent(w, r, handler.DeleteType.Execute(r.Context(), deletetype.Command{ActorID: actorID, TypeID: id}))
}

func (handler *Handler) CreateLevelHandler(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	var body levelBody
	if !decode(w, r, &body) {
		return
	}
	result, err := handler.CreateLevel.Execute(
		r.Context(),
		createlevel.Command{
			ActorID:     actorID,
			Key:         body.Key,
			Name:        body.Name,
			Description: body.Description,
			SortOrder:   body.SortOrder,
		},
	)
	if err != nil {
		response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
		return
	}
	response.WriteJSON(
		w,
		201,
		map[string]any{"article_level": toLevel(result)},
		nil,
		middleware.RequestIDFrom(r.Context()),
	)
}

func (handler *Handler) UpdateLevelHandler(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	var body levelBody
	if !decode(w, r, &body) {
		return
	}
	noContent(
		w,
		r,
		handler.UpdateLevel.Execute(
			r.Context(),
			updatelevel.Command{
				ActorID:     actorID,
				LevelID:     id,
				Key:         body.Key,
				Name:        body.Name,
				Description: body.Description,
				SortOrder:   body.SortOrder,
			},
		),
	)
}

func (handler *Handler) DeleteLevelHandler(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	noContent(w, r, handler.DeleteLevel.Execute(r.Context(), deletelevel.Command{ActorID: actorID, LevelID: id}))
}
