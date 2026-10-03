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
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"github.com/zchelalo/comledge/apps/api/pkg/pagination"
)

type catalogQueries interface {
	CreateArticleType(context.Context, articledb.CreateArticleTypeParams) error
	GetArticleTypeByID(context.Context, uuid.UUID) (articledb.ArticleType, error)
	GetArticleTypeByKey(context.Context, string) (articledb.ArticleType, error)
	GetArticleTypeByIDForUpdate(context.Context, uuid.UUID) (articledb.ArticleType, error)
	UpdateArticleType(context.Context, articledb.UpdateArticleTypeParams) (int64, error)
	CreateArticleLevel(context.Context, articledb.CreateArticleLevelParams) error
	GetArticleLevelByID(context.Context, uuid.UUID) (articledb.ArticleLevel, error)
	GetArticleLevelByKey(context.Context, string) (articledb.ArticleLevel, error)
	GetArticleLevelByIDForUpdate(context.Context, uuid.UUID) (articledb.ArticleLevel, error)
	UpdateArticleLevel(context.Context, articledb.UpdateArticleLevelParams) (int64, error)
	ListArticleTypes(context.Context, articledb.ListArticleTypesParams) ([]articledb.ArticleType, error)
	ListArticleTypesPrevious(context.Context, articledb.ListArticleTypesPreviousParams) ([]articledb.ArticleType, error)
	ListArticleLevels(context.Context, articledb.ListArticleLevelsParams) ([]articledb.ArticleLevel, error)
	ListArticleLevelsPrevious(context.Context, articledb.ListArticleLevelsPreviousParams) ([]articledb.ArticleLevel, error)
	ActiveArticleTypeIDs(context.Context) ([]uuid.UUID, error)
	ActiveArticleLevelIDs(context.Context) ([]uuid.UUID, error)
}

type CatalogRepository struct{ q catalogQueries }

func NewCatalogRepository(db articledb.DBTX) *CatalogRepository {
	return &CatalogRepository{q: articledb.New(tx.NewContextDBTX(db))}
}

var _ ports.CatalogStore = (*CatalogRepository)(nil)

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

func (r *CatalogRepository) ActiveArticleTypeIDs(c context.Context) ([]domain.ArticleTypeID, error) {
	rows, e := r.q.ActiveArticleTypeIDs(c)
	if e != nil {
		return nil, pgerrors.Map("article.CatalogRepository.ActiveArticleTypeIDs", e)
	}
	ids := make([]domain.ArticleTypeID, 0, len(rows))
	for _, row := range rows {
		id, e := domain.NewArticleTypeID(row)
		if e != nil {
			return nil, apperror.ErrMapping.At("article.CatalogRepository.ActiveArticleTypeIDs").Because(e)
		}
		ids = append(ids, id)
	}
	return ids, nil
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

func (r *CatalogRepository) ActiveArticleLevelIDs(c context.Context) ([]domain.ArticleLevelID, error) {
	rows, e := r.q.ActiveArticleLevelIDs(c)
	if e != nil {
		return nil, pgerrors.Map("article.CatalogRepository.ActiveArticleLevelIDs", e)
	}
	ids := make([]domain.ArticleLevelID, 0, len(rows))
	for _, row := range rows {
		id, e := domain.NewArticleLevelID(row)
		if e != nil {
			return nil, apperror.ErrMapping.At("article.CatalogRepository.ActiveArticleLevelIDs").Because(e)
		}
		ids = append(ids, id)
	}
	return ids, nil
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

func catalogCursors(ids []uuid.UUID, direction string, more bool) (string, string) {
	if len(ids) == 0 {
		return "", ""
	}
	next, prev := "", ""
	if direction == pagination.DirectionNext {
		prev = pagination.EncodeDirected(pagination.DirectionPrevious, ids[0])
		if more {
			next = pagination.EncodeDirected(pagination.DirectionNext, ids[len(ids)-1])
		}
	} else if direction == pagination.DirectionPrevious {
		next = pagination.EncodeDirected(pagination.DirectionNext, ids[len(ids)-1])
		if more {
			prev = pagination.EncodeDirected(pagination.DirectionPrevious, ids[0])
		}
	} else if more {
		next = pagination.EncodeDirected(pagination.DirectionNext, ids[len(ids)-1])
	}
	return next, prev
}

func reverseArticleTypes(values []articledb.ArticleType) {
	for left, right := 0, len(values)-1; left < right; left, right = left+1, right-1 {
		values[left], values[right] = values[right], values[left]
	}
}

func reverseArticleLevels(values []articledb.ArticleLevel) {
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

func levelIDs(values []articledb.ArticleLevel) []uuid.UUID {
	ids := make([]uuid.UUID, len(values))
	for index, value := range values {
		ids[index] = value.ID
	}
	return ids
}
