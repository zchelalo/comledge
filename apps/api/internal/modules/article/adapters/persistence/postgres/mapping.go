package postgres

import (
	"strings"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgtype"
	articledb "github.com/zchelalo/comledge/apps/api/internal/db/sqlc/article"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
)

func ts(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }
func nts(t *time.Time) pgtype.Timestamptz {
	if t == nil {
		return pgtype.Timestamptz{}
	}
	return ts(*t)
}

func text(s string) pgtype.Text { return pgtype.Text{String: s, Valid: true} }
func searchText(s string) pgtype.Text {
	s = strings.TrimSpace(s)
	if s == "" {
		return pgtype.Text{}
	}
	return text(s)
}

func optText(v pgtype.Text) string {
	if !v.Valid {
		return ""
	}
	return v.String
}

func timeOf(v pgtype.Timestamptz) (time.Time, error) {
	if !v.Valid {
		return time.Time{}, apperror.ErrMapping
	}
	return v.Time, nil
}

func aclTimes(
	op string,
	created pgtype.Timestamptz,
	updated pgtype.Timestamptz,
) (time.Time, time.Time, error) {
	createdAt, err := timeOf(created)
	if err != nil {
		return time.Time{}, time.Time{}, apperror.ErrMapping.At(op).Because(err)
	}
	updatedAt, err := timeOf(updated)
	if err != nil {
		return time.Time{}, time.Time{}, apperror.ErrMapping.At(op).Because(err)
	}
	return createdAt, updatedAt, nil
}

func optTime(v pgtype.Timestamptz) *time.Time {
	if !v.Valid {
		return nil
	}
	t := v.Time
	return &t
}

func sid(v *uuid.UUID) (*domain.SectionID, error) {
	if v == nil {
		return nil, nil
	}
	x, e := domain.NewSectionID(*v)
	return &x, e
}

func vid(v *uuid.UUID) (*domain.VersionID, error) {
	if v == nil {
		return nil, nil
	}
	x, e := domain.NewVersionID(*v)
	return &x, e
}

func articleFrom(r articledb.Article) (domain.Article, error) {
	id, e := domain.NewArticleID(r.ID)
	if e != nil {
		return domain.Article{}, e
	}
	sl, e := domain.NewSlug(r.Slug)
	if e != nil {
		return domain.Article{}, e
	}
	ty, e := domain.NewArticleTypeID(r.ArticleTypeID)
	if e != nil {
		return domain.Article{}, e
	}
	le, e := domain.NewArticleLevelID(r.ArticleLevelID)
	if e != nil {
		return domain.Article{}, e
	}
	sec, e := sid(r.SectionID)
	if e != nil {
		return domain.Article{}, e
	}
	cb, e := domain.NewUserID(r.CreatedBy)
	if e != nil {
		return domain.Article{}, e
	}
	ow, e := domain.NewUserID(r.OwnerID)
	if e != nil {
		return domain.Article{}, e
	}
	pub, e := vid(r.PublishedVersionID)
	if e != nil {
		return domain.Article{}, e
	}
	dr, e := vid(r.DraftVersionID)
	if e != nil {
		return domain.Article{}, e
	}
	c, e := timeOf(r.CreatedAt)
	if e != nil {
		return domain.Article{}, e
	}
	u, e := timeOf(r.UpdatedAt)
	if e != nil {
		return domain.Article{}, e
	}
	return domain.RehydrateArticleWithMetadata(
		id,
		sl,
		ty,
		le,
		sec,
		cb,
		ow,
		pub,
		dr,
		int(r.SortOrder),
		int64(r.MetadataRevision),
		c,
		u,
		optTime(r.ArchivedAt),
		optTime(r.DeletedAt),
	), nil
}

func versionFrom(r articledb.ArticleVersion) (domain.Version, error) {
	id, e := domain.NewVersionID(r.ID)
	if e != nil {
		return domain.Version{}, e
	}
	a, e := domain.NewArticleID(r.ArticleID)
	if e != nil {
		return domain.Version{}, e
	}
	t, e := domain.NewTitle(r.Title)
	if e != nil {
		return domain.Version{}, e
	}
	cb, e := domain.NewUserID(r.CreatedBy)
	if e != nil {
		return domain.Version{}, e
	}
	ub, e := domain.NewUserID(r.LastUpdatedBy)
	if e != nil {
		return domain.Version{}, e
	}
	c, e := timeOf(r.CreatedAt)
	if e != nil {
		return domain.Version{}, e
	}
	u, e := timeOf(r.UpdatedAt)
	if e != nil {
		return domain.Version{}, e
	}
	return domain.RehydrateVersion(
		id,
		a,
		int(r.VersionNumber),
		r.Revision,
		t,
		r.ContentJson,
		r.ContentText,
		r.Status,
		cb,
		ub,
		c,
		u,
		optTime(r.PublishedAt),
		optTime(r.ArchivedAt),
	)
}

func sectionFrom(r articledb.Section) (domain.Section, error) {
	id, e := domain.NewSectionID(r.ID)
	if e != nil {
		return domain.Section{}, e
	}
	p, e := sid(r.ParentID)
	if e != nil {
		return domain.Section{}, e
	}
	sl, e := domain.NewSlug(r.Slug)
	if e != nil {
		return domain.Section{}, e
	}
	cb, e := domain.NewUserID(r.CreatedBy)
	if e != nil {
		return domain.Section{}, e
	}
	c, e := timeOf(r.CreatedAt)
	if e != nil {
		return domain.Section{}, e
	}
	u, e := timeOf(r.UpdatedAt)
	if e != nil {
		return domain.Section{}, e
	}
	return domain.RehydrateSection(
		id,
		p,
		r.Name,
		sl,
		optText(r.Description),
		int(r.SortOrder),
		cb,
		c,
		u,
		optTime(r.DeletedAt),
	), nil
}

func typeFrom(r articledb.ArticleType) (domain.ArticleType, error) {
	id, e := domain.NewArticleTypeID(r.ID)
	if e != nil {
		return domain.ArticleType{}, e
	}
	c, e := timeOf(r.CreatedAt)
	if e != nil {
		return domain.ArticleType{}, e
	}
	u, e := timeOf(r.UpdatedAt)
	if e != nil {
		return domain.ArticleType{}, e
	}
	return domain.RehydrateArticleType(
		id,
		r.Key,
		r.Name,
		optText(r.Description),
		r.OwnerCanEdit,
		r.OwnerCanManagePermissions,
		r.RequiresPublication,
		c,
		u,
		optTime(r.DeletedAt),
	), nil
}

func levelFrom(r articledb.ArticleLevel) (domain.ArticleLevel, error) {
	id, e := domain.NewArticleLevelID(r.ID)
	if e != nil {
		return domain.ArticleLevel{}, e
	}
	c, e := timeOf(r.CreatedAt)
	if e != nil {
		return domain.ArticleLevel{}, e
	}
	u, e := timeOf(r.UpdatedAt)
	if e != nil {
		return domain.ArticleLevel{}, e
	}
	return domain.RehydrateArticleLevel(
		id,
		r.Key,
		r.Name,
		optText(r.Description),
		int(r.SortOrder),
		c,
		u,
		optTime(r.DeletedAt),
	), nil
}
