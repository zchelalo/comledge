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

type linkQueries interface {
	CreateVersionLink(context.Context, articledb.CreateVersionLinkParams) error
	ListLinksByVersion(context.Context, articledb.ListLinksByVersionParams) ([]articledb.ArticleVersionLink, error)
}

type LinkRepository struct{ q linkQueries }

func NewLinkRepository(db articledb.DBTX) *LinkRepository {
	return &LinkRepository{q: articledb.New(txpostgres.NewContextDBTX(db))}
}

var _ ports.LinkStore = (*LinkRepository)(nil)

func (r *LinkRepository) Create(c context.Context, l domain.VersionLink) error {
	e := r.q.CreateVersionLink(
		c,
		articledb.CreateVersionLinkParams{
			SourceVersionID: l.SourceVersionID().UUID(),
			TargetArticleID: l.TargetArticleID().UUID(),
			CreatedAt:       ts(l.CreatedAt()),
		},
	)
	if e != nil {
		return pgerrors.Map("article.LinkRepository.Create", e)
	}
	return nil
}

func (r *LinkRepository) ListByVersion(
	c context.Context,
	id domain.VersionID,
	cur string,
	l int32,
) ([]domain.VersionLink, string, error) {
	if l <= 0 {
		return nil, "", apperror.ErrInvalidLimit
	}
	var x *uuid.UUID
	if cur != "" {
		v, e := pagination.DecodeCursor(cur)
		if e != nil {
			return nil, "", apperror.ErrInvalidCursor.Because(e)
		}
		x = &v
	}
	v, e := r.q.ListLinksByVersion(
		c,
		articledb.ListLinksByVersionParams{SourceVersionID: id.UUID(), CursorArticleID: x, LimitCount: l + 1},
	)
	if e != nil {
		return nil, "", pgerrors.Map("article.LinkRepository.ListByVersion", e)
	}
	n := ""
	if len(v) > int(l) {
		v = v[:l]
		n = pagination.EncodeCursor(v[len(v)-1].TargetArticleID)
	}
	o := make([]domain.VersionLink, 0, len(v))
	for _, a := range v {
		si, e := domain.NewVersionID(a.SourceVersionID)
		if e != nil {
			return nil, "", apperror.ErrMapping.At("article.LinkRepository.ListByVersion.source").Because(e)
		}
		ai, e := domain.NewArticleID(a.TargetArticleID)
		if e != nil {
			return nil, "", apperror.ErrMapping.At("article.LinkRepository.ListByVersion.target").Because(e)
		}
		if !a.CreatedAt.Valid {
			return nil, "", apperror.ErrMapping.At("article.LinkRepository.ListByVersion.created_at")
		}
		o = append(o, domain.NewVersionLink(si, ai, a.CreatedAt.Time))
	}
	return o, n, nil
}
