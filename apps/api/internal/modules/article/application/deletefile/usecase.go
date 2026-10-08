package deletefile

import (
	"context"
	"encoding/json"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/filecommon"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/clock"
	sharedstorage "github.com/zchelalo/comledge/apps/api/internal/shared/storage"
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
	"go.uber.org/zap"
)

var ErrFileReferenced = apperror.New(
	apperror.Conflict,
	"article_file_referenced",
	"the file is referenced by a retained article version",
)

type UseCase struct {
	articles     ports.ArticleStore
	files        ports.FileStore
	catalog      ports.CatalogStore
	authorizer   *authorize.Checker
	storage      sharedstorage.Storage
	audit        ports.AuditAppender
	references   ports.VersionReferenceStore
	transactions tx.Manager
	clock        clock.Clock
}

func New(
	articles ports.ArticleStore,
	files ports.FileStore,
	catalog ports.CatalogStore,
	authorizer *authorize.Checker,
	storage sharedstorage.Storage,
	audit ports.AuditAppender,
	references ports.VersionReferenceStore,
	transactions tx.Manager,
	clock clock.Clock,
) *UseCase {
	return &UseCase{
		articles:     articles,
		files:        files,
		catalog:      catalog,
		authorizer:   authorizer,
		storage:      storage,
		audit:        audit,
		references:   references,
		transactions: transactions,
		clock:        clock,
	}
}

func (useCase *UseCase) Execute(ctx context.Context, command Command) error {
	log := middleware.LoggerFrom(ctx)
	actor, articleID, fileID, err := filecommon.ParseIDs(command.ActorID, command.ArticleID, command.FileID)
	if err != nil {
		return err
	}
	now := useCase.clock.Now().UTC()
	changed := false
	storagePath := ""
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
		file, err := useCase.files.ByIDForUpdate(ctx, fileID)
		if err != nil {
			return err
		}
		if file.ArticleID() != articleID {
			return ports.ErrArticleFileNotFound
		}
		referenced, referenceErr := useCase.references.ReferencesFile(ctx, articleID, fileID)
		if referenceErr != nil {
			return referenceErr
		}
		if referenced {
			return ErrFileReferenced
		}
		storagePath = file.StoragePath()
		if !file.SoftDelete(now) {
			return nil
		}
		changed = true
		if err = useCase.files.Update(ctx, file); err != nil {
			return err
		}
		metadata, _ := json.Marshal(map[string]any{"file_id": file.ID().UUID(), "original_name": file.OriginalName()})
		entityID := articleID.UUID()
		return useCase.audit.Append(
			ctx,
			ports.AuditEvent{
				ActorID:    actor,
				Action:     "article.file_deleted",
				EntityType: "article",
				EntityID:   &entityID,
				Metadata:   metadata,
				CreatedAt:  now,
			},
		)
	})
	if err != nil {
		log.Error(
			"failed to delete article file",
			zap.String("stage", "delete_file"),
			zap.String("article_id", articleID.String()),
			zap.String("file_id", fileID.String()),
			zap.Error(err),
		)
		return err
	}
	if err = useCase.storage.Delete(ctx, storagePath); err != nil {
		log.Error(
			"failed to delete article file object",
			zap.String("stage", "delete_file_object"),
			zap.String("article_id", articleID.String()),
			zap.String("file_id", fileID.String()),
			zap.Error(err),
		)
		return err
	}
	if changed {
		log.Info(
			"article file deleted",
			zap.String("article_id", articleID.String()),
			zap.String("file_id", fileID.String()),
		)
	}
	return nil
}
