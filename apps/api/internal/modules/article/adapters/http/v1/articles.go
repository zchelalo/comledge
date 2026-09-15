package v1

import (
	"encoding/json"
	"net/http"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/archive"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/create"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/delete"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/edit"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/get"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/publish"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/reassignowner"
	"github.com/zchelalo/comledge/apps/api/pkg/response"
)

type articleBody struct {
	Slug           string          `json:"slug"`
	ArticleTypeID  string          `json:"article_type_id"`
	ArticleLevelID string          `json:"article_level_id"`
	SectionID      *string         `json:"section_id"`
	Title          string          `json:"title"`
	ContentJSON    json.RawMessage `json:"content_json"`
	ContentText    string          `json:"content_text"`
}

type contentBody struct {
	Title       string          `json:"title"`
	ContentJSON json.RawMessage `json:"content_json"`
	ContentText string          `json:"content_text"`
}

func (handler *Handler) CreateArticle(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	var body articleBody
	if !decode(w, r, &body) {
		return
	}
	typeID, ok := requiredID(w, r, body.ArticleTypeID)
	if !ok {
		return
	}
	levelID, ok := requiredID(w, r, body.ArticleLevelID)
	if !ok {
		return
	}
	var sectionRaw string
	if body.SectionID != nil {
		sectionRaw = *body.SectionID
	}
	sectionID, ok := optionalID(w, r, sectionRaw)
	if !ok {
		return
	}
	result, err := handler.Create.Execute(r.Context(), create.Command{ActorID: actorID, Slug: body.Slug, ArticleTypeID: typeID, ArticleLevelID: levelID, SectionID: sectionID, Title: body.Title, ContentJSON: body.ContentJSON, ContentText: body.ContentText})
	if err != nil {
		response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
		return
	}
	response.WriteJSON(w, http.StatusCreated, map[string]any{"article": toArticle(result.Article), "version": toVersion(result.Version)}, nil, middleware.RequestIDFrom(r.Context()))
}

func (handler *Handler) GetArticle(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	articleID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	result, err := handler.Get.Execute(r.Context(), get.Command{ActorID: actorID, ArticleID: articleID})
	if err != nil {
		response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
		return
	}
	response.WriteJSON(w, 200, map[string]any{"article": toArticle(result.Article), "version": toVersion(result.Version)}, nil, middleware.RequestIDFrom(r.Context()))
}

func (handler *Handler) EditArticle(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	articleID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	var body contentBody
	if !decode(w, r, &body) {
		return
	}
	result, err := handler.Edit.Execute(r.Context(), edit.Command{ActorID: actorID, ArticleID: articleID, Title: body.Title, ContentJSON: body.ContentJSON, ContentText: body.ContentText})
	if err != nil {
		response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
		return
	}
	response.WriteJSON(w, 200, map[string]any{"article": toArticle(result.Article), "version": toVersion(result.Version)}, nil, middleware.RequestIDFrom(r.Context()))
}

func (handler *Handler) PublishArticle(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	articleID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	result, err := handler.Publish.Execute(r.Context(), publish.Command{ActorID: actorID, ArticleID: articleID})
	if err != nil {
		response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
		return
	}
	response.WriteJSON(w, 200, map[string]any{"article": toArticle(result.Article), "version": toVersion(result.Version)}, nil, middleware.RequestIDFrom(r.Context()))
}

func (handler *Handler) ArchiveArticle(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	articleID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	noContent(w, r, handler.Archive.Execute(r.Context(), archive.Command{ActorID: actorID, ArticleID: articleID}))
}

func (handler *Handler) DeleteArticle(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	articleID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	noContent(w, r, handler.Delete.Execute(r.Context(), delete.Command{ActorID: actorID, ArticleID: articleID}))
}

func (handler *Handler) ReassignOwnerHandler(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	articleID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	var body struct {
		OwnerID string `json:"owner_id"`
	}
	if !decode(w, r, &body) {
		return
	}
	ownerID, ok := requiredID(w, r, body.OwnerID)
	if !ok {
		return
	}
	noContent(w, r, handler.ReassignOwner.Execute(r.Context(), reassignowner.Command{ActorID: actorID, ArticleID: articleID, OwnerID: ownerID}))
}
