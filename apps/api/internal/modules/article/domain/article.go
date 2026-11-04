package domain

import (
	"time"

	"github.com/zchelalo/comledge/apps/api/pkg/enums"
)

type Article struct {
	id                 ArticleID
	slug               Slug
	articleTypeID      ArticleTypeID
	articleLevelID     ArticleLevelID
	sectionID          *SectionID
	createdBy          UserID
	ownerID            UserID
	publishedVersionID *VersionID
	draftVersionID     *VersionID
	sortOrder          int
	metadataRevision   int64
	createdAt          time.Time
	updatedAt          time.Time
	archivedAt         *time.Time
	deletedAt          *time.Time
}

func NewArticle(
	id ArticleID,
	slug Slug,
	articleTypeID ArticleTypeID,
	articleLevelID ArticleLevelID,
	sectionID *SectionID,
	createdBy, ownerID UserID,
	now time.Time,
) Article {
	return Article{
		id:             id,
		slug:           slug,
		articleTypeID:  articleTypeID,
		articleLevelID: articleLevelID,
		sectionID:      sectionID,
		createdBy:      createdBy,
		ownerID:        ownerID,
		createdAt:      now,
		updatedAt:      now,
	}
}

func RehydrateArticle(
	id ArticleID,
	slug Slug,
	articleTypeID ArticleTypeID,
	articleLevelID ArticleLevelID,
	sectionID *SectionID,
	createdBy, ownerID UserID,
	publishedVersionID, draftVersionID *VersionID,
	sortOrder int,
	createdAt, updatedAt time.Time,
	archivedAt, deletedAt *time.Time,
) Article {
	return RehydrateArticleWithMetadata(
		id,
		slug,
		articleTypeID,
		articleLevelID,
		sectionID,
		createdBy,
		ownerID,
		publishedVersionID,
		draftVersionID,
		sortOrder,
		0,
		createdAt,
		updatedAt,
		archivedAt,
		deletedAt,
	)
}

func RehydrateArticleWithMetadata(
	id ArticleID,
	slug Slug,
	articleTypeID ArticleTypeID,
	articleLevelID ArticleLevelID,
	sectionID *SectionID,
	createdBy, ownerID UserID,
	publishedVersionID, draftVersionID *VersionID,
	sortOrder int,
	metadataRevision int64,
	createdAt, updatedAt time.Time,
	archivedAt, deletedAt *time.Time,
) Article {
	return Article{
		id:                 id,
		slug:               slug,
		articleTypeID:      articleTypeID,
		articleLevelID:     articleLevelID,
		sectionID:          sectionID,
		createdBy:          createdBy,
		ownerID:            ownerID,
		publishedVersionID: publishedVersionID,
		draftVersionID:     draftVersionID,
		sortOrder:          sortOrder,
		metadataRevision:   metadataRevision,
		createdAt:          createdAt,
		updatedAt:          updatedAt,
		archivedAt:         archivedAt,
		deletedAt:          deletedAt,
	}
}

func (article Article) ID() ArticleID                  { return article.id }
func (article Article) Slug() Slug                     { return article.slug }
func (article Article) ArticleTypeID() ArticleTypeID   { return article.articleTypeID }
func (article Article) ArticleLevelID() ArticleLevelID { return article.articleLevelID }
func (article Article) SectionID() *SectionID          { return article.sectionID }
func (article Article) CreatedBy() UserID              { return article.createdBy }
func (article Article) OwnerID() UserID                { return article.ownerID }
func (article Article) PublishedVersionID() *VersionID { return article.publishedVersionID }
func (article Article) DraftVersionID() *VersionID     { return article.draftVersionID }

// DraftOrPublishedVersionID returns the version an editor reads and edits:
// the draft while it exists, otherwise the published version.
func (article Article) DraftOrPublishedVersionID() *VersionID {
	if article.draftVersionID != nil {
		return article.draftVersionID
	}
	return article.publishedVersionID
}
func (article Article) SortOrder() int          { return article.sortOrder }
func (article Article) MetadataRevision() int64 { return article.metadataRevision }
func (article Article) CreatedAt() time.Time    { return article.createdAt }
func (article Article) UpdatedAt() time.Time    { return article.updatedAt }
func (article Article) ArchivedAt() *time.Time  { return article.archivedAt }
func (article Article) DeletedAt() *time.Time   { return article.deletedAt }
func (article Article) IsArchived() bool        { return article.archivedAt != nil }

func (article *Article) SetDraftVersion(versionID VersionID, now time.Time) error {
	if article.IsArchived() {
		return ErrArticleArchived
	}
	article.draftVersionID = &versionID
	article.updatedAt = now
	return nil
}

func (article *Article) MarkContentUpdated(now time.Time) error {
	if article.IsArchived() {
		return ErrArticleArchived
	}
	article.updatedAt = now
	return nil
}

func (article *Article) PublishVersion(version Version, now time.Time) error {
	if article.IsArchived() {
		return ErrArticleArchived
	}
	if version.ArticleID() != article.id || version.Status() != enums.ArticleVersionStatusPublished {
		return ErrVersionNotPublishable
	}
	article.publishedVersionID = &version.id
	article.draftVersionID = nil
	article.updatedAt = now
	return nil
}

func (article *Article) Archive(now time.Time) {
	article.archivedAt = &now
	article.updatedAt = now
}

func (article *Article) SoftDelete(now time.Time) {
	article.deletedAt = &now
	article.updatedAt = now
}

func (article *Article) ChangeOwner(ownerID UserID, now time.Time) {
	article.ownerID = ownerID
	article.updatedAt = now
}

// RenameSlug keeps previous slugs resolvable through the slug-route registry.
// The metadata revision advances only when the canonical slug changes.
func (article *Article) RenameSlug(slug Slug, now time.Time) bool {
	if article.IsArchived() || article.slug == slug {
		return false
	}
	article.slug = slug
	article.metadataRevision++
	article.updatedAt = now
	return true
}
