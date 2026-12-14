package postgres

import (
	"context"
	"time"

	"github.com/zchelalo/comledge/apps/api/internal/db/pgerrors"
	articledb "github.com/zchelalo/comledge/apps/api/internal/db/sqlc/article"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	txpostgres "github.com/zchelalo/comledge/apps/api/internal/shared/tx/postgres"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"uuid"
)

type contributorQueries interface {
	UpsertArticleContributor(context.Context, articledb.UpsertArticleContributorParams) error
	ListArticleContributors(context.Context, uuid.UUID) ([]articledb.ListArticleContributorsRow, error)
	ListContributorLabels(context.Context, []uuid.UUID) ([]articledb.ListContributorLabelsRow, error)
}

type ContributorRepository struct{ queries contributorQueries }

func NewContributorRepository(db articledb.DBTX) *ContributorRepository {
	return &ContributorRepository{queries: articledb.New(txpostgres.NewContextDBTX(db))}
}

var _ ports.ContributorStore = (*ContributorRepository)(nil)

func (repository *ContributorRepository) Upsert(
	ctx context.Context,
	articleID domain.ArticleID,
	userID domain.UserID,
	contributedAt time.Time,
) error {
	err := repository.queries.UpsertArticleContributor(
		ctx,
		articledb.UpsertArticleContributorParams{
			ArticleID:          articleID.UUID(),
			UserID:             userID.UUID(),
			FirstContributedAt: ts(contributedAt),
		},
	)
	if err != nil {
		return pgerrors.Map("article.ContributorRepository.Upsert", err)
	}
	return nil
}

func (repository *ContributorRepository) ListByArticle(
	ctx context.Context,
	articleID domain.ArticleID,
) ([]domain.Contributor, error) {
	rows, err := repository.queries.ListArticleContributors(ctx, articleID.UUID())
	if err != nil {
		return nil, pgerrors.Map("article.ContributorRepository.ListByArticle", err)
	}
	contributors := make([]domain.Contributor, 0, len(rows))
	for _, row := range rows {
		userID, mappingErr := domain.NewUserID(row.UserID)
		if mappingErr != nil {
			return nil, apperror.ErrMapping.At("article.ContributorRepository.ListByArticle").Because(mappingErr)
		}
		first, mappingErr := timeOf(row.FirstContributedAt)
		if mappingErr != nil {
			return nil, apperror.ErrMapping.At("article.ContributorRepository.ListByArticle").Because(mappingErr)
		}
		last, mappingErr := timeOf(row.LastContributedAt)
		if mappingErr != nil {
			return nil, apperror.ErrMapping.At("article.ContributorRepository.ListByArticle").Because(mappingErr)
		}
		contributors = append(contributors, domain.NewContributor(userID, first, last))
	}
	return contributors, nil
}

func (repository *ContributorRepository) LabelsByUserIDs(
	ctx context.Context,
	userIDs []domain.UserID,
) (map[domain.UserID]string, error) {
	values := make([]uuid.UUID, 0, len(userIDs))
	for _, userID := range userIDs {
		values = append(values, userID.UUID())
	}
	rows, err := repository.queries.ListContributorLabels(ctx, values)
	if err != nil {
		return nil, pgerrors.Map("article.ContributorRepository.LabelsByUserIDs", err)
	}
	emails := make(map[domain.UserID]string, len(rows))
	for _, row := range rows {
		userID, mappingErr := domain.NewUserID(row.ID)
		if mappingErr != nil {
			return nil, apperror.ErrMapping.At("article.ContributorRepository.LabelsByUserIDs").Because(mappingErr)
		}
		emails[userID] = row.Label
	}
	return emails, nil
}
