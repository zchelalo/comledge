package confirmupload

import (
	"context"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/filecommon"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	sharedstorage "github.com/zchelalo/comledge/apps/api/internal/shared/storage"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
)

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
		return sharedstorage.ObjectInfo{}, filecommon.TranslateStorageFailure(
			"article.ConfirmUpload.Stat",
			err,
		)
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
		return filecommon.TranslateStorageFailure(
			"article.ConfirmUpload.DeleteObject",
			err,
		)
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
