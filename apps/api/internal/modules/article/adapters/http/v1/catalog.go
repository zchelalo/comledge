package v1

import (
	"errors"
	"net/http"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/createlevel"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/createtype"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/deletelevel"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/deletetype"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/getlevel"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/getlevelbykey"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/gettype"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/gettypebykey"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listlevels"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listtypes"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/updatelevel"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/updatetype"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/meta"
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

func (handler *Handler) ListTypesHandler(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	pageSize, ok := limit(w, r, handler.defaultLimit)
	if !ok {
		return
	}
	result, err := handler.ListTypes.Execute(
		r.Context(),
		listtypes.Command{
			ActorID: actorID,
			Search:  r.URL.Query().Get("search"),
			Cursor:  r.URL.Query().Get("cursor"),
			Limit:   pageSize,
		},
	)
	if err != nil {
		response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
		return
	}
	items := make([]typeResponse, 0, len(result.Types))
	for _, item := range result.Types {
		items = append(items, toType(item))
	}
	response.WriteJSON(
		w,
		http.StatusOK,
		map[string]any{"article_types": items},
		meta.New(result.NextCursor, result.PrevCursor, pageSize),
		middleware.RequestIDFrom(r.Context()),
	)
}

func (handler *Handler) GetTypeHandler(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	raw := r.PathValue("id")
	var result domain.ArticleType
	var err error
	if id, parseErr := uuid.Parse(raw); parseErr == nil {
		result, err = handler.GetType.Execute(r.Context(), gettype.Command{ActorID: actorID, TypeID: id})
		if err != nil && !errors.Is(err, ports.ErrArticleTypeNotFound) {
			response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
			return
		}
	}
	if err != nil || result.ID().UUID() == uuid.Nil() {
		result, err = handler.GetTypeByKey.Execute(
			r.Context(),
			gettypebykey.Command{ActorID: actorID, Key: raw},
		)
	}
	if err != nil {
		response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
		return
	}
	response.WriteJSON(
		w,
		http.StatusOK,
		map[string]any{"article_type": toType(result)},
		nil,
		middleware.RequestIDFrom(r.Context()),
	)
}

func (handler *Handler) ListLevelsHandler(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	pageSize, ok := limit(w, r, handler.defaultLimit)
	if !ok {
		return
	}
	result, err := handler.ListLevels.Execute(
		r.Context(),
		listlevels.Command{
			ActorID: actorID,
			Search:  r.URL.Query().Get("search"),
			Cursor:  r.URL.Query().Get("cursor"),
			Limit:   pageSize,
		},
	)
	if err != nil {
		response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
		return
	}
	items := make([]levelResponse, 0, len(result.Levels))
	for _, item := range result.Levels {
		items = append(items, toLevel(item))
	}
	response.WriteJSON(
		w,
		http.StatusOK,
		map[string]any{"article_levels": items},
		meta.New(result.NextCursor, result.PrevCursor, pageSize),
		middleware.RequestIDFrom(r.Context()),
	)
}

func (handler *Handler) GetLevelHandler(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	raw := r.PathValue("id")
	var result domain.ArticleLevel
	var err error
	if id, parseErr := uuid.Parse(raw); parseErr == nil {
		result, err = handler.GetLevel.Execute(r.Context(), getlevel.Command{ActorID: actorID, LevelID: id})
		if err != nil && !errors.Is(err, ports.ErrArticleLevelNotFound) {
			response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
			return
		}
	}
	if err != nil || result.ID().UUID() == uuid.Nil() {
		result, err = handler.GetLevelByKey.Execute(
			r.Context(),
			getlevelbykey.Command{ActorID: actorID, Key: raw},
		)
	}
	if err != nil {
		response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
		return
	}
	response.WriteJSON(
		w,
		http.StatusOK,
		map[string]any{"article_level": toLevel(result)},
		nil,
		middleware.RequestIDFrom(r.Context()),
	)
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
