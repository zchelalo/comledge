package domain

import (
	"encoding/json"
	"time"

	"github.com/zchelalo/comledge/apps/api/pkg/enums"
)

type Version struct {
	id            VersionID
	articleID     ArticleID
	versionNumber int
	revision      int64
	title         Title
	contentJSON   json.RawMessage
	contentText   string
	status        enums.ArticleVersionStatus
	createdBy     UserID
	lastUpdatedBy UserID
	createdAt     time.Time
	updatedAt     time.Time
	publishedAt   *time.Time
	archivedAt    *time.Time
}

func NewVersion(
	id VersionID,
	articleID ArticleID,
	versionNumber int,
	title Title,
	contentJSON json.RawMessage,
	contentText string,
	status enums.ArticleVersionStatus,
	createdBy, lastUpdatedBy UserID,
	now time.Time,
) (Version, error) {
	if versionNumber < 1 {
		return Version{}, ErrInvalidVersionNumber
	}
	if !status.Valid() {
		return Version{}, ErrInvalidArticleStatus
	}
	return Version{
		id:            id,
		articleID:     articleID,
		versionNumber: versionNumber,
		title:         title,
		contentJSON:   contentJSON,
		contentText:   contentText,
		status:        status,
		createdBy:     createdBy,
		lastUpdatedBy: lastUpdatedBy,
		createdAt:     now,
		updatedAt:     now,
	}, nil
}

func RehydrateVersion(
	id VersionID,
	articleID ArticleID,
	versionNumber int,
	revision int64,
	title Title,
	contentJSON json.RawMessage,
	contentText string,
	status enums.ArticleVersionStatus,
	createdBy, lastUpdatedBy UserID,
	createdAt, updatedAt time.Time,
	publishedAt, archivedAt *time.Time,
) (Version, error) {
	if versionNumber < 1 {
		return Version{}, ErrInvalidVersionNumber
	}
	if revision < 0 {
		return Version{}, ErrInvalidVersionNumber
	}
	if !status.Valid() {
		return Version{}, ErrInvalidArticleStatus
	}
	return Version{
		id:            id,
		articleID:     articleID,
		versionNumber: versionNumber,
		revision:      revision,
		title:         title,
		contentJSON:   contentJSON,
		contentText:   contentText,
		status:        status,
		createdBy:     createdBy,
		lastUpdatedBy: lastUpdatedBy,
		createdAt:     createdAt,
		updatedAt:     updatedAt,
		publishedAt:   publishedAt,
		archivedAt:    archivedAt,
	}, nil
}

func (version Version) ID() VersionID                      { return version.id }
func (version Version) ArticleID() ArticleID               { return version.articleID }
func (version Version) Number() int                        { return version.versionNumber }
func (version Version) Revision() int64                    { return version.revision }
func (version Version) Title() Title                       { return version.title }
func (version Version) ContentJSON() json.RawMessage       { return version.contentJSON }
func (version Version) ContentText() string                { return version.contentText }
func (version Version) Status() enums.ArticleVersionStatus { return version.status }
func (version Version) CreatedBy() UserID                  { return version.createdBy }
func (version Version) LastUpdatedBy() UserID              { return version.lastUpdatedBy }
func (version Version) CreatedAt() time.Time               { return version.createdAt }
func (version Version) UpdatedAt() time.Time               { return version.updatedAt }
func (version Version) PublishedAt() *time.Time            { return version.publishedAt }
func (version Version) ArchivedAt() *time.Time             { return version.archivedAt }

func (version *Version) UpdateContent(
	title Title,
	contentJSON json.RawMessage,
	contentText string,
	updatedBy UserID,
	now time.Time,
) error {
	if version.status != enums.ArticleVersionStatusDraft {
		return ErrVersionNotPublishable
	}
	version.title = title
	version.contentJSON = contentJSON
	version.contentText = contentText
	version.lastUpdatedBy = updatedBy
	version.updatedAt = now
	version.revision++
	return nil
}

func (version *Version) Publish(now time.Time) error {
	if version.status != enums.ArticleVersionStatusDraft || version.contentText == "" {
		return ErrVersionNotPublishable
	}
	version.status = enums.ArticleVersionStatusPublished
	version.publishedAt = &now
	version.updatedAt = now
	version.revision++
	return nil
}

func (version *Version) Archive(now time.Time) {
	version.status = enums.ArticleVersionStatusArchived
	version.archivedAt = &now
	version.updatedAt = now
}
