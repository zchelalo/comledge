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

func (r *CatalogRepository) CreateArticleType(c context.Context, value domain.ArticleType) error {
	err := r.q.CreateArticleType(
		c,
		articledb.CreateArticleTypeParams{
			ID:                        value.ID().UUID(),
			Key:                       value.Key(),
			Name:                      value.Name(),
			Description:               text(value.Description()),
			OwnerCanEdit:              value.OwnerCanEdit(),
			OwnerCanManagePermissions: value.OwnerCanManagePermissions(),
			RequiresPublication:       value.RequiresPublication(),
			CreatedAt:                 ts(value.CreatedAt()),
			UpdatedAt:                 ts(value.UpdatedAt()),
			DeletedAt:                 nts(value.DeletedAt()),
		},
	)
	if err != nil {
		return pgerrors.Map("article.CatalogRepository.CreateArticleType", err)
	}
	return nil
}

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

func (r *CatalogRepository) ArticleTypeByKey(c context.Context, key string) (domain.ArticleType, error) {
	v, e := r.q.GetArticleTypeByKey(c, key)
	if errors.Is(e, pgx.ErrNoRows) {
		return domain.ArticleType{}, ports.ErrArticleTypeNotFound
	}
	if e != nil {
		return domain.ArticleType{}, pgerrors.Map("article.CatalogRepository.ArticleTypeByKey", e)
	}
	x, e := typeFrom(v)
	if e != nil {
		return domain.ArticleType{}, apperror.ErrMapping.At("article.CatalogRepository.ArticleTypeByKey").Because(e)
	}
	return x, nil
}

func (r *CatalogRepository) ArticleTypeByIDForUpdate(
	c context.Context,
	id domain.ArticleTypeID,
) (domain.ArticleType, error) {
	v, e := r.q.GetArticleTypeByIDForUpdate(c, id.UUID())
	if errors.Is(e, pgx.ErrNoRows) {
		return domain.ArticleType{}, ports.ErrArticleTypeNotFound
	}
	if e != nil {
		return domain.ArticleType{}, pgerrors.Map("article.CatalogRepository.ArticleTypeByIDForUpdate", e)
	}
	x, e := typeFrom(v)
	if e != nil {
		return domain.ArticleType{}, apperror.ErrMapping.At("article.CatalogRepository.ArticleTypeByIDForUpdate").
			Because(e)
	}
	return x, nil
}

func (r *CatalogRepository) UpdateArticleType(c context.Context, value domain.ArticleType) error {
	affected, e := r.q.UpdateArticleType(
		c,
		articledb.UpdateArticleTypeParams{
			ID:                        value.ID().UUID(),
			Key:                       value.Key(),
			Name:                      value.Name(),
			Description:               text(value.Description()),
			OwnerCanEdit:              value.OwnerCanEdit(),
			OwnerCanManagePermissions: value.OwnerCanManagePermissions(),
			RequiresPublication:       value.RequiresPublication(),
			UpdatedAt:                 ts(value.UpdatedAt()),
			DeletedAt:                 nts(value.DeletedAt()),
		},
	)
	if e != nil {
		return pgerrors.Map("article.CatalogRepository.UpdateArticleType", e)
	}
	if affected == 0 {
		return ports.ErrArticleTypeNotFound
	}
	return nil
}

func (r *CatalogRepository) ListArticleTypes(
	c context.Context,
	s, cur string,
	l int32,
) ([]domain.ArticleType, string, string, error) {
	return r.listArticleTypes(c, nil, s, cur, l)
}

func (r *CatalogRepository) ListArticleTypesByIDs(
	c context.Context,
	ids []domain.ArticleTypeID,
	s, cur string,
	l int32,
) ([]domain.ArticleType, string, string, error) {
	raw := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		raw = append(raw, id.UUID())
	}
	return r.listArticleTypes(c, raw, s, cur, l)
}

func (r *CatalogRepository) listArticleTypes(
	c context.Context,
	ids []uuid.UUID,
	s, cur string,
	l int32,
) ([]domain.ArticleType, string, string, error) {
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
	var v []articledb.ArticleType
	var e error
	if direction == pagination.DirectionPrevious {
		v, e = r.q.ListArticleTypesPrevious(
			c,
			articledb.ListArticleTypesPreviousParams{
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
		v, e = r.q.ListArticleTypes(
			c,
			articledb.ListArticleTypesParams{
				CursorID:   id,
				Ids:        ids,
				Search:     searchText(s),
				LimitCount: l + 1,
			},
		)
	}
	if e != nil {
		return nil, "", "", pgerrors.Map("article.CatalogRepository.ListArticleTypes", e)
	}
	more := len(v) > int(l)
	if more {
		v = v[:l]
	}
	if direction == pagination.DirectionPrevious {
		reverseArticleTypes(v)
	}
	next, prev := catalogCursors(typeIDs(v), direction, more)
	o := make([]domain.ArticleType, 0, len(v))
	for _, a := range v {
		x, e := typeFrom(a)
		if e != nil {
			return nil, "", "", apperror.ErrMapping.At("article.CatalogRepository.ListArticleTypes").Because(e)
		}
		o = append(o, x)
	}
	return o, next, prev, nil
}

func reverseArticleTypes(values []articledb.ArticleType) {
	for left, right := 0, len(values)-1; left < right; left, right = left+1, right-1 {
		values[left], values[right] = values[right], values[left]
	}
}

func typeIDs(values []articledb.ArticleType) []uuid.UUID {
	ids := make([]uuid.UUID, len(values))
	for index, value := range values {
		ids[index] = value.ID
	}
	return ids
}
