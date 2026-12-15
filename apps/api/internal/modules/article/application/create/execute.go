package create

import (
	"context"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"go.uber.org/zap"
)

var errInvalidTitle = apperror.New(
	apperror.InvalidArgument,
	"invalid_title",
	"invalid article title",
)

func (uc *UseCase) Execute(ctx context.Context, cmd Command) (Result, error) {
	log := middleware.LoggerFrom(ctx)

	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		log.Warn("invalid article actor", zap.String("stage", "validate_input"))
		return Result{}, err
	}

	id, err := domain.NewArticleID(uc.ids.NewUUID())
	if err != nil {
		return Result{}, err
	}

	slug, err := newArticleSlug(cmd.Slug)
	if err != nil {
		return Result{}, err
	}
	typeID, err := domain.NewArticleTypeID(cmd.ArticleTypeID)
	if err != nil {
		return Result{}, err
	}
	levelID, err := domain.NewArticleLevelID(cmd.ArticleLevelID)
	if err != nil {
		return Result{}, err
	}
	now := uc.clock.Now()
	versionID, err := domain.NewVersionID(uc.ids.NewUUID())
	if err != nil {
		return Result{}, err
	}
	title, err := domain.NewTitle(cmd.Title)
	if err != nil {
		return Result{}, errInvalidTitle.Because(err)
	}
	version, err := domain.NewVersion(
		versionID,
		id,
		1,
		title,
		cmd.ContentJSON,
		cmd.ContentText,
		enums.ArticleVersionStatusDraft,
		actor,
		actor,
		now,
	)
	if err != nil {
		return Result{}, err
	}
	var attemptID uuid.UUID
	bodyHash := ""
	if cmd.IdempotencyKey != nil {
		bodyHash = creationBodyHash(cmd)
		attemptID = uc.ids.NewUUID()
	}
	state := &createState{
		attemptID: attemptID,
		actor:     actor,
		bodyHash:  bodyHash,
		cmd:       cmd,
		id:        id,
		levelID:   levelID,
		now:       now,
		slug:      slug,
		typeID:    typeID,
		version:   version,
		versionID: versionID,
	}
	err = uc.transactions.Within(ctx, func(ctx context.Context) error {
		return uc.createInTransaction(ctx, state)
	})
	if err != nil {
		return Result{}, err
	}
	if state.replayed != nil {
		log.Info(
			"article creation replayed",
			zap.String("stage", "create_replay"),
			zap.String("actor_id", actor.String()),
			zap.String("article_id", state.replayed.Article.ID().String()),
		)
		return *state.replayed, nil
	}
	log.Info(
		"article created",
		zap.String("stage", "create_complete"),
		zap.String("actor_id", actor.String()),
		zap.String("article_id", state.article.ID().String()),
		zap.String("version_id", state.version.ID().String()),
	)
	return Result{Article: state.article, Version: state.version}, nil
}
