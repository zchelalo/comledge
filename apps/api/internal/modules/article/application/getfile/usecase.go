package getfile

import (
	"context"
	"time"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/filecommon"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	sharedstorage "github.com/zchelalo/comledge/apps/api/internal/shared/storage"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
	"go.uber.org/zap"
)

type Result struct {
	File        domain.ArticleFile
	DownloadURL string
	ExpiresAt   time.Time
}

type UseCase struct {
	downloadTTL time.Duration
	articles    ports.ArticleStore
	files       ports.FileStore
	catalog     ports.CatalogStore
	authorizer  *authorize.Checker
	storage     sharedstorage.Storage
}

func New(
	downloadTTL time.Duration,
	articles ports.ArticleStore,
	files ports.FileStore,
	catalog ports.CatalogStore,
	authorizer *authorize.Checker,
	storage sharedstorage.Storage,
) *UseCase {
	return &UseCase{
		downloadTTL: downloadTTL,
		articles:    articles,
		files:       files,
		catalog:     catalog,
		authorizer:  authorizer,
		storage:     storage,
	}
}

func (useCase *UseCase) Execute(ctx context.Context, command Command) (Result, error) {
	log := middleware.LoggerFrom(ctx)
	actor, articleID, fileID, err := filecommon.ParseIDs(
		command.ActorID,
		command.ArticleID,
		command.FileID,
	)
	if err != nil {
		return Result{}, err
	}
	_, err = filecommon.AuthorizeArticle(
		ctx,
		useCase.articles,
		useCase.catalog,
		useCase.authorizer,
		actor,
		articleID,
		permissions.ArticleView,
		false,
	)
	if err != nil {
		return Result{}, err
	}
	file, err := useCase.files.ByID(ctx, fileID)
	if err != nil {
		return Result{}, err
	}
	if file.ArticleID() != articleID ||
		file.Status() != enums.ArticleFileStatusAvailable ||
		file.DeletedAt() != nil {
		return Result{}, ports.ErrArticleFileNotFound
	}
	downloadName := ""
	if !file.InlineImage() {
		downloadName = file.OriginalName()
	}
	url, expiresAt, err := useCase.storage.PresignDownload(
		ctx,
		file.StoragePath(),
		useCase.downloadTTL,
		false,
		downloadName,
	)
	if err != nil {
		err = filecommon.TranslateStorageFailure(
			"article.GetFile.PresignDownload",
			err,
		)
		middleware.LogFailure(
			log,
			err,
			"failed to presign article file download",
			zap.String("stage", "presign_download"),
			zap.String("article_id", articleID.String()),
			zap.String("file_id", fileID.String()),
		)
		return Result{}, err
	}
	return Result{
		File:        file,
		DownloadURL: url,
		ExpiresAt:   expiresAt,
	}, nil
}
