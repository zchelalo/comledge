package postgres

import (
	"context"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/db/pgerrors"
	articledb "github.com/zchelalo/comledge/apps/api/internal/db/sqlc/article"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	txpostgres "github.com/zchelalo/comledge/apps/api/internal/shared/tx/postgres"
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
	return &CatalogRepository{q: articledb.New(txpostgres.NewContextDBTX(db))}
}

var _ ports.CatalogStore = (*CatalogRepository)(nil)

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
