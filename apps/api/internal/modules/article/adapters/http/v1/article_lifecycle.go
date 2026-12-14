package v1

import (
	"encoding/json"
	"net/http"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/archive"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/delete"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/publish"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/reassignowner"
	"github.com/zchelalo/comledge/apps/api/pkg/response"
)

func (handler *Handler) PublishArticle(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	articleID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	var body struct {
		Title         *string         `json:"title"`
		ContentJSON   json.RawMessage `json:"content_json"`
		ContentText   *string         `json:"content_text"`
		BaseVersionID *string         `json:"base_version_id"`
		BaseRevision  *int64          `json:"base_revision"`
	}
	if r.Body != nil && r.ContentLength != 0 {
		if !decode(w, r, &body) {
			return
		}
	}
	hasTitle := body.Title != nil
	hasContentJSON := body.ContentJSON != nil
	hasContentText := body.ContentText != nil
	hasContent, partial := publishBodyState(hasTitle, hasContentJSON, hasContentText)
	if partial {
		response.WriteError(
			w,
			400,
			response.APIError{
				Code:    "invalid_content",
				Message: "publish content requires title, content_json, and content_text",
			},
			middleware.RequestIDFrom(r.Context()),
		)
		return
	}
	baseVersionID, ok := optionalBodyID(w, r, body.BaseVersionID)
	if !ok {
		return
	}
	command := publish.Command{
		ActorID:       actorID,
		ArticleID:     articleID,
		HasContent:    hasContent,
		BaseVersionID: baseVersionID,
		BaseRevision:  body.BaseRevision,
	}
	if hasTitle {
		command.Title = *body.Title
	}
	if hasContentText {
		command.ContentText = *body.ContentText
	}
	command.ContentJSON = body.ContentJSON
	result, err := handler.Publish.Execute(r.Context(), command)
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

func optionalBodyID(w http.ResponseWriter, r *http.Request, raw *string) (*uuid.UUID, bool) {
	if raw == nil {
		return nil, true
	}
	return optionalID(w, r, *raw)
}

func publishBodyState(hasTitle, hasContentJSON, hasContentText bool) (hasContent, partial bool) {
	hasContent = hasTitle || hasContentJSON || hasContentText
	partial = hasContent && !(hasTitle && hasContentJSON && hasContentText)
	return hasContent, partial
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
