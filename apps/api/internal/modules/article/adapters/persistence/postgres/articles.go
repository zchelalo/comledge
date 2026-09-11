package postgres

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/zchelalo/comledge/apps/api/internal/db/pgerrors"
	articledb "github.com/zchelalo/comledge/apps/api/internal/db/sqlc/article"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"uuid"
)

type articleQueries interface {
	CreateArticle(context.Context, articledb.CreateArticleParams) error
	GetArticleByID(context.Context, uuid.UUID) (articledb.Article, error)
	GetArticleByIDForUpdate(context.Context, uuid.UUID) (articledb.Article, error)
	ListArticles(context.Context, articledb.ListArticlesParams) ([]articledb.Article, error)
	ListArticlesPrevious(context.Context, articledb.ListArticlesPreviousParams) ([]articledb.Article, error)
	UpdateArticle(context.Context, articledb.UpdateArticleParams) (int64, error)
}
type ArticleRepository struct{ q articleQueries }

func NewArticleRepository(db articledb.DBTX) *ArticleRepository {
	return &ArticleRepository{q: articledb.New(tx.NewContextDBTX(db))}
}

var _ ports.ArticleStore = (*ArticleRepository)(nil)

func (r *ArticleRepository) Create(c context.Context, a domain.Article) error {
	e := r.q.CreateArticle(c, articledb.CreateArticleParams{ID: a.ID().UUID(), Slug: a.Slug().String(), ArticleTypeID: a.ArticleTypeID().UUID(), ArticleLevelID: a.ArticleLevelID().UUID(), SectionID: sectionUUID(a.SectionID()), CreatedBy: a.CreatedBy().UUID(), OwnerID: a.OwnerID().UUID(), PublishedVersionID: versionUUID(a.PublishedVersionID()), DraftVersionID: versionUUID(a.DraftVersionID()), SortOrder: int32(a.SortOrder()), CreatedAt: ts(a.CreatedAt()), UpdatedAt: ts(a.UpdatedAt()), ArchivedAt: nts(a.ArchivedAt()), DeletedAt: nts(a.DeletedAt())})
	if e != nil {
		return pgerrors.Map("article.ArticleRepository.Create", e)
	}
	return nil
}
func sectionUUID(v *domain.SectionID) *uuid.UUID {
	if v == nil {
		return nil
	}
	x := v.UUID()
	return &x
}
func versionUUID(v *domain.VersionID) *uuid.UUID {
	if v == nil {
		return nil
	}
	x := v.UUID()
	return &x
}
func (r *ArticleRepository) ByID(c context.Context, id domain.ArticleID) (domain.Article, error) {
	v, e := r.q.GetArticleByID(c, id.UUID())
	if errors.Is(e, pgx.ErrNoRows) {
		return domain.Article{}, ports.ErrArticleNotFound
	}
	if e != nil {
		return domain.Article{}, pgerrors.Map("article.ArticleRepository.ByID", e)
	}
	x, e := articleFrom(v)
	if e != nil {
		return domain.Article{}, apperror.ErrMapping.At("article.ArticleRepository.ByID").Because(e)
	}
	return x, nil
}

func (r *ArticleRepository) ByIDForUpdate(c context.Context, id domain.ArticleID) (domain.Article, error) {
	v, err := r.q.GetArticleByIDForUpdate(c, id.UUID())
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Article{}, ports.ErrArticleNotFound
	}
	if err != nil {
		return domain.Article{}, pgerrors.Map("article.ArticleRepository.ByIDForUpdate", err)
	}
	article, err := articleFrom(v)
	if err != nil {
		return domain.Article{}, apperror.ErrMapping.At("article.ArticleRepository.ByIDForUpdate").Because(err)
	}
	return article, nil
}
func (r *ArticleRepository) List(c context.Context, q ports.ArticleListQuery) (ports.ArticleListResult, error) {
	if q.Limit <= 0 {
		return ports.ArticleListResult{}, apperror.ErrInvalidLimit
	}
	cur := q.Cursor
	var rows []articledb.Article
	var e error
	filters := articleFilters(q)
	if cur == "" {
		rows, e = r.q.ListArticles(c, filters)
	} else {
		ac, er := decodeArticleCursor(cur)
		if er != nil {
			return ports.ArticleListResult{}, er
		}
		if ac.Direction == "next" {
			id := ac.ID
			filters.CursorID = &id
			rows, e = r.q.ListArticles(c, filters)
		} else {
			id := ac.ID
			rows, e = r.q.ListArticlesPrevious(c, articledb.ListArticlesPreviousParams{SectionID: filters.SectionID, ArticleTypeID: filters.ArticleTypeID, ArticleLevelID: filters.ArticleLevelID, OwnerID: filters.OwnerID, CursorID: id, Search: filters.Search, LimitCount: filters.LimitCount})
		}
	}
	if e != nil {
		return ports.ArticleListResult{}, pgerrors.Map("article.ArticleRepository.List", e)
	}
	more := len(rows) > int(q.Limit)
	if more {
		rows = rows[:q.Limit]
	}
	prev, next := "", ""
	if cur != "" {
		ac, _ := decodeArticleCursor(cur)
		if ac.Direction == "next" && len(rows) > 0 {
			prev = encodeArticleCursor("previous", rows[0].ID)
		}
		if ac.Direction == "previous" && len(rows) > 0 {
			next = encodeArticleCursor("next", rows[len(rows)-1].ID)
		}
	}
	if more && len(rows) > 0 {
		if cur != "" {
			ac, _ := decodeArticleCursor(cur)
			if ac.Direction == "previous" {
				prev = encodeArticleCursor("previous", rows[0].ID)
			} else {
				next = encodeArticleCursor("next", rows[len(rows)-1].ID)
			}
		} else {
			next = encodeArticleCursor("next", rows[len(rows)-1].ID)
		}
	}
	out := make([]domain.Article, 0, len(rows))
	for _, v := range rows {
		x, er := articleFrom(v)
		if er != nil {
			return ports.ArticleListResult{}, apperror.ErrMapping.At("article.ArticleRepository.List").Because(er)
		}
		out = append(out, x)
	}
	return ports.ArticleListResult{Articles: out, NextCursor: next, PrevCursor: prev}, nil
}
func articleFilters(q ports.ArticleListQuery) articledb.ListArticlesParams {
	return articledb.ListArticlesParams{SectionID: sectionUUID(q.SectionID), ArticleTypeID: articleTypeUUID(q.ArticleTypeID), ArticleLevelID: articleLevelUUID(q.ArticleLevelID), OwnerID: userUUID(q.OwnerID), Search: searchText(q.Search), LimitCount: q.Limit + 1}
}
func articleTypeUUID(v *domain.ArticleTypeID) *uuid.UUID {
	if v == nil {
		return nil
	}
	x := v.UUID()
	return &x
}
func articleLevelUUID(v *domain.ArticleLevelID) *uuid.UUID {
	if v == nil {
		return nil
	}
	x := v.UUID()
	return &x
}
func userUUID(v *domain.UserID) *uuid.UUID {
	if v == nil {
		return nil
	}
	x := v.UUID()
	return &x
}
func (r *ArticleRepository) Update(c context.Context, a domain.Article) error {
	affected, e := r.q.UpdateArticle(c, articledb.UpdateArticleParams{ID: a.ID().UUID(), Slug: a.Slug().String(), ArticleTypeID: a.ArticleTypeID().UUID(), ArticleLevelID: a.ArticleLevelID().UUID(), SectionID: sectionUUID(a.SectionID()), OwnerID: a.OwnerID().UUID(), PublishedVersionID: versionUUID(a.PublishedVersionID()), DraftVersionID: versionUUID(a.DraftVersionID()), SortOrder: int32(a.SortOrder()), UpdatedAt: ts(a.UpdatedAt()), ArchivedAt: nts(a.ArchivedAt()), DeletedAt: nts(a.DeletedAt())})
	if e != nil {
		return pgerrors.Map("article.ArticleRepository.Update", e)
	}
	if affected == 0 {
		return ports.ErrArticleNotFound
	}
	return nil
}
