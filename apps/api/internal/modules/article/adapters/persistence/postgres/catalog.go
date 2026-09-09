package postgres

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/zchelalo/comledge/apps/api/internal/db/pgerrors"
	articledb "github.com/zchelalo/comledge/apps/api/internal/db/sqlc/article"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"github.com/zchelalo/comledge/apps/api/pkg/pagination"
	"uuid"
)

type catalogQueries interface {
	GetArticleTypeByID(context.Context, uuid.UUID) (articledb.ArticleType, error)
	GetArticleLevelByID(context.Context, uuid.UUID) (articledb.ArticleLevel, error)
	ListArticleTypes(context.Context, articledb.ListArticleTypesParams) ([]articledb.ArticleType, error)
	ListArticleLevels(context.Context, articledb.ListArticleLevelsParams) ([]articledb.ArticleLevel, error)
}
type CatalogRepository struct{ q catalogQueries }

func NewCatalogRepository(db articledb.DBTX) *CatalogRepository {
	return &CatalogRepository{q: articledb.New(db)}
}

var _ ports.CatalogStore = (*CatalogRepository)(nil)

func (r *CatalogRepository) ArticleTypeByID(c context.Context, id domain.ArticleTypeID) (domain.ArticleType, error) {
	v, e := r.q.GetArticleTypeByID(c, id.UUID())
	if errors.Is(e, pgx.ErrNoRows) {
		return domain.ArticleType{}, ports.ErrArticleTypeNotFound
	}
	if e != nil {
		return domain.ArticleType{}, pgerrors.Map("article.CatalogRepository.ArticleTypeByID", e)
	}
	x, e := typeFrom(v)
	if e != nil {
		return domain.ArticleType{}, apperror.ErrMapping.At("article.CatalogRepository.ArticleTypeByID").Because(e)
	}
	return x, nil
}
func (r *CatalogRepository) ArticleLevelByID(c context.Context, id domain.ArticleLevelID) (domain.ArticleLevel, error) {
	v, e := r.q.GetArticleLevelByID(c, id.UUID())
	if errors.Is(e, pgx.ErrNoRows) {
		return domain.ArticleLevel{}, ports.ErrArticleLevelNotFound
	}
	if e != nil {
		return domain.ArticleLevel{}, pgerrors.Map("article.CatalogRepository.ArticleLevelByID", e)
	}
	x, e := levelFrom(v)
	if e != nil {
		return domain.ArticleLevel{}, apperror.ErrMapping.At("article.CatalogRepository.ArticleLevelByID").Because(e)
	}
	return x, nil
}
func (r *CatalogRepository) ListArticleTypes(c context.Context, s, cur string, l int32) ([]domain.ArticleType, string, error) {
	if l <= 0 {
		return nil, "", apperror.ErrInvalidLimit
	}
	var id *uuid.UUID
	if cur != "" {
		v, e := pagination.DecodeCursor(cur)
		if e != nil {
			return nil, "", e
		}
		id = &v
	}
	v, e := r.q.ListArticleTypes(c, articledb.ListArticleTypesParams{CursorID: id, Search: searchText(s), LimitCount: l + 1})
	if e != nil {
		return nil, "", e
	}
	n := ""
	if len(v) > int(l) {
		v = v[:l]
		n = pagination.EncodeCursor(v[len(v)-1].ID)
	}
	o := make([]domain.ArticleType, 0, len(v))
	for _, a := range v {
		x, e := typeFrom(a)
		if e != nil {
			return nil, "", e
		}
		o = append(o, x)
	}
	return o, n, nil
}
func (r *CatalogRepository) ListArticleLevels(c context.Context, cur string, l int32) ([]domain.ArticleLevel, string, error) {
	if l <= 0 {
		return nil, "", apperror.ErrInvalidLimit
	}
	var id *uuid.UUID
	if cur != "" {
		v, e := pagination.DecodeCursor(cur)
		if e != nil {
			return nil, "", e
		}
		id = &v
	}
	v, e := r.q.ListArticleLevels(c, articledb.ListArticleLevelsParams{CursorID: id, LimitCount: l + 1})
	if e != nil {
		return nil, "", e
	}
	n := ""
	if len(v) > int(l) {
		v = v[:l]
		n = pagination.EncodeCursor(v[len(v)-1].ID)
	}
	o := make([]domain.ArticleLevel, 0, len(v))
	for _, a := range v {
		x, e := levelFrom(a)
		if e != nil {
			return nil, "", e
		}
		o = append(o, x)
	}
	return o, n, nil
}
