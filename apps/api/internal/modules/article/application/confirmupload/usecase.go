package confirmupload

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/filecommon"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/clock"
	sharedstorage "github.com/zchelalo/comledge/apps/api/internal/shared/storage"
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
	"go.uber.org/zap"
)

var ErrInvalidConfirmationStatus = apperror.New(
	apperror.InvalidArgument,
	"invalid_file_status",
	"status must be available or error",
)

type Result struct {
	File        domain.ArticleFile
	DownloadURL string
	ExpiresAt   time.Time
}

type UseCase struct {
	downloadTTL         time.Duration
	inlineImageMaxBytes int64
	attachmentMaxBytes  int64
	articles            ports.ArticleStore
	files               ports.FileStore
	catalog             ports.CatalogStore
	authorizer          *authorize.Checker
	storage             sharedstorage.Storage
	audit               ports.AuditAppender
	transactions        tx.Manager
	clock               clock.Clock
}

func New(
	downloadTTL time.Duration,
	inlineImageMaxBytes int64,
	attachmentMaxBytes int64,
	articles ports.ArticleStore,
	files ports.FileStore,
	catalog ports.CatalogStore,
	authorizer *authorize.Checker,
	storage sharedstorage.Storage,
	audit ports.AuditAppender,
	transactions tx.Manager,
	clock clock.Clock,
) *UseCase {
	return &UseCase{
		downloadTTL:         downloadTTL,
		inlineImageMaxBytes: inlineImageMaxBytes,
		attachmentMaxBytes:  attachmentMaxBytes,
		articles:            articles,
		files:               files,
		catalog:             catalog,
		authorizer:          authorizer,
		storage:             storage,
		audit:               audit,
		transactions:        transactions,
		clock:               clock,
	}
}

func (useCase *UseCase) Execute(ctx context.Context, command Command) (Result, error) {
	log := middleware.LoggerFrom(ctx)
	if command.Status != enums.ArticleFileStatusAvailable && command.Status != enums.ArticleFileStatusError {
		return Result{}, ErrInvalidConfirmationStatus
	}
	actor, articleID, fileID, err := filecommon.ParseIDs(command.ActorID, command.ArticleID, command.FileID)
	if err != nil {
		return Result{}, err
	}
	actualSize := int64(0)
	if command.Status == enums.ArticleFileStatusAvailable {
		objectInfo, inspectErr := useCase.inspectAvailableObject(ctx, actor, articleID, fileID)
		if errors.Is(inspectErr, filecommon.ErrInvalidFileSize) {
			if err = useCase.rejectInvalidObject(ctx, actor, articleID, fileID); err != nil {
				return Result{}, err
			}
			return Result{}, filecommon.ErrInvalidFileSize
		}
		if inspectErr != nil {
			return Result{}, inspectErr
		}
		actualSize = objectInfo.Size
	}
	now := useCase.clock.Now().UTC()
	var file domain.ArticleFile
	changed := false
	err = useCase.transactions.Within(ctx, func(ctx context.Context) error {
		_, authorizationErr := filecommon.AuthorizeArticle(
			ctx,
			useCase.articles,
			useCase.catalog,
			useCase.authorizer,
			actor,
			articleID,
			permissions.ArticleEdit,
			true,
		)
		if authorizationErr != nil {
			return authorizationErr
		}
		file, err = useCase.files.ByIDForUpdate(ctx, fileID)
		if err != nil {
			return err
		}
		if file.ArticleID() != articleID || file.Status() == enums.ArticleFileStatusDeleted || file.DeletedAt() != nil {
			return ports.ErrArticleFileNotFound
		}
		if command.Status == enums.ArticleFileStatusAvailable {
			if file.Status() == enums.ArticleFileStatusAvailable {
				return nil
			}
			if file.Status() != enums.ArticleFileStatusUploading {
				return ports.ErrArticleFileNotReady
			}
			file.SetSizeBytes(actualSize)
			if !file.MarkAvailable(now) {
				return nil
			}
			changed = true
			if err = useCase.files.Update(ctx, file); err != nil {
				return err
			}
			metadata, _ := json.Marshal(
				map[string]any{
					"file_id":    file.ID().UUID(),
					"mime_type":  file.MimeType(),
					"size_bytes": file.SizeBytes(),
				},
			)
			entityID := articleID.UUID()
			return useCase.audit.Append(
				ctx,
				ports.AuditEvent{
					ActorID:    actor,
					Action:     "article.file_uploaded",
					EntityType: "article",
					EntityID:   &entityID,
					Metadata:   metadata,
					CreatedAt:  now,
				},
			)
		}
		if file.Status() == enums.ArticleFileStatusAvailable {
			return nil
		}
		if !file.MarkError(now) {
			return nil
		}
		changed = true
		return useCase.files.Update(ctx, file)
	})
	if err != nil {
		log.Error(
			"failed to confirm article file upload",
			zap.String("stage", "confirm_upload"),
			zap.String("article_id", articleID.String()),
			zap.String("file_id", fileID.String()),
			zap.Error(err),
		)
		return Result{}, err
	}
	result := Result{File: file}
	if file.Status() == enums.ArticleFileStatusAvailable {
		downloadName := ""
		if !file.InlineImage() {
			downloadName = file.OriginalName()
		}
		result.DownloadURL, result.ExpiresAt, err = useCase.storage.PresignDownload(
			ctx,
			file.StoragePath(),
			useCase.downloadTTL,
			false,
			downloadName,
		)
	}
	if err != nil {
		log.Error(
			"failed to presign article file download",
			zap.String("stage", "presign_download"),
			zap.String("file_id", fileID.String()),
			zap.Error(err),
		)
	} else if changed {
		log.Info(
			"article file upload confirmed",
			zap.String("article_id", articleID.String()),
			zap.String("file_id", fileID.String()),
			zap.String("status", file.Status().String()),
		)
	}
	return result, err
}

func (useCase *UseCase) inspectAvailableObject(
	ctx context.Context,
	actor domain.UserID,
	articleID domain.ArticleID,
	fileID domain.ArticleFileID,
) (sharedstorage.ObjectInfo, error) {
	_, err := filecommon.AuthorizeArticle(
		ctx,
		useCase.articles,
		useCase.catalog,
		useCase.authorizer,
		actor,
		articleID,
		permissions.ArticleEdit,
		false,
	)
	if err != nil {
		return sharedstorage.ObjectInfo{}, err
	}
	file, err := useCase.files.ByID(ctx, fileID)
	if err != nil {
		return sharedstorage.ObjectInfo{}, err
	}
	if file.ArticleID() != articleID || file.Status() == enums.ArticleFileStatusDeleted || file.DeletedAt() != nil {
		return sharedstorage.ObjectInfo{}, ports.ErrArticleFileNotFound
	}
	if file.Status() == enums.ArticleFileStatusAvailable {
		return sharedstorage.ObjectInfo{Size: file.SizeBytes(), ContentType: file.MimeType()}, nil
	}
	info, exists, err := useCase.storage.Stat(ctx, file.StoragePath())
	if err != nil {
		return sharedstorage.ObjectInfo{}, err
	}
	if !exists {
		return sharedstorage.ObjectInfo{}, ports.ErrArticleFileNotReady
	}
	maxBytes := useCase.attachmentMaxBytes
	if file.InlineImage() {
		maxBytes = useCase.inlineImageMaxBytes
	}
	if info.Size <= 0 || info.Size > maxBytes {
		return info, filecommon.ErrInvalidFileSize
	}
	return info, nil
}

func (useCase *UseCase) rejectInvalidObject(
	ctx context.Context,
	actor domain.UserID,
	articleID domain.ArticleID,
	fileID domain.ArticleFileID,
) error {
	file, err := useCase.files.ByID(ctx, fileID)
	if err != nil {
		return err
	}
	if file.ArticleID() != articleID {
		return ports.ErrArticleFileNotFound
	}
	if err = useCase.storage.Delete(ctx, file.StoragePath()); err != nil {
		return err
	}
	now := useCase.clock.Now().UTC()
	return useCase.transactions.Within(ctx, func(ctx context.Context) error {
		_, authorizationErr := filecommon.AuthorizeArticle(
			ctx,
			useCase.articles,
			useCase.catalog,
			useCase.authorizer,
			actor,
			articleID,
			permissions.ArticleEdit,
			true,
		)
		if authorizationErr != nil {
			return authorizationErr
		}
		file, err = useCase.files.ByIDForUpdate(ctx, fileID)
		if err != nil {
			return err
		}
		if file.ArticleID() != articleID || file.Status() == enums.ArticleFileStatusDeleted || file.DeletedAt() != nil {
			return ports.ErrArticleFileNotFound
		}
		if file.Status() == enums.ArticleFileStatusError {
			return nil
		}
		if file.Status() != enums.ArticleFileStatusUploading {
			return ports.ErrArticleFileNotReady
		}
		file.MarkError(now)
		return useCase.files.Update(ctx, file)
	})
}
