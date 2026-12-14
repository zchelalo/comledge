package requestupload

import (
	"context"
	"strings"
	"time"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/filecommon"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/clock"
	"github.com/zchelalo/comledge/apps/api/internal/shared/idgen"
	sharedstorage "github.com/zchelalo/comledge/apps/api/internal/shared/storage"
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
	"go.uber.org/zap"
)

var ErrInlineImageNotImage = apperror.New(
	apperror.InvalidArgument,
	"invalid_inline_image",
	"inline images must be a supported image mime type",
)

type Config struct {
	Provider            string
	InlineImageMaxBytes int64
	AttachmentMaxBytes  int64
	UploadURLTTL        time.Duration
}

type Result struct {
	ID        domain.ArticleFileID
	UploadURL string
	ExpiresAt time.Time
}

type UseCase struct {
	config       Config
	articles     ports.ArticleStore
	files        ports.FileStore
	catalog      ports.CatalogStore
	authorizer   *authorize.Checker
	storage      sharedstorage.Storage
	transactions tx.Manager
	ids          idgen.Generator
	clock        clock.Clock
}

func New(
	config Config,
	articles ports.ArticleStore,
	files ports.FileStore,
	catalog ports.CatalogStore,
	authorizer *authorize.Checker,
	storage sharedstorage.Storage,
	transactions tx.Manager,
	ids idgen.Generator,
	clock clock.Clock,
) *UseCase {
	return &UseCase{
		config:       config,
		articles:     articles,
		files:        files,
		catalog:      catalog,
		authorizer:   authorizer,
		storage:      storage,
		transactions: transactions,
		ids:          ids,
		clock:        clock,
	}
}

func (useCase *UseCase) Execute(ctx context.Context, command Command) (Result, error) {
	log := middleware.LoggerFrom(ctx)
	maxBytes := useCase.config.AttachmentMaxBytes
	if command.InlineImage {
		maxBytes = useCase.config.InlineImageMaxBytes
	}
	mimeType := filecommon.NormalizeMimeType(command.MimeType)
	if err := filecommon.ValidateUpload(
		command.OriginalName,
		mimeType,
		command.SizeBytes,
		maxBytes,
	); err != nil {
		log.Warn("invalid article file upload", zap.String("stage", "validate_upload"), zap.Error(err))
		return Result{}, err
	}
	if command.InlineImage && !filecommon.IsInlineImageMimeType(mimeType) {
		log.Warn("invalid inline article image upload", zap.String("stage", "validate_inline_image"))
		return Result{}, ErrInlineImageNotImage
	}
	actor, err := domain.NewUserID(command.ActorID)
	if err != nil {
		log.Warn("invalid upload actor", zap.String("stage", "validate_actor"), zap.Error(err))
		return Result{}, err
	}
	articleID, err := domain.NewArticleID(command.ArticleID)
	if err != nil {
		log.Warn("invalid upload article", zap.String("stage", "validate_article"), zap.Error(err))
		return Result{}, err
	}
	fileID, err := domain.NewArticleFileID(useCase.ids.NewUUID())
	if err != nil {
		return Result{}, err
	}
	now := useCase.clock.Now().UTC()
	file := domain.NewArticleFile(
		fileID,
		articleID,
		strings.TrimSpace(command.OriginalName),
		filecommon.BuildStoragePath(fileID.UUID(), command.OriginalName, now),
		mimeType,
		command.SizeBytes,
		useCase.config.Provider,
		actor,
		command.InlineImage,
		now,
	)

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
		return useCase.files.Create(ctx, file)
	})
	if err != nil {
		middleware.LogFailure(
			log,
			err,
			"failed to create article file",
			zap.String("stage", "create_file"),
			zap.String("article_id", articleID.String()),
		)
		return Result{}, err
	}

	uploadURL, expiresAt, err := useCase.storage.PresignUpload(
		ctx,
		file.StoragePath(),
		file.MimeType(),
		useCase.config.UploadURLTTL,
		false,
	)
	if err != nil {
		middleware.LogFailure(
			log,
			err,
			"failed to presign article file upload",
			zap.String("stage", "presign_upload"),
			zap.String("article_id", articleID.String()),
			zap.String("file_id", file.ID().String()),
		)
		return Result{}, filecommon.TranslateStorageFailure(
			"article.RequestUpload.PresignUpload",
			err,
		)
	}
	log.Info(
		"article file upload requested",
		zap.String("stage", "request_upload_complete"),
		zap.String("article_id", articleID.String()),
		zap.String("file_id", file.ID().String()),
	)
	return Result{ID: file.ID(), UploadURL: uploadURL, ExpiresAt: expiresAt}, nil
}
