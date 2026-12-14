package postgres

import (
	"context"
	"errors"
	"time"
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

type fileQueries interface {
	CreateArticleFile(context.Context, articledb.CreateArticleFileParams) error
	GetArticleFileByID(context.Context, uuid.UUID) (articledb.ArticleFile, error)
	GetArticleFileByIDForUpdate(context.Context, uuid.UUID) (articledb.ArticleFile, error)
	ListArticleAttachments(
		context.Context,
		articledb.ListArticleAttachmentsParams,
	) ([]articledb.ArticleFile, error)
	ListArticleFilesByIDs(
		context.Context,
		articledb.ListArticleFilesByIDsParams,
	) ([]articledb.ArticleFile, error)
	ListAvailableArticleFilesByIDsForArticle(
		context.Context,
		articledb.ListAvailableArticleFilesByIDsForArticleParams,
	) ([]articledb.ArticleFile, error)
	ListStaleArticleFilesForCleanup(
		context.Context,
		articledb.ListStaleArticleFilesForCleanupParams,
	) ([]articledb.ArticleFile, error)
	ListStaleInlineImagesForCleanup(
		context.Context,
		articledb.ListStaleInlineImagesForCleanupParams,
	) ([]articledb.ArticleFile, error)
	UpdateArticleFile(context.Context, articledb.UpdateArticleFileParams) (int64, error)
	ListDueArticleFileStorageDeletions(
		context.Context,
		articledb.ListDueArticleFileStorageDeletionsParams,
	) ([]articledb.ListDueArticleFileStorageDeletionsRow, error)
	ClaimArticleFileStorageDeletion(
		context.Context,
		articledb.ClaimArticleFileStorageDeletionParams,
	) (int64, error)
	CompleteArticleFileStorageDeletion(
		context.Context,
		articledb.CompleteArticleFileStorageDeletionParams,
	) (int64, error)
	DeferArticleFileStorageDeletion(
		context.Context,
		articledb.DeferArticleFileStorageDeletionParams,
	) (int64, error)
}

type FileRepository struct{ q fileQueries }

func NewFileRepository(db articledb.DBTX) *FileRepository {
	return &FileRepository{q: articledb.New(tx.NewContextDBTX(db))}
}

var _ ports.FileStore = (*FileRepository)(nil)

func (repository *FileRepository) Create(ctx context.Context, file domain.ArticleFile) error {
	err := repository.q.CreateArticleFile(ctx, articledb.CreateArticleFileParams{
		ID: file.ID().UUID(), ArticleID: file.ArticleID().UUID(), OriginalName: file.OriginalName(),
		StoragePath: file.StoragePath(), MimeType: file.MimeType(), SizeBytes: file.SizeBytes(),
		Status: file.Status(), StorageProvider: file.StorageProvider(), UploadedBy: file.UploadedBy().UUID(),
		UploadedAt: nts(
			file.UploadedAt(),
		), CreatedAt: ts(file.CreatedAt()), UpdatedAt: ts(file.UpdatedAt()), DeletedAt: nts(file.DeletedAt()),
		InlineImage: file.InlineImage(),
	})
	if err != nil {
		return pgerrors.Map("article.FileRepository.Create", err)
	}
	return nil
}

func (repository *FileRepository) ByID(ctx context.Context, id domain.ArticleFileID) (domain.ArticleFile, error) {
	row, err := repository.q.GetArticleFileByID(ctx, id.UUID())
	return mapFileResult("article.FileRepository.ByID", row, err)
}

func (repository *FileRepository) ByIDForUpdate(
	ctx context.Context,
	id domain.ArticleFileID,
) (domain.ArticleFile, error) {
	row, err := repository.q.GetArticleFileByIDForUpdate(ctx, id.UUID())
	return mapFileResult("article.FileRepository.ByIDForUpdate", row, err)
}

func (repository *FileRepository) AvailableByIDsForArticle(
	ctx context.Context,
	articleID domain.ArticleID,
	ids []domain.ArticleFileID,
) ([]domain.ArticleFile, error) {
	if len(ids) == 0 {
		return []domain.ArticleFile{}, nil
	}
	rawIDs := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		rawIDs = append(rawIDs, id.UUID())
	}
	rows, err := repository.q.ListAvailableArticleFilesByIDsForArticle(
		ctx,
		articledb.ListAvailableArticleFilesByIDsForArticleParams{ArticleID: articleID.UUID(), FileIds: rawIDs},
	)
	return mapFiles("article.FileRepository.AvailableByIDsForArticle", rows, err)
}

func (repository *FileRepository) ListByArticle(
	ctx context.Context,
	articleID domain.ArticleID,
	cursor string,
	limit int32,
) ([]domain.ArticleFile, string, error) {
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
	rows, err := repository.q.ListArticleAttachments(
		ctx,
		articledb.ListArticleAttachmentsParams{
			ArticleID:  articleID.UUID(),
			CursorID:   cursorID,
			LimitCount: limit + 1,
		},
	)
	if err != nil {
		return nil, "", pgerrors.Map("article.FileRepository.ListByArticle", err)
	}
	next := ""
	if len(rows) > int(limit) {
		rows = rows[:limit]
		next = pagination.EncodeCursor(rows[len(rows)-1].ID)
	}
	files, err := mapFiles("article.FileRepository.ListByArticle", rows, err)
	if err != nil {
		return nil, "", err
	}
	return files, next, nil
}

func (repository *FileRepository) ListByArticleAndIDs(
	ctx context.Context,
	articleID domain.ArticleID,
	ids []domain.ArticleFileID,
) ([]domain.ArticleFile, error) {
	fileIDs := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		fileIDs = append(fileIDs, id.UUID())
	}
	rows, err := repository.q.ListArticleFilesByIDs(
		ctx,
		articledb.ListArticleFilesByIDsParams{
			ArticleID: articleID.UUID(),
			FileIds:   fileIDs,
		},
	)
	return mapFiles("article.FileRepository.ListByArticleAndIDs", rows, err)
}

func (repository *FileRepository) ListStaleForCleanup(
	ctx context.Context,
	olderThan time.Time,
	retryBefore time.Time,
	limit int32,
) ([]domain.ArticleFile, error) {
	if limit <= 0 {
		return nil, apperror.ErrInvalidLimit
	}
	rows, err := repository.q.ListStaleArticleFilesForCleanup(
		ctx,
		articledb.ListStaleArticleFilesForCleanupParams{
			CreatedBefore: ts(olderThan),
			RetryBefore:   ts(retryBefore),
			LimitCount:    limit,
		},
	)
	return mapFiles("article.FileRepository.ListStaleForCleanup", rows, err)
}

func (repository *FileRepository) ListStaleInlineImagesForCleanup(
	ctx context.Context,
	olderThan time.Time,
	limit int32,
) ([]domain.ArticleFile, error) {
	if limit <= 0 {
		return nil, apperror.ErrInvalidLimit
	}
	rows, err := repository.q.ListStaleInlineImagesForCleanup(
		ctx,
		articledb.ListStaleInlineImagesForCleanupParams{UploadedAt: ts(olderThan), Limit: limit},
	)
	return mapFiles("article.FileRepository.ListStaleInlineImagesForCleanup", rows, err)
}

func (repository *FileRepository) Update(ctx context.Context, file domain.ArticleFile) error {
	count, err := repository.q.UpdateArticleFile(ctx, articledb.UpdateArticleFileParams{
		ID:                 file.ID().UUID(),
		SizeBytes:          file.SizeBytes(),
		Status:             file.Status(),
		UploadedAt:         nts(file.UploadedAt()),
		UpdatedAt:          ts(file.UpdatedAt()),
		DeletedAt:          nts(file.DeletedAt()),
		StorageDeleteAfter: nts(file.StorageDeleteAfter()),
		StorageDeletedAt:   nts(file.StorageDeletedAt()),
	})
	if err != nil {
		return pgerrors.Map("article.FileRepository.Update", err)
	}
	if count == 0 {
		return ports.ErrArticleFileNotFound
	}
	return nil
}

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
