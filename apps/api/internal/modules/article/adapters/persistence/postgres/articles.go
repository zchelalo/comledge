package postgres

import (
	"context"
	"errors"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/zchelalo/comledge/apps/api/internal/db/pgerrors"
	articledb "github.com/zchelalo/comledge/apps/api/internal/db/sqlc/article"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	txpostgres "github.com/zchelalo/comledge/apps/api/internal/shared/tx/postgres"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
)

type articleQueries interface {
	CreateArticle(context.Context, articledb.CreateArticleParams) error
	GetArticleByID(context.Context, uuid.UUID) (articledb.Article, error)
	GetArticleBySlug(context.Context, string) (articledb.Article, error)
	GetArticleByIDForUpdate(context.Context, uuid.UUID) (articledb.Article, error)
	ListArticles(context.Context, articledb.ListArticlesParams) ([]articledb.ListArticlesRow, error)
	ListArticlesPrevious(
		context.Context,
		articledb.ListArticlesPreviousParams,
	) ([]articledb.ListArticlesPreviousRow, error)
	UpdateArticle(context.Context, articledb.UpdateArticleParams) (int64, error)
}

type ArticleRepository struct{ q articleQueries }

type articleListRow struct {
	article      articledb.Article
	articleType  articledb.ArticleType
	articleLevel articledb.ArticleLevel
	section      *articledb.Section
	title        string
}

func NewArticleRepository(db articledb.DBTX) *ArticleRepository {
	return &ArticleRepository{q: articledb.New(txpostgres.NewContextDBTX(db))}
}

var _ ports.ArticleStore = (*ArticleRepository)(nil)

func (r *ArticleRepository) Create(c context.Context, a domain.Article) error {
	e := r.q.CreateArticle(
		c,
		articledb.CreateArticleParams{
			ID:                 a.ID().UUID(),
			Slug:               a.Slug().String(),
			ArticleTypeID:      a.ArticleTypeID().UUID(),
			ArticleLevelID:     a.ArticleLevelID().UUID(),
			SectionID:          sectionUUID(a.SectionID()),
			CreatedBy:          a.CreatedBy().UUID(),
			OwnerID:            a.OwnerID().UUID(),
			PublishedVersionID: versionUUID(a.PublishedVersionID()),
			DraftVersionID:     versionUUID(a.DraftVersionID()),
			SortOrder:          int32(a.SortOrder()),
			CreatedAt:          ts(a.CreatedAt()),
			UpdatedAt:          ts(a.UpdatedAt()),
			ArchivedAt:         nts(a.ArchivedAt()),
			DeletedAt:          nts(a.DeletedAt()),
		},
	)
	if e != nil {
		return mapArticleWriteError("article.ArticleRepository.Create", e)
	}
	return nil
}

// The slug namespace is shared by current and historical slugs, so both tables
// report a taken slug the same way. Keeping the cause preserves the driver
// detail for logs while the port exposes the typed conflict.
func mapArticleWriteError(operation string, err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) &&
		pgErr.Code == "23505" &&
		(pgErr.ConstraintName == "article_slug_routes_pkey" ||
			pgErr.ConstraintName == "articles_slug_active_idx") {
		return ports.ErrSlugTaken.At(operation).Because(err)
	}
	return pgerrors.Map(operation, err)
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

func (r *ArticleRepository) BySlug(c context.Context, slug domain.Slug) (domain.Article, error) {
	v, err := r.q.GetArticleBySlug(c, slug.String())
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Article{}, ports.ErrArticleNotFound
	}
	if err != nil {
		return domain.Article{}, pgerrors.Map("article.ArticleRepository.BySlug", err)
	}
	article, err := articleFrom(v)
	if err != nil {
		return domain.Article{}, apperror.ErrMapping.At("article.ArticleRepository.BySlug").Because(err)
	}
	return article, nil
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

func articleTypeUUIDs(values []domain.ArticleTypeID) []uuid.UUID {
	result := make([]uuid.UUID, 0, len(values))
	for _, value := range values {
		result = append(result, value.UUID())
	}
	return result
}

func articleLevelUUIDs(values []domain.ArticleLevelID) []uuid.UUID {
	result := make([]uuid.UUID, 0, len(values))
	for _, value := range values {
		result = append(result, value.UUID())
	}
	return result
}

func userUUID(v *domain.UserID) *uuid.UUID {
	if v == nil {
		return nil
	}
	x := v.UUID()
	return &x
}

func (r *ArticleRepository) Update(c context.Context, a domain.Article) error {
	affected, e := r.q.UpdateArticle(
		c,
		articledb.UpdateArticleParams{
			ID:                 a.ID().UUID(),
			Slug:               a.Slug().String(),
			ArticleTypeID:      a.ArticleTypeID().UUID(),
			ArticleLevelID:     a.ArticleLevelID().UUID(),
			SectionID:          sectionUUID(a.SectionID()),
			OwnerID:            a.OwnerID().UUID(),
			PublishedVersionID: versionUUID(a.PublishedVersionID()),
			DraftVersionID:     versionUUID(a.DraftVersionID()),
			SortOrder:          int32(a.SortOrder()),
			MetadataRevision:   int32(a.MetadataRevision()),
			UpdatedAt:          ts(a.UpdatedAt()),
			ArchivedAt:         nts(a.ArchivedAt()),
			DeletedAt:          nts(a.DeletedAt()),
		},
	)
	if e != nil {
		return mapArticleWriteError("article.ArticleRepository.Update", e)
	}
	if affected == 0 {
		return ports.ErrArticleNotFound
	}
	return nil
}
