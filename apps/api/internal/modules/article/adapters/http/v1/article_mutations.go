package v1

import (
	"net/http"
	"strings"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/create"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/edit"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/rename"
	"github.com/zchelalo/comledge/apps/api/pkg/response"
)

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
	var idempotencyKey *uuid.UUID
	if raw := strings.TrimSpace(r.Header.Get("Idempotency-Key")); raw != "" {
		parsed, parseErr := uuid.Parse(raw)
		if parseErr != nil {
			response.WriteAppError(
				w,
				create.ErrInvalidIdempotencyKey,
				middleware.RequestIDFrom(r.Context()),
			)
			return
		}
		idempotencyKey = &parsed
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
			IdempotencyKey: idempotencyKey,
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
	baseVersionID, ok := optionalBodyID(w, r, body.BaseVersionID)
	if !ok {
		return
	}
	result, err := handler.Edit.Execute(
		r.Context(),
		edit.Command{
			ActorID:       actorID,
			ArticleID:     articleID,
			Title:         body.Title,
			ContentJSON:   body.ContentJSON,
			ContentText:   body.ContentText,
			BaseVersionID: baseVersionID,
			BaseRevision:  body.BaseRevision,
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

func (handler *Handler) RenameArticle(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	articleID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	var body identityBody
	if !decode(w, r, &body) {
		return
	}
	baseVersionID, ok := optionalBodyID(w, r, body.BaseVersionID)
	if !ok {
		return
	}
	result, err := handler.Rename.Execute(
		r.Context(),
		rename.Command{
			ActorID:              actorID,
			ArticleID:            articleID,
			Title:                body.Title,
			Slug:                 body.Slug,
			BaseVersionID:        baseVersionID,
			BaseRevision:         body.BaseRevision,
			BaseMetadataRevision: body.BaseMetadataRevision,
		},
	)
	if err != nil {
		response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
		return
	}
	response.WriteJSON(
		w,
		200,
		map[string]any{
			"article": toArticle(result.Article),
			"version": toVersion(result.Version),
		},
		nil,
		middleware.RequestIDFrom(r.Context()),
	)
}
