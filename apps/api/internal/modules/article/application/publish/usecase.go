package publish

import (
	"context"
	"errors"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/filecommon"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/clock"
	"github.com/zchelalo/comledge/apps/api/internal/shared/idgen"
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
	"go.uber.org/zap"
)

type UseCase struct {
	articles     ports.ArticleStore
	versions     ports.VersionStore
	files        ports.FileStore
	catalog      ports.CatalogStore
	authorizer   *authorize.Checker
	audit        ports.AuditAppender
	transactions tx.Manager
	clock        clock.Clock
	ids          idgen.Generator
}

func New(
	articles ports.ArticleStore,
	versions ports.VersionStore,
	files ports.FileStore,
	catalog ports.CatalogStore,
	authorizer *authorize.Checker,
	audit ports.AuditAppender,
	transactions tx.Manager,
	ids idgen.Generator,
	clock clock.Clock,
) *UseCase {
	return &UseCase{
		articles:     articles,
		versions:     versions,
		files:        files,
		catalog:      catalog,
		authorizer:   authorizer,
		audit:        audit,
		transactions: transactions,
		ids:          ids,
		clock:        clock,
	}
}

type Result struct {
	Article domain.Article
	Version domain.Version
}

func (uc *UseCase) Execute(ctx context.Context, cmd Command) (Result, error) {
	log := middleware.LoggerFrom(ctx)

	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		log.Warn("invalid publish actor", zap.String("stage", "validate_input"))
		return Result{}, err
	}

	articleID, err := domain.NewArticleID(cmd.ArticleID)
	if err != nil {
		log.Warn(
			"invalid article id for publish",
			zap.String("stage", "validate_input"),
			zap.String("actor_id", actor.String()),
		)
		return Result{}, err
	}

	state := &publishState{
		actor:     actor,
		articleID: articleID,
		cmd:       cmd,
	}
	err = uc.transactions.Within(ctx, func(ctx context.Context) error {
		return uc.publishInTransaction(ctx, state)
	})
	if err == nil {
		log.Info(
			"article published",
			zap.String("stage", "publish_complete"),
			zap.String("actor_id", actor.String()),
			zap.String("article_id", articleID.String()),
		)
	}
	return state.result, err
}

func publishConflict(cause error) error {
	return apperror.Wrap(
		"article.Publish",
		apperror.Conflict,
		"version_not_publishable",
		"article draft has no publishable content",
		cause,
	)
}

func publishVersionConflict() error {
	return apperror.Wrap(
		"article.Publish",
		apperror.Conflict,
		"version_conflict",
		"article version changed since it was loaded",
		domain.ErrVersionConflict,
	)
}

var errVersionPreconditionRequired = apperror.New(
	apperror.InvalidArgument,
	"version_precondition_required",
	"base_version_id and base_revision are required to update content",
)

var errInvalidTitle = apperror.New(
	apperror.InvalidArgument,
	"invalid_title",
	"invalid article title",
)

type publishState struct {
	cmd       Command
	actor     domain.UserID
	articleID domain.ArticleID
	result    Result
}

func (uc *UseCase) publishInTransaction(
	ctx context.Context,
	state *publishState,
) error {
	log := middleware.LoggerFrom(ctx)
	var err error
	article, err := uc.articles.ByIDForUpdate(ctx, state.articleID)
	if err != nil {
		middleware.LogFailure(
			log,
			err,
			"failed to load article for update",
			zap.String("stage", "load_article"),
			zap.String("article_id", state.articleID.String()),
		)
		return err
	}

	articleType, err := uc.catalog.ArticleTypeByID(ctx, article.ArticleTypeID())
	if err != nil {
		return err
	}
	if err = uc.authorizer.CheckVisibleArticle(ctx, state.actor, article, articleType, permissions.ArticlePublish); err != nil {
		return err
	}
	if state.cmd.HasContent {
		if err = uc.authorizer.CheckVisibleArticle(ctx, state.actor, article, articleType, permissions.ArticleEdit); err != nil {
			return err
		}
		if err = filecommon.ValidateContentFileReferences(ctx, uc.files, state.articleID, state.cmd.ContentJSON); err != nil {
			return err
		}
		if state.cmd.BaseVersionID == nil || state.cmd.BaseRevision == nil {
			return errVersionPreconditionRequired
		}
		current := article.DraftOrPublishedVersionID()
		if current == nil || current.UUID() != *state.cmd.BaseVersionID {
			return publishVersionConflict()
		}
	}

	now := uc.clock.Now()
	var version domain.Version
	created := false
	if article.DraftVersionID() == nil {
		if !state.cmd.HasContent {
			log.Warn(
				"article has no draft to publish",
				zap.String("stage", "load_draft"),
				zap.String("article_id", article.ID().String()),
			)
			return publishConflict(domain.ErrVersionNotPublishable)
		}
		publishedID := article.PublishedVersionID()
		if publishedID == nil {
			return publishVersionConflict()
		}
		published, lockErr := uc.versions.ByIDForUpdate(ctx, *publishedID)
		if lockErr != nil {
			return lockErr
		}
		if published.Revision() != *state.cmd.BaseRevision {
			return publishVersionConflict()
		}
		title, titleErr := domain.NewTitle(state.cmd.Title)
		if titleErr != nil {
			return errInvalidTitle.Because(titleErr)
		}
		versionID, idErr := domain.NewVersionID(uc.ids.NewUUID())
		if idErr != nil {
			return idErr
		}
		number, numberErr := uc.versions.NextVersionNumber(ctx, state.articleID)
		if numberErr != nil {
			return numberErr
		}
		version, err = domain.NewVersion(versionID, state.articleID, number, title, state.cmd.ContentJSON, state.cmd.ContentText, enums.ArticleVersionStatusDraft, state.actor, state.actor, now)
		if err != nil {
			return err
		}
		created = true
	} else {
		version, err = uc.versions.ByIDForUpdate(ctx, *article.DraftVersionID())
		if err != nil {
			return err
		}
		if state.cmd.HasContent && state.cmd.BaseRevision != nil && version.Revision() != *state.cmd.BaseRevision {
			return publishVersionConflict()
		}
		if state.cmd.HasContent {
			title, titleErr := domain.NewTitle(state.cmd.Title)
			if titleErr != nil {
				return errInvalidTitle.Because(titleErr)
			}
			if err = version.UpdateContent(title, state.cmd.ContentJSON, state.cmd.ContentText, state.actor, now); err != nil {
				if errors.Is(err, domain.ErrVersionNotPublishable) {
					return publishConflict(err)
				}
				return err
			}
		}
	}
	if err = version.Publish(now); err != nil {
		if errors.Is(err, domain.ErrVersionNotPublishable) {
			return publishConflict(err)
		}
		return err
	}
	if err = article.PublishVersion(version, now); err != nil {
		if errors.Is(err, domain.ErrVersionNotPublishable) {
			return publishConflict(err)
		}
		return err
	}
	if created {
		err = uc.versions.Create(ctx, version)
	} else {
		err = uc.versions.Update(ctx, version)
	}
	if err != nil {
		middleware.LogFailure(
			log,
			err,
			"failed to update published version",
			zap.String("stage", "update_version"),
			zap.String("version_id", version.ID().String()),
		)
		return err
	}
	if err = uc.articles.Update(ctx, article); err != nil {
		middleware.LogFailure(
			log,
			err,
			"failed to update published article",
			zap.String("stage", "update_article"),
			zap.String("article_id", article.ID().String()),
		)
		return err
	}
	id := article.ID().UUID()
	if err = uc.audit.Append(ctx, ports.AuditEvent{
		ActorID:    state.actor,
		Action:     "article.published",
		EntityType: "article",
		EntityID:   &id,
		CreatedAt:  now,
	}); err != nil {
		middleware.LogFailure(
			log,
			err,
			"failed to append publication audit",
			zap.String("stage", "append_audit"),
			zap.String("article_id", article.ID().String()),
			zap.String("version_id", version.ID().String()),
		)
		return err
	}
	state.result = Result{Article: article, Version: version}
	return nil
}
