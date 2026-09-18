package v1

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/archive"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/create"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/delete"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/edit"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/get"
	articlelist "github.com/zchelalo/comledge/apps/api/internal/modules/article/application/list"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/publish"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/reassignowner"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/meta"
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

type articleListResponse struct {
	ID                 string  `json:"id"`
	Slug               string  `json:"slug"`
	Title              string  `json:"title"`
	ArticleTypeID      string  `json:"article_type_id"`
	ArticleLevelID     string  `json:"article_level_id"`
	SectionID          *string `json:"section_id,omitempty"`
	CreatedBy          string  `json:"created_by"`
	OwnerID            string  `json:"owner_id"`
	PublishedVersionID *string `json:"published_version_id,omitempty"`
	DraftVersionID     *string `json:"draft_version_id,omitempty"`
	CreatedAt          string  `json:"created_at"`
	UpdatedAt          string  `json:"updated_at"`
}

func (handler *Handler) ListArticles(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	pageSize, ok := limit(w, r, handler.defaultLimit)
	if !ok {
		return
	}
	inContent, ok := parseInContent(w, r)
	if !ok {
		return
	}
	sectionID, ok := optionalID(w, r, r.URL.Query().Get("section_id"))
	if !ok {
		return
	}
	typeID, ok := optionalID(w, r, r.URL.Query().Get("article_type_id"))
	if !ok {
		return
	}
	levelID, ok := optionalID(w, r, r.URL.Query().Get("article_level_id"))
	if !ok {
		return
	}

	result, err := handler.List.Execute(
		r.Context(),
		articlelist.Command{
			ActorID:        actorID,
			SectionID:      sectionID,
			ArticleTypeID:  typeID,
			ArticleLevelID: levelID,
			Search:         r.URL.Query().Get("search"),
			InContent:      inContent,
			Collection:     strings.TrimSpace(r.URL.Query().Get("collection")),
			Cursor:         r.URL.Query().Get("cursor"),
			Limit:          pageSize,
		},
	)
	if err != nil {
		response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
		return
	}
	items := make([]articleListResponse, 0, len(result.Items))
	for _, item := range result.Items {
		items = append(items, toArticleListItem(item))
	}
	response.WriteJSON(
		w,
		http.StatusOK,
		map[string]any{"articles": items},
		meta.New(result.NextCursor, result.PrevCursor, pageSize),
		middleware.RequestIDFrom(r.Context()),
	)
}

func parseInContent(w http.ResponseWriter, r *http.Request) (bool, bool) {
	value := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("in_content")))
	switch value {
	case "", "false", "0":
		return false, true
	case "true", "1":
		return true, true
	default:
		response.WriteError(
			w,
			http.StatusBadRequest,
			response.APIError{Code: "invalid_in_content", Message: "in_content must be true or false"},
			middleware.RequestIDFrom(r.Context()),
		)
		return false, false
	}
}

func toArticleListItem(item ports.ArticleListItem) articleListResponse {
	article := item.Article
	return articleListResponse{
		ID:                 article.ID().String(),
		Slug:               article.Slug().String(),
		Title:              item.Title,
		ArticleTypeID:      article.ArticleTypeID().String(),
		ArticleLevelID:     article.ArticleLevelID().String(),
		SectionID:          stringID(article.SectionID()),
		CreatedBy:          article.CreatedBy().String(),
		OwnerID:            article.OwnerID().String(),
		PublishedVersionID: stringID(article.PublishedVersionID()),
		DraftVersionID:     stringID(article.DraftVersionID()),
		CreatedAt:          article.CreatedAt().UTC().Format(time.RFC3339),
		UpdatedAt:          article.UpdatedAt().UTC().Format(time.RFC3339),
	}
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
	result, err := handler.Create.Execute(
		r.Context(),
		create.Command{
			ActorID:        actorID,
			Slug:           body.Slug,
			ArticleTypeID:  typeID,
			ArticleLevelID: levelID,
			SectionID:      sectionID,
			Title:          body.Title,
			ContentJSON:    body.ContentJSON,
			ContentText:    body.ContentText,
		},
	)
	if err != nil {
		response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
		return
	}
	response.WriteJSON(
		w,
		http.StatusCreated,
		map[string]any{"article": toArticle(result.Article), "version": toVersion(result.Version)},
		nil,
		middleware.RequestIDFrom(r.Context()),
	)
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
	response.WriteJSON(
		w,
		200,
		map[string]any{
			"article":      toArticle(result.Article),
			"version":      toVersion(result.Version),
			"contributors": toContributors(result.Contributors),
		},
		nil,
		middleware.RequestIDFrom(r.Context()),
	)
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
	result, err := handler.Edit.Execute(
		r.Context(),
		edit.Command{
			ActorID:     actorID,
			ArticleID:   articleID,
			Title:       body.Title,
			ContentJSON: body.ContentJSON,
			ContentText: body.ContentText,
		},
	)
	if err != nil {
		response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
		return
	}
	response.WriteJSON(
		w,
		200,
		map[string]any{"article": toArticle(result.Article), "version": toVersion(result.Version)},
		nil,
		middleware.RequestIDFrom(r.Context()),
	)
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
	response.WriteJSON(
		w,
		200,
		map[string]any{"article": toArticle(result.Article), "version": toVersion(result.Version)},
		nil,
		middleware.RequestIDFrom(r.Context()),
	)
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
	noContent(
		w,
		r,
		handler.ReassignOwner.Execute(
			r.Context(),
			reassignowner.Command{ActorID: actorID, ArticleID: articleID, OwnerID: ownerID},
		),
	)
}
