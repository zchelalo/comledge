package publish

import (
	"context"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/clock"
	"github.com/zchelalo/comledge/apps/api/internal/shared/idgen"
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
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
