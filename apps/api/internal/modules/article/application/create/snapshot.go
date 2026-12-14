package create

import (
	"encoding/json"
	"fmt"
	"time"

	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
)

// creationSnapshot is the immutable encoding of the original creation result.
// It excludes anything that can change after creation (later drafts, edits, or
// publications), so an idempotent replay always returns what the first attempt
// answered.
type creationSnapshot struct {
	Article snapshotArticle `json:"article"`
	Version snapshotVersion `json:"version"`
}

type snapshotArticle struct {
	ID                 string     `json:"id"`
	Slug               string     `json:"slug"`
	ArticleTypeID      string     `json:"article_type_id"`
	ArticleLevelID     string     `json:"article_level_id"`
	SectionID          *string    `json:"section_id"`
	CreatedBy          string     `json:"created_by"`
	OwnerID            string     `json:"owner_id"`
	PublishedVersionID *string    `json:"published_version_id"`
	DraftVersionID     *string    `json:"draft_version_id"`
	SortOrder          int        `json:"sort_order"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
	ArchivedAt         *time.Time `json:"archived_at"`
	DeletedAt          *time.Time `json:"deleted_at"`
}

type snapshotVersion struct {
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
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
	PublishedAt   *time.Time      `json:"published_at"`
	ArchivedAt    *time.Time      `json:"archived_at"`
}

func encodeCreationSnapshot(article domain.Article, version domain.Version) ([]byte, error) {
	snapshot := creationSnapshot{
		Article: snapshotArticle{
			ID:                 article.ID().String(),
			Slug:               article.Slug().String(),
			ArticleTypeID:      article.ArticleTypeID().String(),
			ArticleLevelID:     article.ArticleLevelID().String(),
			SectionID:          optionalStringID(article.SectionID()),
			CreatedBy:          article.CreatedBy().String(),
			OwnerID:            article.OwnerID().String(),
			PublishedVersionID: optionalStringID(article.PublishedVersionID()),
			DraftVersionID:     optionalStringID(article.DraftVersionID()),
			SortOrder:          article.SortOrder(),
			CreatedAt:          article.CreatedAt(),
			UpdatedAt:          article.UpdatedAt(),
			ArchivedAt:         article.ArchivedAt(),
			DeletedAt:          article.DeletedAt(),
		},
		Version: snapshotVersion{
			ID:            version.ID().String(),
			ArticleID:     version.ArticleID().String(),
			VersionNumber: version.Number(),
			Revision:      version.Revision(),
			Title:         version.Title().String(),
			ContentJSON:   version.ContentJSON(),
			ContentText:   version.ContentText(),
			Status:        version.Status().String(),
			CreatedBy:     version.CreatedBy().String(),
			LastUpdatedBy: version.LastUpdatedBy().String(),
			CreatedAt:     version.CreatedAt(),
			UpdatedAt:     version.UpdatedAt(),
			PublishedAt:   version.PublishedAt(),
			ArchivedAt:    version.ArchivedAt(),
		},
	}
	encoded, err := json.Marshal(snapshot)
	if err != nil {
		return nil, apperror.ErrMapping.At("article.Create.encodeSnapshot").Because(err)
	}
	return encoded, nil
}

func decodeCreationSnapshot(raw []byte) (Result, error) {
	var snapshot creationSnapshot
	if err := json.Unmarshal(raw, &snapshot); err != nil {
		return Result{}, apperror.ErrMapping.At("article.Create.decodeSnapshot").Because(err)
	}
	article, err := decodeSnapshotArticle(snapshot.Article)
	if err != nil {
		return Result{}, err
	}
	version, err := decodeSnapshotVersion(snapshot.Version)
	if err != nil {
		return Result{}, err
	}
	return Result{Article: article, Version: version}, nil
}

func decodeSnapshotArticle(snapshot snapshotArticle) (domain.Article, error) {
	rawID, err := snapshotUUID(snapshot.ID)
	if err != nil {
		return domain.Article{}, err
	}
	id, err := domain.NewArticleID(rawID)
	if err != nil {
		return domain.Article{}, snapshotMappingError(err)
	}
	slug, err := domain.NewSlug(snapshot.Slug)
	if err != nil {
		return domain.Article{}, snapshotMappingError(err)
	}
	rawTypeID, err := snapshotUUID(snapshot.ArticleTypeID)
	if err != nil {
		return domain.Article{}, err
	}
	typeID, err := domain.NewArticleTypeID(rawTypeID)
	if err != nil {
		return domain.Article{}, snapshotMappingError(err)
	}
	rawLevelID, err := snapshotUUID(snapshot.ArticleLevelID)
	if err != nil {
		return domain.Article{}, err
	}
	levelID, err := domain.NewArticleLevelID(rawLevelID)
	if err != nil {
		return domain.Article{}, snapshotMappingError(err)
	}
	sectionID, err := optionalSectionID(snapshot.SectionID)
	if err != nil {
		return domain.Article{}, err
	}
	rawCreatedBy, err := snapshotUUID(snapshot.CreatedBy)
	if err != nil {
		return domain.Article{}, err
	}
	createdBy, err := domain.NewUserID(rawCreatedBy)
	if err != nil {
		return domain.Article{}, snapshotMappingError(err)
	}
	rawOwnerID, err := snapshotUUID(snapshot.OwnerID)
	if err != nil {
		return domain.Article{}, err
	}
	ownerID, err := domain.NewUserID(rawOwnerID)
	if err != nil {
		return domain.Article{}, snapshotMappingError(err)
	}
	publishedID, err := optionalVersionID(snapshot.PublishedVersionID)
	if err != nil {
		return domain.Article{}, err
	}
	draftID, err := optionalVersionID(snapshot.DraftVersionID)
	if err != nil {
		return domain.Article{}, err
	}
	return domain.RehydrateArticle(
		id,
		slug,
		typeID,
		levelID,
		sectionID,
		createdBy,
		ownerID,
		publishedID,
		draftID,
		snapshot.SortOrder,
		snapshot.CreatedAt,
		snapshot.UpdatedAt,
		snapshot.ArchivedAt,
		snapshot.DeletedAt,
	), nil
}

func decodeSnapshotVersion(snapshot snapshotVersion) (domain.Version, error) {
	rawID, err := snapshotUUID(snapshot.ID)
	if err != nil {
		return domain.Version{}, err
	}
	id, err := domain.NewVersionID(rawID)
	if err != nil {
		return domain.Version{}, snapshotMappingError(err)
	}
	rawArticleID, err := snapshotUUID(snapshot.ArticleID)
	if err != nil {
		return domain.Version{}, err
	}
	articleID, err := domain.NewArticleID(rawArticleID)
	if err != nil {
		return domain.Version{}, snapshotMappingError(err)
	}
	title, err := domain.NewTitle(snapshot.Title)
	if err != nil {
		return domain.Version{}, snapshotMappingError(err)
	}
	status, err := enums.ParseArticleVersionStatus(snapshot.Status)
	if err != nil {
		return domain.Version{}, snapshotMappingError(err)
	}
	rawCreatedBy, err := snapshotUUID(snapshot.CreatedBy)
	if err != nil {
		return domain.Version{}, err
	}
	createdBy, err := domain.NewUserID(rawCreatedBy)
	if err != nil {
		return domain.Version{}, snapshotMappingError(err)
	}
	rawLastUpdatedBy, err := snapshotUUID(snapshot.LastUpdatedBy)
	if err != nil {
		return domain.Version{}, err
	}
	lastUpdatedBy, err := domain.NewUserID(rawLastUpdatedBy)
	if err != nil {
		return domain.Version{}, snapshotMappingError(err)
	}
	return domain.RehydrateVersion(
		id,
		articleID,
		snapshot.VersionNumber,
		snapshot.Revision,
		title,
		snapshot.ContentJSON,
		snapshot.ContentText,
		status,
		createdBy,
		lastUpdatedBy,
		snapshot.CreatedAt,
		snapshot.UpdatedAt,
		snapshot.PublishedAt,
		snapshot.ArchivedAt,
	)
}

func optionalStringID[T fmt.Stringer](value *T) *string {
	if value == nil {
		return nil
	}
	text := (*value).String()
	return &text
}

func snapshotUUID(raw string) (uuid.UUID, error) {
	value, err := uuid.Parse(raw)
	if err != nil {
		return uuid.UUID{}, snapshotMappingError(err)
	}
	return value, nil
}

func optionalSectionID(raw *string) (*domain.SectionID, error) {
	if raw == nil {
		return nil, nil
	}
	parsed, err := snapshotUUID(*raw)
	if err != nil {
		return nil, err
	}
	id, err := domain.NewSectionID(parsed)
	if err != nil {
		return nil, snapshotMappingError(err)
	}
	return &id, nil
}

func optionalVersionID(raw *string) (*domain.VersionID, error) {
	if raw == nil {
		return nil, nil
	}
	parsed, err := snapshotUUID(*raw)
	if err != nil {
		return nil, err
	}
	id, err := domain.NewVersionID(parsed)
	if err != nil {
		return nil, snapshotMappingError(err)
	}
	return &id, nil
}

func snapshotMappingError(err error) error {
	return apperror.ErrMapping.At("article.Create.decodeSnapshot").Because(err)
}
