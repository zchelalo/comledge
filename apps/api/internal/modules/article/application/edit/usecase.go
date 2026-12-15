package edit

import (
	"context"
	"time"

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

var errVersionConflict = apperror.New(
	apperror.Conflict,
	"version_conflict",
	"article version changed since it was loaded",
)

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

var errArticleArchived = apperror.New(
	apperror.Conflict,
	"article_archived",
	"article is archived",
)

var errVersionNotPublishable = apperror.New(
	apperror.Conflict,
	"version_not_publishable",
	"article version is not editable",
)

type UseCase struct {
	articles     ports.ArticleStore
	versions     ports.VersionStore
	files        ports.FileStore
	catalog      ports.CatalogStore
	authorizer   *authorize.Checker
	audit        ports.AuditAppender
	transactions tx.Manager
	ids          idgen.Generator
	clock        clock.Clock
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
		return Result{}, err
	}
	articleID, err := domain.NewArticleID(cmd.ArticleID)
	if err != nil {
		return Result{}, err
	}
	title, err := domain.NewTitle(cmd.Title)
	if err != nil {
		return Result{}, errInvalidTitle.Because(err)
	}
	now := uc.clock.Now()
	state := &editState{
		actor:     actor,
		articleID: articleID,
		cmd:       cmd,
		now:       now,
		title:     title,
	}
	err = uc.transactions.Within(ctx, func(ctx context.Context) error {
		return uc.editInTransaction(ctx, state)
	})
	if err != nil {
		middleware.LogFailure(
			log,
			err,
			"failed to edit article",
			zap.String("stage", "edit_article"),
			zap.String("article_id", articleID.String()),
		)
		return Result{}, err
	}
	log.Info(
		"article edited",
		zap.String("stage", "edit_complete"),
		zap.String("actor_id", actor.String()),
		zap.String("article_id", articleID.String()),
		zap.String("version_id", state.result.Version.ID().String()),
	)
	return state.result, err
}

type editState struct {
	cmd       Command
	actor     domain.UserID
	articleID domain.ArticleID
	title     domain.Title
	now       time.Time
	result    Result
}

func (uc *UseCase) editInTransaction(
	ctx context.Context,
	state *editState,
) error {
	var err error
	article, err := uc.articles.ByIDForUpdate(ctx, state.articleID)
	if err != nil {
		return err
	}
	articleType, err := uc.catalog.ArticleTypeByID(ctx, article.ArticleTypeID())
	if err != nil {
		return err
	}
	if err := uc.authorizer.CheckVisibleArticle(ctx, state.actor, article, articleType, permissions.ArticleEdit); err != nil {
		return err
	}
	if err := filecommon.ValidateContentFileReferences(ctx, uc.files, state.articleID, state.cmd.ContentJSON); err != nil {
		return err
	}
	if state.cmd.BaseVersionID == nil || state.cmd.BaseRevision == nil {
		return errVersionPreconditionRequired
	}
	current := article.DraftOrPublishedVersionID()
	if current == nil || current.UUID() != *state.cmd.BaseVersionID {
		return errVersionConflict
	}
	var version domain.Version
	created := false
	if draftID := article.DraftVersionID(); draftID != nil {
		version, err = uc.versions.ByIDForUpdate(ctx, *draftID)
		if err != nil {
			return err
		}
		if version.Revision() != *state.cmd.BaseRevision {
			return errVersionConflict
		}
		if err = version.UpdateContent(state.title, state.cmd.ContentJSON, state.cmd.ContentText, state.actor, state.now); err != nil {
			return errVersionNotPublishable.Because(err)
		}
	} else {
		publishedID := article.PublishedVersionID()
		if publishedID == nil {
			return errVersionConflict
		}
		published, lockErr := uc.versions.ByIDForUpdate(ctx, *publishedID)
		if lockErr != nil {
			return lockErr
		}
		if published.Revision() != *state.cmd.BaseRevision {
			return errVersionConflict
		}
		number, err := uc.versions.NextVersionNumber(ctx, state.articleID)
		if err != nil {
			return err
		}
		versionID, err := domain.NewVersionID(uc.ids.NewUUID())
		if err != nil {
			return err
		}
		version, err = domain.NewVersion(
			versionID,
			state.articleID,
			number,
			state.title,
			state.cmd.ContentJSON,
			state.cmd.ContentText,
			enums.ArticleVersionStatusDraft,
			state.actor,
			state.actor,
			state.now,
		)
		if err != nil {
			return err
		}
		if err = article.SetDraftVersion(versionID, state.now); err != nil {
			return errArticleArchived.Because(err)
		}
		if err = uc.versions.Create(ctx, version); err != nil {
			return err
		}
		created = true
	}
	if !created {
		if err := uc.versions.Update(ctx, version); err != nil {
			return err
		}
		if err := article.MarkContentUpdated(state.now); err != nil {
			return errArticleArchived.Because(err)
		}
	}
	if err := uc.articles.Update(ctx, article); err != nil {
		return err
	}
	id := article.ID().UUID()
	if err := uc.audit.Append(ctx, ports.AuditEvent{
		ActorID:    state.actor,
		Action:     "article.edited",
		EntityType: "article",
		EntityID:   &id,
		CreatedAt:  state.now,
	}); err != nil {
		return err
	}
	state.result = Result{Article: article, Version: version}
	return nil
}
