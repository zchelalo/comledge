package v1

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"github.com/zchelalo/comledge/apps/api/pkg/parse"
	"github.com/zchelalo/comledge/apps/api/pkg/response"
)

func actor(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, ok := middleware.SubjectIDFrom(r.Context())
	if !ok {
		response.WriteError(
			w,
			401,
			response.APIError{Code: "unauthorized", Message: "subject id not found in context"},
			middleware.RequestIDFrom(r.Context()),
		)
	}
	return id, ok
}

func pathID(w http.ResponseWriter, r *http.Request, name string) (uuid.UUID, bool) {
	id, err := parse.UUID(r.PathValue(name))
	if err != nil {
		response.WriteError(
			w,
			400,
			response.APIError{Code: "invalid_id", Message: "invalid resource id"},
			middleware.RequestIDFrom(r.Context()),
		)
		return uuid.Nil(), false
	}
	return id, true
}

func optionalID(w http.ResponseWriter, r *http.Request, raw string) (*uuid.UUID, bool) {
	id, err := parse.OptionalUUID(raw)
	if err != nil {
		response.WriteError(
			w,
			400,
			response.APIError{Code: "invalid_id", Message: "invalid resource id"},
			middleware.RequestIDFrom(r.Context()),
		)
		return nil, false
	}
	return id, true
}

func requiredID(w http.ResponseWriter, r *http.Request, raw string) (uuid.UUID, bool) {
	id, err := parse.UUID(raw)
	if err != nil {
		response.WriteError(
			w,
			http.StatusBadRequest,
			response.APIError{Code: "invalid_id", Message: "invalid resource id"},
			middleware.RequestIDFrom(r.Context()),
		)
		return uuid.Nil(), false
	}
	return id, true
}

func decode(w http.ResponseWriter, r *http.Request, target any) bool {
	if json.NewDecoder(r.Body).Decode(target) != nil {
		response.WriteError(
			w,
			400,
			response.APIError{Code: "invalid_json", Message: "invalid json body"},
			middleware.RequestIDFrom(r.Context()),
		)
		return false
	}
	return true
}

func limit(w http.ResponseWriter, r *http.Request, fallback int32) (int32, bool) {
	raw := r.URL.Query().Get("limit")
	if raw == "" {
		return fallback, true
	}
	value, err := strconv.ParseInt(raw, 10, 32)
	if err != nil || value <= 0 {
		response.WriteError(
			w,
			400,
			response.APIError{Code: "invalid_limit", Message: "limit must be greater than 0"},
			middleware.RequestIDFrom(r.Context()),
		)
		return 0, false
	}
	return int32(value), true
}

func effect(w http.ResponseWriter, r *http.Request) (enums.PermissionEffect, bool) {
	var body struct {
		Effect string `json:"effect"`
	}
	if !decode(w, r, &body) {
		return "", false
	}
	value, err := enums.ParsePermissionEffect(body.Effect)
	if err != nil {
		response.WriteError(
			w,
			400,
			response.APIError{Code: "invalid_permission_effect", Message: "permission effect must be allow or deny"},
			middleware.RequestIDFrom(r.Context()),
		)
		return "", false
	}
	return value, true
}

func noContent(w http.ResponseWriter, r *http.Request, err error) {
	if err != nil {
		response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func stringID[T interface{ String() string }](value *T) *string {
	if value == nil {
		return nil
	}
	text := (*value).String()
	return &text
}

type articleResponse struct {
	ID                 string  `json:"id"`
	Slug               string  `json:"slug"`
	ArticleTypeID      string  `json:"article_type_id"`
	ArticleLevelID     string  `json:"article_level_id"`
	SectionID          *string `json:"section_id,omitempty"`
	CreatedBy          string  `json:"created_by"`
	OwnerID            string  `json:"owner_id"`
	PublishedVersionID *string `json:"published_version_id,omitempty"`
	DraftVersionID     *string `json:"draft_version_id,omitempty"`
	SortOrder          int     `json:"sort_order"`
	MetadataRevision   int64   `json:"metadata_revision"`
	CreatedAt          string  `json:"created_at"`
	UpdatedAt          string  `json:"updated_at"`
	ArchivedAt         *string `json:"archived_at,omitempty"`
}

type versionResponse struct {
	ID            string          `json:"id"`
	ArticleID     string          `json:"article_id"`
	VersionNumber int             `json:"version_number"`
	Revision      int64           `json:"revision"`
	Title         string          `json:"title"`
	ContentJSON   json.RawMessage `json:"content_json"`
	ContentText   string          `json:"content_text"`
	Status        string          `json:"status"`
	CreatedBy     string          `json:"created_by"`
	LastUpdatedBy string          `json:"last_updated_by"`
	CreatedAt     string          `json:"created_at"`
	UpdatedAt     string          `json:"updated_at"`
	PublishedAt   *string         `json:"published_at,omitempty"`
	ArchivedAt    *string         `json:"archived_at,omitempty"`
}

type contributorResponse struct {
	UserID             string `json:"user_id"`
	FirstContributedAt string `json:"first_contributed_at"`
	LastContributedAt  string `json:"last_contributed_at"`
}

func toContributors(values []domain.Contributor) []contributorResponse {
	result := make([]contributorResponse, 0, len(values))
	for _, value := range values {
		result = append(result, contributorResponse{
			UserID:             value.UserID().String(),
			FirstContributedAt: value.FirstContributedAt().UTC().Format(time.RFC3339),
			LastContributedAt:  value.LastContributedAt().UTC().Format(time.RFC3339),
		})
	}
	return result
}

func timestamp(value *time.Time) *string {
	if value == nil {
		return nil
	}
	result := value.UTC().Format(time.RFC3339)
	return &result
}

func toArticle(value domain.Article) articleResponse {
	return articleResponse{
		ID:                 value.ID().String(),
		Slug:               value.Slug().String(),
		ArticleTypeID:      value.ArticleTypeID().String(),
		ArticleLevelID:     value.ArticleLevelID().String(),
		SectionID:          stringID(value.SectionID()),
		CreatedBy:          value.CreatedBy().String(),
		OwnerID:            value.OwnerID().String(),
		PublishedVersionID: stringID(value.PublishedVersionID()),
		DraftVersionID:     stringID(value.DraftVersionID()),
		SortOrder:          value.SortOrder(),
		MetadataRevision:   value.MetadataRevision(),
		CreatedAt:          value.CreatedAt().UTC().Format(time.RFC3339),
		UpdatedAt:          value.UpdatedAt().UTC().Format(time.RFC3339),
		ArchivedAt:         timestamp(value.ArchivedAt()),
	}
}

func toVersion(value domain.Version) versionResponse {
	return versionResponse{
		ID:            value.ID().String(),
		ArticleID:     value.ArticleID().String(),
		VersionNumber: value.Number(),
		Revision:      value.Revision(),
		Title:         value.Title().String(),
		ContentJSON:   value.ContentJSON(),
		ContentText:   value.ContentText(),
		Status:        value.Status().String(),
		CreatedBy:     value.CreatedBy().String(),
		LastUpdatedBy: value.LastUpdatedBy().String(),
		CreatedAt:     value.CreatedAt().UTC().Format(time.RFC3339),
		UpdatedAt:     value.UpdatedAt().UTC().Format(time.RFC3339),
		PublishedAt:   timestamp(value.PublishedAt()),
		ArchivedAt:    timestamp(value.ArchivedAt()),
	}
}

type typeResponse struct {
	ID                        string `json:"id"`
	Key                       string `json:"key"`
	Name                      string `json:"name"`
	Description               string `json:"description"`
	OwnerCanEdit              bool   `json:"owner_can_edit"`
	OwnerCanManagePermissions bool   `json:"owner_can_manage_permissions"`
	RequiresPublication       bool   `json:"requires_publication"`
	CreatedAt                 string `json:"created_at"`
	UpdatedAt                 string `json:"updated_at"`
}

func toType(value domain.ArticleType) typeResponse {
	return typeResponse{
		ID:                        value.ID().String(),
		Key:                       value.Key(),
		Name:                      value.Name(),
		Description:               value.Description(),
		OwnerCanEdit:              value.OwnerCanEdit(),
		OwnerCanManagePermissions: value.OwnerCanManagePermissions(),
		RequiresPublication:       value.RequiresPublication(),
		CreatedAt:                 value.CreatedAt().UTC().Format(time.RFC3339),
		UpdatedAt:                 value.UpdatedAt().UTC().Format(time.RFC3339),
	}
}

type levelResponse struct {
	ID          string `json:"id"`
	Key         string `json:"key"`
	Name        string `json:"name"`
	Description string `json:"description"`
	SortOrder   int    `json:"sort_order"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

func toLevel(value domain.ArticleLevel) levelResponse {
	return levelResponse{
		ID:          value.ID().String(),
		Key:         value.Key(),
		Name:        value.Name(),
		Description: value.Description(),
		SortOrder:   value.SortOrder(),
		CreatedAt:   value.CreatedAt().UTC().Format(time.RFC3339),
		UpdatedAt:   value.UpdatedAt().UTC().Format(time.RFC3339),
	}
}

type sectionResponse struct {
	ID          string  `json:"id"`
	ParentID    *string `json:"parent_id,omitempty"`
	Name        string  `json:"name"`
	Slug        string  `json:"slug"`
	Description string  `json:"description"`
	SortOrder   int     `json:"sort_order"`
	CreatedBy   string  `json:"created_by"`
	CreatedAt   string  `json:"created_at"`
	UpdatedAt   string  `json:"updated_at"`
}

type sectionListResponse struct {
	sectionResponse
	HasChildren bool `json:"has_children"`
}

func toSection(value domain.Section) sectionResponse {
	return sectionResponse{
		ID:          value.ID().String(),
		ParentID:    stringID(value.ParentID()),
		Name:        value.Name(),
		Slug:        value.Slug().String(),
		Description: value.Description(),
		SortOrder:   value.SortOrder(),
		CreatedBy:   value.CreatedBy().String(),
		CreatedAt:   value.CreatedAt().UTC().Format(time.RFC3339),
		UpdatedAt:   value.UpdatedAt().UTC().Format(time.RFC3339),
	}
}

func toSectionWithChildren(value domain.Section, hasChildren bool) sectionListResponse {
	return sectionListResponse{
		sectionResponse: toSection(value),
		HasChildren:     hasChildren,
	}
}
