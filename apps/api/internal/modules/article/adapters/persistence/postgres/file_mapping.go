package postgres

import (
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/zchelalo/comledge/apps/api/internal/db/pgerrors"
	articledb "github.com/zchelalo/comledge/apps/api/internal/db/sqlc/article"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
)

func mapFileResult(op string, row articledb.ArticleFile, err error) (domain.ArticleFile, error) {
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ArticleFile{}, ports.ErrArticleFileNotFound
	}
	if err != nil {
		return domain.ArticleFile{}, pgerrors.Map(op, err)
	}
	file, err := fileFrom(row)
	if err != nil {
		return domain.ArticleFile{}, apperror.ErrMapping.At(op).Because(err)
	}
	return file, nil
}

func mapFiles(op string, rows []articledb.ArticleFile, err error) ([]domain.ArticleFile, error) {
	if err != nil {
		return nil, pgerrors.Map(op, err)
	}
	files := make([]domain.ArticleFile, 0, len(rows))
	for _, row := range rows {
		file, mappingErr := fileFrom(row)
		if mappingErr != nil {
			return nil, apperror.ErrMapping.At(op).Because(mappingErr)
		}
		files = append(files, file)
	}
	return files, nil
}

func fileFrom(row articledb.ArticleFile) (domain.ArticleFile, error) {
	id, err := domain.NewArticleFileID(row.ID)
	if err != nil {
		return domain.ArticleFile{}, err
	}
	articleID, err := domain.NewArticleID(row.ArticleID)
	if err != nil {
		return domain.ArticleFile{}, err
	}
	uploadedBy, err := domain.NewUserID(row.UploadedBy)
	if err != nil {
		return domain.ArticleFile{}, err
	}
	createdAt, err := timeOf(row.CreatedAt)
	if err != nil {
		return domain.ArticleFile{}, err
	}
	updatedAt, err := timeOf(row.UpdatedAt)
	if err != nil {
		return domain.ArticleFile{}, err
	}
	return domain.RehydrateArticleFile(
		id,
		articleID,
		row.OriginalName,
		row.StoragePath,
		row.MimeType,
		row.SizeBytes,
		row.Status,
		row.StorageProvider,
		uploadedBy,
		optTime(row.UploadedAt),
		createdAt,
		updatedAt,
		optTime(row.DeletedAt),
		row.InlineImage,
		optTime(row.StorageDeleteAfter),
		optTime(row.StorageDeletedAt),
	), nil
}
