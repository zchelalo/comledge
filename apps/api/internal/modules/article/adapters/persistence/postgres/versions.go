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
	txpostgres "github.com/zchelalo/comledge/apps/api/internal/shared/tx/postgres"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"github.com/zchelalo/comledge/apps/api/pkg/pagination"
)

type versionQueries interface {
	CreateVersion(context.Context, articledb.CreateVersionParams) error
	GetVersionByID(context.Context, uuid.UUID) (articledb.ArticleVersion, error)
	GetVersionByIDForUpdate(context.Context, uuid.UUID) (articledb.ArticleVersion, error)
	ListVersionsByArticle(context.Context, articledb.ListVersionsByArticleParams) ([]articledb.ArticleVersion, error)
	NextVersionNumber(context.Context, uuid.UUID) (int32, error)
	UpdateVersion(context.Context, articledb.UpdateVersionParams) (int64, error)
	VersionReferencesFile(context.Context, articledb.VersionReferencesFileParams) (bool, error)
}

type VersionRepository struct{ q versionQueries }

func NewVersionRepository(db articledb.DBTX) *VersionRepository {
	return &VersionRepository{q: articledb.New(txpostgres.NewContextDBTX(db))}
}

var _ ports.VersionStore = (*VersionRepository)(nil)

var _ ports.VersionReferenceStore = (*VersionRepository)(nil)

func (r *VersionRepository) Create(c context.Context, v domain.Version) error {
	e := r.q.CreateVersion(
		c,
		articledb.CreateVersionParams{
			ID:            v.ID().UUID(),
			ArticleID:     v.ArticleID().UUID(),
			VersionNumber: int32(v.Number()),
			Title:         v.Title().String(),
			ContentJson:   v.ContentJSON(),
			ContentText:   v.ContentText(),
			Status:        v.Status(),
			CreatedBy:     v.CreatedBy().UUID(),
			LastUpdatedBy: v.LastUpdatedBy().UUID(),
			Revision:      v.Revision(),
			CreatedAt:     ts(v.CreatedAt()),
			UpdatedAt:     ts(v.UpdatedAt()),
			PublishedAt:   nts(v.PublishedAt()),
			ArchivedAt:    nts(v.ArchivedAt()),
		},
	)
	if e != nil {
		return pgerrors.Map("article.VersionRepository.Create", e)
	}
	return nil
}

func (r *VersionRepository) ByID(c context.Context, id domain.VersionID) (domain.Version, error) {
	v, e := r.q.GetVersionByID(c, id.UUID())
	if errors.Is(e, pgx.ErrNoRows) {
		return domain.Version{}, ports.ErrVersionNotFound
	}
	if e != nil {
		return domain.Version{}, pgerrors.Map("article.VersionRepository.ByID", e)
	}
	x, e := versionFrom(v)
	if e != nil {
		return domain.Version{}, apperror.ErrMapping.At("article.VersionRepository.ByID").Because(e)
	}
	return x, nil
}

func (r *VersionRepository) ByIDForUpdate(c context.Context, id domain.VersionID) (domain.Version, error) {
	v, e := r.q.GetVersionByIDForUpdate(c, id.UUID())
	if errors.Is(e, pgx.ErrNoRows) {
		return domain.Version{}, ports.ErrVersionNotFound
	}
	if e != nil {
		return domain.Version{}, pgerrors.Map("article.VersionRepository.ByIDForUpdate", e)
	}
	x, e := versionFrom(v)
	if e != nil {
		return domain.Version{}, apperror.ErrMapping.At("article.VersionRepository.ByIDForUpdate").Because(e)
	}
	return x, nil
}

func (r *VersionRepository) ListByArticle(
	c context.Context,
	id domain.ArticleID,
	search, cursor string,
	limit int32,
) ([]domain.Version, string, error) {
	if limit <= 0 {
		return nil, "", apperror.ErrInvalidLimit
	}
	var cur *uuid.UUID
	if cursor != "" {
		v, e := pagination.DecodeCursor(cursor)
		if e != nil {
			return nil, "", apperror.ErrInvalidCursor.Because(e)
		}
		cur = &v
	}
	v, e := r.q.ListVersionsByArticle(
		c,
		articledb.ListVersionsByArticleParams{
			ArticleID:  id.UUID(),
			CursorID:   cur,
			Search:     searchText(search),
			LimitCount: limit + 1,
		},
	)
	if e != nil {
		return nil, "", pgerrors.Map("article.VersionRepository.ListByArticle", e)
	}
	next := ""
	if len(v) > int(limit) {
		v = v[:limit]
		next = pagination.EncodeCursor(v[len(v)-1].ID)
	}
	out := make([]domain.Version, 0, len(v))
	for _, row := range v {
		x, e := versionFrom(row)
		if e != nil {
			return nil, "", apperror.ErrMapping.At("article.VersionRepository.ListByArticle").Because(e)
		}
		out = append(out, x)
	}
	return out, next, nil
}

func (r *VersionRepository) NextVersionNumber(c context.Context, id domain.ArticleID) (int, error) {
	number, err := r.q.NextVersionNumber(c, id.UUID())
	if err != nil {
		return 0, pgerrors.Map("article.VersionRepository.NextVersionNumber", err)
	}
	return int(number), nil
}

func (r *VersionRepository) Update(c context.Context, v domain.Version) error {
	affected, e := r.q.UpdateVersion(
		c,
		articledb.UpdateVersionParams{
			ID:            v.ID().UUID(),
			Title:         v.Title().String(),
			ContentJson:   v.ContentJSON(),
			ContentText:   v.ContentText(),
			Status:        v.Status(),
			LastUpdatedBy: v.LastUpdatedBy().UUID(),
			UpdatedAt:     ts(v.UpdatedAt()),
			PublishedAt:   nts(v.PublishedAt()),
			ArchivedAt:    nts(v.ArchivedAt()),
			Revision:      v.Revision(),
		},
	)
	if e != nil {
		return pgerrors.Map("article.VersionRepository.Update", e)
	}
	if affected == 0 {
		return ports.ErrVersionNotFound
	}
	return nil
}

func (r *VersionRepository) ReferencesFile(
	c context.Context,
	articleID domain.ArticleID,
	fileID domain.ArticleFileID,
) (bool, error) {
	referenced, e := r.q.VersionReferencesFile(
		c,
		articledb.VersionReferencesFileParams{
			ArticleID: articleID.UUID(),
			FileUuid:  fileID.UUID().String(),
		},
	)
	if e != nil {
		return false, pgerrors.Map("article.VersionRepository.ReferencesFile", e)
	}
	return referenced, nil
}
