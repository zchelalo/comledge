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

type externalLinkQueries interface {
	CreateArticleExternalLink(context.Context, articledb.CreateArticleExternalLinkParams) error
	GetArticleExternalLinkByIDForUpdate(
		context.Context,
		uuid.UUID,
	) (articledb.ArticleExternalLink, error)
	ListArticleExternalLinks(
		context.Context,
		articledb.ListArticleExternalLinksParams,
	) ([]articledb.ArticleExternalLink, error)
	UpdateArticleExternalLink(
		context.Context,
		articledb.UpdateArticleExternalLinkParams,
	) (int64, error)
}

type ExternalLinkRepository struct{ q externalLinkQueries }

func NewExternalLinkRepository(db articledb.DBTX) *ExternalLinkRepository {
	return &ExternalLinkRepository{q: articledb.New(txpostgres.NewContextDBTX(db))}
}

var _ ports.ExternalLinkStore = (*ExternalLinkRepository)(nil)

func (repository *ExternalLinkRepository) Create(
	ctx context.Context,
	link domain.ArticleExternalLink,
) error {
	err := repository.q.CreateArticleExternalLink(
		ctx,
		articledb.CreateArticleExternalLinkParams{
			ID:        link.ID().UUID(),
			ArticleID: link.ArticleID().UUID(),
			Label:     link.Label(),
			Url:       link.URL(),
			CreatedBy: link.CreatedBy().UUID(),
			CreatedAt: ts(link.CreatedAt()),
			DeletedAt: nts(link.DeletedAt()),
		},
	)
	if err != nil {
		return pgerrors.Map("article.ExternalLinkRepository.Create", err)
	}
	return nil
}

func (repository *ExternalLinkRepository) ByIDForUpdate(
	ctx context.Context,
	id domain.ArticleExternalLinkID,
) (domain.ArticleExternalLink, error) {
	row, err := repository.q.GetArticleExternalLinkByIDForUpdate(ctx, id.UUID())
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ArticleExternalLink{}, ports.ErrArticleExternalLinkNotFound
	}
	if err != nil {
		return domain.ArticleExternalLink{}, pgerrors.Map(
			"article.ExternalLinkRepository.ByIDForUpdate",
			err,
		)
	}
	link, err := externalLinkFrom(row)
	if err != nil {
		return domain.ArticleExternalLink{}, apperror.ErrMapping.
			At("article.ExternalLinkRepository.ByIDForUpdate").
			Because(err)
	}
	return link, nil
}

func (repository *ExternalLinkRepository) ListByArticle(
	ctx context.Context,
	articleID domain.ArticleID,
	cursor string,
	limit int32,
) ([]domain.ArticleExternalLink, string, error) {
	if limit <= 0 {
		return nil, "", apperror.ErrInvalidLimit
	}
	var cursorID *uuid.UUID
	if cursor != "" {
		value, err := pagination.DecodeCursor(cursor)
		if err != nil {
			return nil, "", apperror.ErrInvalidCursor.Because(err)
		}
		cursorID = &value
	}
	rows, err := repository.q.ListArticleExternalLinks(
		ctx,
		articledb.ListArticleExternalLinksParams{
			ArticleID:  articleID.UUID(),
			CursorID:   cursorID,
			LimitCount: limit + 1,
		},
	)
	if err != nil {
		return nil, "", pgerrors.Map("article.ExternalLinkRepository.ListByArticle", err)
	}
	next := ""
	if len(rows) > int(limit) {
		rows = rows[:limit]
		next = pagination.EncodeCursor(rows[len(rows)-1].ID)
	}
	links := make([]domain.ArticleExternalLink, 0, len(rows))
	for _, row := range rows {
		link, mapErr := externalLinkFrom(row)
		if mapErr != nil {
			return nil, "", apperror.ErrMapping.
				At("article.ExternalLinkRepository.ListByArticle").
				Because(mapErr)
		}
		links = append(links, link)
	}
	return links, next, nil
}

func (repository *ExternalLinkRepository) Update(
	ctx context.Context,
	link domain.ArticleExternalLink,
) error {
	count, err := repository.q.UpdateArticleExternalLink(
		ctx,
		articledb.UpdateArticleExternalLinkParams{
			ID:        link.ID().UUID(),
			DeletedAt: nts(link.DeletedAt()),
		},
	)
	if err != nil {
		return pgerrors.Map("article.ExternalLinkRepository.Update", err)
	}
	if count == 0 {
		return ports.ErrArticleExternalLinkNotFound
	}
	return nil
}

func externalLinkFrom(
	row articledb.ArticleExternalLink,
) (domain.ArticleExternalLink, error) {
	id, err := domain.NewArticleExternalLinkID(row.ID)
	if err != nil {
		return domain.ArticleExternalLink{}, err
	}
	articleID, err := domain.NewArticleID(row.ArticleID)
	if err != nil {
		return domain.ArticleExternalLink{}, err
	}
	createdBy, err := domain.NewUserID(row.CreatedBy)
	if err != nil {
		return domain.ArticleExternalLink{}, err
	}
	createdAt, err := timeOf(row.CreatedAt)
	if err != nil {
		return domain.ArticleExternalLink{}, err
	}
	return domain.RehydrateArticleExternalLink(
		id,
		articleID,
		row.Label,
		row.Url,
		createdBy,
		createdAt,
		optTime(row.DeletedAt),
	), nil
}
