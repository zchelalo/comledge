package rename

import (
	"context"
	"encoding/json"
	"time"
	"unicode/utf8"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/slugcommon"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/clock"
	"github.com/zchelalo/comledge/apps/api/internal/shared/idgen"
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
	"go.uber.org/zap"
)

var errVersionConflict = apperror.New(
	apperror.Conflict,
	"version_conflict",
	"article version changed since it was loaded",
)

var errIdentityConflict = apperror.New(
	apperror.Conflict,
	"identity_conflict",
	"article slug changed since it was loaded",
)

var errPreconditionRequired = apperror.New(
	apperror.InvalidArgument,
	"version_precondition_required",
	"base_version_id, base_revision and base_metadata_revision are required",
)

var errInvalidTitle = apperror.New(
	apperror.InvalidArgument,
	"invalid_title",
	"invalid article title",
)

type UseCase struct {
	articles     ports.ArticleStore
	versions     ports.VersionStore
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
	if utf8.RuneCountInString(title.String()) > 200 {
		return Result{}, errInvalidTitle
	}
	slug, err := slugcommon.Parse(cmd.Slug)
	if err != nil {
		return Result{}, err
	}
	now := uc.clock.Now().UTC()
	state := &renameState{
		actor:     actor,
		articleID: articleID,
		cmd:       cmd,
		now:       now,
		slug:      slug,
		title:     title,
	}
	err = uc.transactions.Within(ctx, func(ctx context.Context) error {
		return uc.renameInTransaction(ctx, state)
	})
	if err != nil {
		middleware.LogFailure(
			log,
			err,
			"failed to rename article",
			zap.String("stage", "rename_article"),
			zap.String("article_id", articleID.String()),
		)
		return Result{}, err
	}
	if !state.changed {
		log.Debug(
			"article rename was a no-op",
			zap.String("stage", "rename_article_noop"),
			zap.String("actor_id", actor.String()),
			zap.String("article_id", articleID.String()),
		)
		return state.result, nil
	}
	log.Info(
		"article identity updated",
		zap.String("stage", "rename_complete"),
		zap.String("actor_id", actor.String()),
		zap.String("article_id", articleID.String()),
		zap.String("slug", state.result.Article.Slug().String()),
	)
	return state.result, nil
}

type renameState struct {
	cmd       Command
	actor     domain.UserID
	articleID domain.ArticleID
	title     domain.Title
	slug      domain.Slug
	now       time.Time
	result    Result
	changed   bool
}

func (uc *UseCase) renameInTransaction(
	ctx context.Context,
	state *renameState,
) error {
	var err error
	article, err := uc.articles.ByIDForUpdate(ctx, state.articleID)
	if err != nil {
		return err
	}
	if article.IsArchived() {
		return ports.ErrArticleNotFound
	}
	articleType, err := uc.catalog.ArticleTypeByID(ctx, article.ArticleTypeID())
	if err != nil {
		return err
	}
	if err := uc.authorizer.CheckVisibleArticle(
		ctx,
		state.actor,
		article,
		articleType,
		permissions.ArticleEdit,
	); err != nil {
		return err
	}
	if state.cmd.BaseVersionID == nil || state.cmd.BaseRevision == nil || state.cmd.BaseMetadataRevision == nil {
		return errPreconditionRequired
	}
	if article.MetadataRevision() != *state.cmd.BaseMetadataRevision {
		return errIdentityConflict
	}
	if article.DraftOrPublishedVersionID() == nil ||
		article.DraftOrPublishedVersionID().UUID() != *state.cmd.BaseVersionID {
		return errVersionConflict
	}

	previousSlug := article.Slug().String()
	version, draftExists, err := uc.lockEditableVersion(ctx, article)
	if err != nil {
		return err
	}
	if version.Revision() != *state.cmd.BaseRevision {
		return errVersionConflict
	}
	previousTitle := version.Title().String()

	titleChanged := previousTitle != state.title.String()
	slugChanged := article.Slug().String() != state.slug.String()
	if !titleChanged && !slugChanged {
		state.result = Result{Article: article, Version: version}
		return nil
	}
	state.changed = true

	createdDraft := false
	if titleChanged {
		if draftExists {
			if err = version.UpdateContent(
				state.title,
				version.ContentJSON(),
				version.ContentText(),
				state.actor,
				state.now,
			); err != nil {
				return err
			}
			if err = uc.versions.Update(ctx, version); err != nil {
				return err
			}
		} else {
			version, createdDraft, err = uc.createDraftFrom(
				ctx,
				&article,
				version,
				state.title,
				state.actor,
				state.now,
			)
			if err != nil {
				return err
			}
		}
	}
	if slugChanged {
		article.RenameSlug(state.slug, state.now)
	} else if titleChanged && !createdDraft {
		if err = article.MarkContentUpdated(state.now); err != nil {
			return err
		}
	}
	if err = uc.articles.Update(ctx, article); err != nil {
		return err
	}
	state.result = Result{Article: article, Version: version}

	metadata, err := json.Marshal(map[string]any{
		"previous_slug":  previousSlug,
		"slug":           article.Slug().String(),
		"previous_title": previousTitle,
		"title":          state.title.String(),
		"version_id":     version.ID().String(),
	})
	if err != nil {
		return err
	}
	entityID := article.ID().UUID()
	return uc.audit.Append(
		ctx,
		ports.AuditEvent{
			ActorID:    state.actor,
			Action:     "article.renamed",
			EntityType: "article",
			EntityID:   &entityID,
			Metadata:   metadata,
			CreatedAt:  state.now,
		},
	)
}
