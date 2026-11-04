package v1

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/archive"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/create"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/delete"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/edit"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/get"
	articlelist "github.com/zchelalo/comledge/apps/api/internal/modules/article/application/list"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/publish"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/reassignowner"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/rename"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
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
	Title         string          `json:"title"`
	ContentJSON   json.RawMessage `json:"content_json"`
	ContentText   string          `json:"content_text"`
	BaseVersionID *string         `json:"base_version_id"`
	BaseRevision  *int64          `json:"base_revision"`
}

type identityBody struct {
	Title                string  `json:"title"`
	Slug                 string  `json:"slug"`
	BaseVersionID        *string `json:"base_version_id"`
	BaseRevision         *int64  `json:"base_revision"`
	BaseMetadataRevision *int64  `json:"base_metadata_revision"`
}

type articleListResponse struct {
	ID                 string                 `json:"id"`
	Slug               string                 `json:"slug"`
	Title              string                 `json:"title"`
	ArticleTypeID      string                 `json:"article_type_id"`
	ArticleLevelID     string                 `json:"article_level_id"`
	SectionID          *string                `json:"section_id,omitempty"`
	CreatedBy          string                 `json:"created_by"`
	OwnerID            string                 `json:"owner_id"`
	PublishedVersionID *string                `json:"published_version_id,omitempty"`
	DraftVersionID     *string                `json:"draft_version_id,omitempty"`
	CreatedAt          string                 `json:"created_at"`
	UpdatedAt          string                 `json:"updated_at"`
	ArticleType        optionResponse         `json:"article_type"`
	ArticleLevel       optionResponse         `json:"article_level"`
	Section            *sectionOptionResponse `json:"section,omitempty"`
}

type optionResponse struct {
	ID   string `json:"id"`
	Key  string `json:"key"`
	Name string `json:"name"`
}

type sectionOptionResponse struct {
	ID   string `json:"id"`
	Slug string `json:"slug"`
	Name string `json:"name"`
}

type contributorViewResponse struct {
	UserID             string `json:"user_id"`
	DisplayName        string `json:"display_name"`
	FirstContributedAt string `json:"first_contributed_at"`
	LastContributedAt  string `json:"last_contributed_at"`
}

func toContributorResponses(result get.Result) []contributorViewResponse {
	items := make([]contributorViewResponse, 0, len(result.Contributors))
	for _, contributor := range result.Contributors {
		items = append(items, contributorViewResponse{
			UserID:             contributor.UserID().String(),
			DisplayName:        result.ContributorLabels[contributor.UserID()],
			FirstContributedAt: contributor.FirstContributedAt().UTC().Format(time.RFC3339),
			LastContributedAt:  contributor.LastContributedAt().UTC().Format(time.RFC3339),
		})
	}
	return items
}

func toSectionPath(values []domain.Section) []sectionOptionResponse {
	items := make([]sectionOptionResponse, 0, len(values))
	for _, value := range values {
		items = append(items, sectionOptionResponse{
			ID: value.ID().String(), Slug: value.Slug().String(), Name: value.Name(),
		})
	}
	return items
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
	sectionValue := strings.TrimSpace(r.URL.Query().Get("section_id"))
	sectionNone := sectionValue == "none"
	var sectionID *uuid.UUID
	if !sectionNone {
		sectionID, ok = optionalID(w, r, sectionValue)
		if !ok {
			return
		}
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
			SectionNone:    sectionNone,
			ArticleTypeID:  typeID,
			ArticleLevelID: levelID,
			Search:         r.URL.Query().Get("search"),
			InContent:      inContent,
			Collection:     strings.TrimSpace(r.URL.Query().Get("collection")),
			Sort:           strings.TrimSpace(r.URL.Query().Get("sort")),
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
	var section *sectionOptionResponse
	if item.Section != nil {
		section = &sectionOptionResponse{
			ID:   item.Section.ID().String(),
			Slug: item.Section.Slug().String(),
			Name: item.Section.Name(),
		}
	}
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
		ArticleType: optionResponse{
			ID: item.ArticleType.ID().String(), Key: item.ArticleType.Key(), Name: item.ArticleType.Name(),
		},
		ArticleLevel: optionResponse{
			ID: item.ArticleLevel.ID().String(), Key: item.ArticleLevel.Key(), Name: item.ArticleLevel.Name(),
		},
		Section: section,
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

func (handler *Handler) GetArticle(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	raw := r.PathValue("id")
	command := get.Command{ActorID: actorID}
	if articleID, parseErr := uuid.Parse(raw); parseErr == nil {
		command.ArticleID = articleID
	} else {
		command.Slug = raw
	}
	result, err := handler.Get.Execute(r.Context(), command)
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
			"contributors": toContributorResponses(result),
			"owner": map[string]any{
				"user_id":      result.Article.OwnerID().String(),
				"display_name": result.OwnerLabel,
			},
			"article_type":         toType(result.ArticleType),
			"article_level":        toLevel(result.ArticleLevel),
			"section_path":         toSectionPath(result.SectionPath),
			"capabilities":         result.Capabilities,
			"attachment_max_bytes": result.AttachmentMaxBytes,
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
