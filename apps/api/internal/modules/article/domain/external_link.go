package domain

import "time"

type ArticleExternalLink struct {
	id        ArticleExternalLinkID
	articleID ArticleID
	label     string
	url       string
	createdBy UserID
	createdAt time.Time
	deletedAt *time.Time
}

func NewArticleExternalLink(
	id ArticleExternalLinkID,
	articleID ArticleID,
	label, url string,
	createdBy UserID,
	now time.Time,
) ArticleExternalLink {
	return ArticleExternalLink{
		id:        id,
		articleID: articleID,
		label:     label,
		url:       url,
		createdBy: createdBy,
		createdAt: now,
	}
}

func RehydrateArticleExternalLink(
	id ArticleExternalLinkID,
	articleID ArticleID,
	label, url string,
	createdBy UserID,
	createdAt time.Time,
	deletedAt *time.Time,
) ArticleExternalLink {
	return ArticleExternalLink{
		id:        id,
		articleID: articleID,
		label:     label,
		url:       url,
		createdBy: createdBy,
		createdAt: createdAt,
		deletedAt: deletedAt,
	}
}

func (link ArticleExternalLink) ID() ArticleExternalLinkID { return link.id }

func (link ArticleExternalLink) ArticleID() ArticleID { return link.articleID }

func (link ArticleExternalLink) Label() string { return link.label }

func (link ArticleExternalLink) URL() string { return link.url }

func (link ArticleExternalLink) CreatedBy() UserID { return link.createdBy }

func (link ArticleExternalLink) CreatedAt() time.Time { return link.createdAt }

func (link ArticleExternalLink) DeletedAt() *time.Time { return link.deletedAt }

func (link *ArticleExternalLink) SoftDelete(now time.Time) bool {
	if link.deletedAt != nil {
		return false
	}
	link.deletedAt = &now
	return true
}
