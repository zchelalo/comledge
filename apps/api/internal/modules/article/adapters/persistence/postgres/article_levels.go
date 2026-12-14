package postgres

import (
	"context"
	"errors"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/zchelalo/comledge/apps/api/internal/db/pgerrors"
	articledb "github.com/zchelalo/comledge/apps/api/internal/db/sqlc/article"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"github.com/zchelalo/comledge/apps/api/pkg/pagination"
)

func (r *CatalogRepository) CreateArticleLevel(c context.Context, value domain.ArticleLevel) error {
	err := r.q.CreateArticleLevel(
		c,
		articledb.CreateArticleLevelParams{
			ID:          value.ID().UUID(),
			Key:         value.Key(),
			Name:        value.Name(),
			Description: text(value.Description()),
			SortOrder:   int32(value.SortOrder()),
			CreatedAt:   ts(value.CreatedAt()),
			UpdatedAt:   ts(value.UpdatedAt()),
			DeletedAt:   nts(value.DeletedAt()),
		},
	)
	if err != nil {
		return pgerrors.Map("article.CatalogRepository.CreateArticleLevel", err)
	}
	return nil
}

func (r *CatalogRepository) ArticleLevelByIDForUpdate(
	c context.Context,
	id domain.ArticleLevelID,
) (domain.ArticleLevel, error) {
	v, e := r.q.GetArticleLevelByIDForUpdate(c, id.UUID())
	if errors.Is(e, pgx.ErrNoRows) {
		return domain.ArticleLevel{}, ports.ErrArticleLevelNotFound
	}
	if e != nil {
		return domain.ArticleLevel{}, pgerrors.Map("article.CatalogRepository.ArticleLevelByIDForUpdate", e)
	}
	x, e := levelFrom(v)
	if e != nil {
		return domain.ArticleLevel{}, apperror.ErrMapping.At("article.CatalogRepository.ArticleLevelByIDForUpdate").
			Because(e)
	}
	return x, nil
}

func (r *CatalogRepository) UpdateArticleLevel(c context.Context, value domain.ArticleLevel) error {
	affected, e := r.q.UpdateArticleLevel(
		c,
		articledb.UpdateArticleLevelParams{
			ID:          value.ID().UUID(),
			Key:         value.Key(),
			Name:        value.Name(),
			Description: text(value.Description()),
			SortOrder:   int32(value.SortOrder()),
			UpdatedAt:   ts(value.UpdatedAt()),
			DeletedAt:   nts(value.DeletedAt()),
		},
	)
	if e != nil {
		return pgerrors.Map("article.CatalogRepository.UpdateArticleLevel", e)
	}
	if affected == 0 {
		return ports.ErrArticleLevelNotFound
	}
	return nil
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

func (r *CatalogRepository) ArticleLevelByKey(c context.Context, key string) (domain.ArticleLevel, error) {
	v, e := r.q.GetArticleLevelByKey(c, key)
	if errors.Is(e, pgx.ErrNoRows) {
		return domain.ArticleLevel{}, ports.ErrArticleLevelNotFound
	}
	if e != nil {
		return domain.ArticleLevel{}, pgerrors.Map("article.CatalogRepository.ArticleLevelByKey", e)
	}
	x, e := levelFrom(v)
	if e != nil {
		return domain.ArticleLevel{}, apperror.ErrMapping.At("article.CatalogRepository.ArticleLevelByKey").Because(e)
	}
	return x, nil
}

func (r *CatalogRepository) ListArticleLevels(
	c context.Context,
	s string,
	cur string,
	l int32,
) ([]domain.ArticleLevel, string, string, error) {
	return r.listArticleLevels(c, nil, s, cur, l)
}

func (r *CatalogRepository) ListArticleLevelsByIDs(
	c context.Context,
	ids []domain.ArticleLevelID,
	s, cur string,
	l int32,
) ([]domain.ArticleLevel, string, string, error) {
	raw := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		raw = append(raw, id.UUID())
	}
	return r.listArticleLevels(c, raw, s, cur, l)
}

func (r *CatalogRepository) listArticleLevels(
	c context.Context,
	ids []uuid.UUID,
	s string,
	cur string,
	l int32,
) ([]domain.ArticleLevel, string, string, error) {
	if l <= 0 {
		return nil, "", "", apperror.ErrInvalidLimit
	}
	direction := ""
	var cursorID uuid.UUID
	if cur != "" {
		var e error
		direction, cursorID, e = pagination.DecodeDirected(cur)
		if e != nil {
			return nil, "", "", e
		}
	}
	var v []articledb.ArticleLevel
	var e error
	if direction == pagination.DirectionPrevious {
		v, e = r.q.ListArticleLevelsPrevious(
			c,
			articledb.ListArticleLevelsPreviousParams{
				CursorID:   cursorID,
				Ids:        ids,
				Search:     searchText(s),
				LimitCount: l + 1,
			},
		)
	} else {
		var id *uuid.UUID
		if direction == pagination.DirectionNext {
			id = &cursorID
		}
		v, e = r.q.ListArticleLevels(
			c,
			articledb.ListArticleLevelsParams{
				CursorID:   id,
				Ids:        ids,
				Search:     searchText(s),
				LimitCount: l + 1,
			},
		)
	}
	if e != nil {
		return nil, "", "", pgerrors.Map("article.CatalogRepository.ListArticleLevels", e)
	}
	more := len(v) > int(l)
	if more {
		v = v[:l]
	}
	if direction == pagination.DirectionPrevious {
		reverseArticleLevels(v)
	}
	next, prev := catalogCursors(levelIDs(v), direction, more)
	o := make([]domain.ArticleLevel, 0, len(v))
	for _, a := range v {
		x, e := levelFrom(a)
		if e != nil {
			return nil, "", "", apperror.ErrMapping.At("article.CatalogRepository.ListArticleLevels").Because(e)
		}
		o = append(o, x)
	}
	return o, next, prev, nil
}

func reverseArticleLevels(values []articledb.ArticleLevel) {
	for left, right := 0, len(values)-1; left < right; left, right = left+1, right-1 {
		values[left], values[right] = values[right], values[left]
	}
}

func levelIDs(values []articledb.ArticleLevel) []uuid.UUID {
	ids := make([]uuid.UUID, len(values))
	for index, value := range values {
		ids[index] = value.ID
	}
	return ids
}
