package v1

import (
	"encoding/json"
	"time"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
)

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
