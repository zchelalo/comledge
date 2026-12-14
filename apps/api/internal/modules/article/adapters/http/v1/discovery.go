package v1

import (
	"net/http"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listcreateleveloptions"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listcreatetypeoptions"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listleveloptions"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listsectionoptions"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listtypeoptions"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/pkg/meta"
	"github.com/zchelalo/comledge/apps/api/pkg/response"
)

func writeListResponse(
	w http.ResponseWriter,
	r *http.Request,
	data map[string]any,
	nextCursor string,
	prevCursor string,
	pageSize int32,
) {
	response.WriteJSON(
		w,
		http.StatusOK,
		data,
		meta.New(nextCursor, prevCursor, pageSize),
		middleware.RequestIDFrom(r.Context()),
	)
}

func (handler *Handler) ListArticleOptions(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	pageSize, ok := limit(w, r, handler.defaultLimit)
	if !ok {
		return
	}
	kind := r.PathValue("kind")
	if kind != "types" && kind != "levels" && kind != "sections" {
		response.WriteError(
			w,
			http.StatusNotFound,
			response.APIError{Code: "not_found", Message: "article options not found"},
			middleware.RequestIDFrom(r.Context()),
		)
		return
	}
	search := r.URL.Query().Get("search")
	cursor := r.URL.Query().Get("cursor")
	if r.URL.Query().Get("intent") == "create" && kind != "sections" {
		handler.listCreateOptions(w, r, actorID, kind, pageSize, search, cursor)
		return
	}
	data := map[string]any{}
	var nextCursor, prevCursor string
	var err error
	switch kind {
	case "types":
		var result listtypeoptions.Result
		result, err = handler.ListTypeOptions.Execute(
			r.Context(),
			listtypeoptions.Command{
				ActorID: actorID,
				Search:  search,
				Cursor:  cursor,
				Limit:   pageSize,
			},
		)
		nextCursor, prevCursor = result.NextCursor, result.PrevCursor
		if err == nil {
			data["article_types"] = typeResponses(result.Types)
		}
	case "levels":
		var result listleveloptions.Result
		result, err = handler.ListLevelOptions.Execute(
			r.Context(),
			listleveloptions.Command{
				ActorID: actorID,
				Search:  search,
				Cursor:  cursor,
				Limit:   pageSize,
			},
		)
		nextCursor, prevCursor = result.NextCursor, result.PrevCursor
		if err == nil {
			data["article_levels"] = levelResponses(result.Levels)
		}
	case "sections":
		var result listsectionoptions.Result
		result, err = handler.ListSectionOptions.Execute(
			r.Context(),
			listsectionoptions.Command{
				ActorID: actorID,
				Search:  search,
				Cursor:  cursor,
				Limit:   pageSize,
			},
		)
		nextCursor, prevCursor = result.NextCursor, result.PrevCursor
		if err == nil {
			data["sections"] = sectionResponses(result.Sections)
		}
	}
	if err != nil {
		response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
		return
	}
	writeListResponse(w, r, data, nextCursor, prevCursor, pageSize)
}

func (handler *Handler) listCreateOptions(
	w http.ResponseWriter,
	r *http.Request,
	actorID uuid.UUID,
	kind string,
	pageSize int32,
	search string,
	cursor string,
) {
	data := map[string]any{}
	var nextCursor, prevCursor string
	var err error
	switch kind {
	case "types":
		var result listcreatetypeoptions.Result
		result, err = handler.ListCreateTypeOptions.Execute(
			r.Context(),
			listcreatetypeoptions.Command{
				ActorID: actorID,
				Search:  search,
				Cursor:  cursor,
				Limit:   pageSize,
			},
		)
		nextCursor, prevCursor = result.NextCursor, result.PrevCursor
		if err == nil {
			data["article_types"] = typeResponses(result.Types)
		}
	case "levels":
		typeID, ok := requiredID(w, r, r.URL.Query().Get("article_type_id"))
		if !ok {
			return
		}
		var result listcreateleveloptions.Result
		result, err = handler.ListCreateLevelOptions.Execute(
			r.Context(),
			listcreateleveloptions.Command{
				ActorID:       actorID,
				ArticleTypeID: typeID,
				Search:        search,
				Cursor:        cursor,
				Limit:         pageSize,
			},
		)
		nextCursor, prevCursor = result.NextCursor, result.PrevCursor
		if err == nil {
			data["article_levels"] = levelResponses(result.Levels)
		}
	}
	if err != nil {
		response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
		return
	}
	writeListResponse(w, r, data, nextCursor, prevCursor, pageSize)
}

func typeResponses(items []domain.ArticleType) []typeResponse {
	result := make([]typeResponse, 0, len(items))
	for _, item := range items {
		result = append(result, toType(item))
	}
	return result
}

func levelResponses(items []domain.ArticleLevel) []levelResponse {
	result := make([]levelResponse, 0, len(items))
	for _, item := range items {
		result = append(result, toLevel(item))
	}
	return result
}

func sectionResponses(items []domain.Section) []sectionResponse {
	result := make([]sectionResponse, 0, len(items))
	for _, item := range items {
		result = append(result, toSection(item))
	}
	return result
}
