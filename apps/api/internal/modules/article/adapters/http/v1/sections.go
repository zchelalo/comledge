package v1

import (
	"errors"
	"net/http"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/createsection"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/deletesection"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/getsection"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/getsectionbyslug"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listallsections"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listsections"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/updatesection"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/meta"
	"github.com/zchelalo/comledge/apps/api/pkg/response"
)

type sectionBody struct {
	ParentID    *string `json:"parent_id"`
	Name        string  `json:"name"`
	Slug        string  `json:"slug"`
	Description string  `json:"description"`
	SortOrder   int     `json:"sort_order"`
}

func (handler *Handler) ListSectionsHandler(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	pageSize, ok := limit(w, r, handler.defaultLimit)
	if !ok {
		return
	}
	scope := r.URL.Query().Get("scope")
	if scope != "" && scope != "all" {
		response.WriteError(
			w,
			http.StatusBadRequest,
			response.APIError{Code: "invalid_argument", Message: "invalid section scope"},
			middleware.RequestIDFrom(r.Context()),
		)
		return
	}
	if scope == "all" {
		result, err := handler.ListAllSections.Execute(
			r.Context(),
			listallsections.Command{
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
		writeSections(
			w,
			r,
			result.Sections,
			nil,
			result.NextCursor,
			result.PrevCursor,
			pageSize,
		)
		return
	}
	parentID, ok := optionalID(w, r, r.URL.Query().Get("parent_id"))
	if !ok {
		return
	}
	result, err := handler.ListSections.Execute(
		r.Context(),
		listsections.Command{
			ActorID:  actorID,
			ParentID: parentID,
			Search:   r.URL.Query().Get("search"),
			Cursor:   r.URL.Query().Get("cursor"),
			Limit:    pageSize,
		},
	)
	if err != nil {
		response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
		return
	}
	writeSections(
		w,
		r,
		result.Sections,
		result.HasChildren,
		result.NextCursor,
		result.PrevCursor,
		pageSize,
	)
}

func writeSections(
	w http.ResponseWriter,
	r *http.Request,
	sections []domain.Section,
	hasChildren []bool,
	nextCursor string,
	prevCursor string,
	pageSize int32,
) {
	items := make([]any, 0, len(sections))
	for index, item := range sections {
		if index < len(hasChildren) {
			items = append(items, toSectionWithChildren(item, hasChildren[index]))
			continue
		}
		items = append(items, toSection(item))
	}
	response.WriteJSON(
		w,
		200,
		map[string]any{"sections": items},
		meta.New(nextCursor, prevCursor, pageSize),
		middleware.RequestIDFrom(r.Context()),
	)
}

func (handler *Handler) CreateSectionHandler(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	var body sectionBody
	if !decode(w, r, &body) {
		return
	}
	raw := ""
	if body.ParentID != nil {
		raw = *body.ParentID
	}
	parentID, ok := optionalID(w, r, raw)
	if !ok {
		return
	}
	result, err := handler.CreateSection.Execute(
		r.Context(),
		createsection.Command{
			ActorID:     actorID,
			ParentID:    parentID,
			Name:        body.Name,
			Slug:        body.Slug,
			Description: body.Description,
			SortOrder:   body.SortOrder,
		},
	)
	if err != nil {
		response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
		return
	}
	response.WriteJSON(w, 201, map[string]any{"section": toSection(result)}, nil, middleware.RequestIDFrom(r.Context()))
}

func (handler *Handler) GetSectionHandler(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	raw := r.PathValue("id")
	var result domain.Section
	var err error
	if id, parseErr := uuid.Parse(raw); parseErr == nil {
		result, err = handler.GetSection.Execute(
			r.Context(),
			getsection.Command{
				ActorID:   actorID,
				SectionID: id,
			},
		)
		if err != nil && !errors.Is(err, ports.ErrSectionNotFound) {
			response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
			return
		}
	}
	if err != nil || result.ID().UUID() == uuid.Nil() {
		result, err = handler.GetSectionBySlug.Execute(
			r.Context(),
			getsectionbyslug.Command{
				ActorID: actorID,
				Slug:    raw,
			},
		)
	}
	if err != nil {
		response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
		return
	}
	response.WriteJSON(w, 200, map[string]any{"section": toSection(result)}, nil, middleware.RequestIDFrom(r.Context()))
}

func (handler *Handler) UpdateSectionHandler(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	var body sectionBody
	if !decode(w, r, &body) {
		return
	}
	raw := ""
	if body.ParentID != nil {
		raw = *body.ParentID
	}
	parentID, ok := optionalID(w, r, raw)
	if !ok {
		return
	}
	noContent(
		w,
		r,
		handler.UpdateSection.Execute(
			r.Context(),
			updatesection.Command{
				ActorID:     actorID,
				SectionID:   id,
				ParentID:    parentID,
				Name:        body.Name,
				Slug:        body.Slug,
				Description: body.Description,
				SortOrder:   body.SortOrder,
			},
		),
	)
}

func (handler *Handler) DeleteSectionHandler(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	noContent(w, r, handler.DeleteSection.Execute(r.Context(), deletesection.Command{ActorID: actorID, SectionID: id}))
}
