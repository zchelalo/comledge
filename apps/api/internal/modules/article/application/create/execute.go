package create

import (
	"context"
	"errors"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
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

type createState struct {
	cmd       Command
	actor     domain.UserID
	id        domain.ArticleID
	slug      domain.Slug
	typeID    domain.ArticleTypeID
	levelID   domain.ArticleLevelID
	now       time.Time
	versionID domain.VersionID
	version   domain.Version
	article   domain.Article
	attemptID uuid.UUID
	bodyHash  string
	replayed  *Result
}

func (uc *UseCase) createInTransaction(
	ctx context.Context,
	state *createState,
) error {
	log := middleware.LoggerFrom(ctx)
	var err error
	if state.cmd.IdempotencyKey != nil {
		reserved, reserveErr := uc.attempts.Reserve(ctx, ports.CreationAttempt{
			ID:        state.attemptID,
			ActorID:   state.actor.UUID(),
			Key:       *state.cmd.IdempotencyKey,
			BodyHash:  state.bodyHash,
			ArticleID: state.id.UUID(),
			VersionID: state.versionID.UUID(),
		})
		if reserveErr != nil {
			return reserveErr
		}
		if !reserved {
			existing, findErr := uc.attempts.ByActorAndKey(
				ctx,
				state.actor.UUID(),
				*state.cmd.IdempotencyKey,
			)
			if findErr != nil {
				// The reservation exists but its row is unreadable: the original
				// response cannot be replayed, so keep the key and report the
				// same outcome as an attempt without a snapshot.
				if errors.Is(findErr, ports.ErrCreationAttemptNotFound) {
					return ErrIdempotencyResultUnavailable
				}
				return findErr
			}
			if existing.BodyHash != state.bodyHash {
				return ErrIdempotencyConflict
			}
			if len(existing.ResultSnapshot) == 0 {
				return ErrIdempotencyResultUnavailable
			}
			stored, decodeErr := decodeCreationSnapshot(existing.ResultSnapshot)
			if decodeErr != nil {
				return decodeErr
			}
			if stored.Article.ID().UUID() != existing.ArticleID ||
				stored.Version.ID().UUID() != existing.VersionID {
				return ErrIdempotencyResultUnavailable
			}
			replayedArticle, loadErr := uc.articles.ByID(ctx, stored.Article.ID())
			if loadErr != nil {
				return loadErr
			}
			replayedType, typeErr := uc.types.ArticleTypeByID(
				ctx,
				replayedArticle.ArticleTypeID(),
			)
			if typeErr != nil {
				return typeErr
			}
			if visErr := uc.authorizer.CheckVisibleArticle(
				ctx,
				state.actor,
				replayedArticle,
				replayedType,
				permissions.ArticleView,
			); visErr != nil {
				return visErr
			}
			state.replayed = &stored
			return nil
		}
	}
	// A replay is authorized by the current visibility of the stored article,
	// not by the permission to create a new one. These checks only run when a
	// new article is actually being created.
	if _, err = uc.types.ArticleTypeByID(ctx, state.typeID); err != nil {
		return err
	}
	if _, err = uc.types.ArticleLevelByID(ctx, state.levelID); err != nil {
		return err
	}
	if err = uc.authorizer.CheckTypeLevel(ctx, state.actor, state.typeID, state.levelID, permissions.ArticleCreate); err != nil {
		log.Warn(
			"article creation denied",
			zap.String("stage", "authorize"),
			zap.String("actor_id", state.actor.String()),
			zap.String("permission", permissions.ArticleCreate),
		)
		return err
	}
	var section *domain.SectionID
	if state.cmd.SectionID != nil {
		value, sectionErr := domain.NewSectionID(*state.cmd.SectionID)
		if sectionErr != nil {
			return sectionErr
		}
		if _, sectionErr = uc.sections.ByID(ctx, value); sectionErr != nil {
			return sectionErr
		}
		section = &value
	}
	state.article = domain.NewArticle(state.id, state.slug, state.typeID, state.levelID, section, state.actor, state.actor, state.now)
	if err = uc.articles.Create(ctx, state.article); err != nil {
		middleware.LogFailure(
			log,
			err,
			"failed to create article",
			zap.String("stage", "create_article"),
			zap.String("actor_id", state.actor.String()),
		)
		return err
	}
	if err = uc.versions.Create(ctx, state.version); err != nil {
		middleware.LogFailure(
			log,
			err,
			"failed to create article version",
			zap.String("stage", "create_version"),
			zap.String("article_id", state.article.ID().String()),
		)
		return err
	}
	if err = state.article.SetDraftVersion(state.versionID, state.now); err != nil {
		return err
	}
	if err = uc.articles.Update(ctx, state.article); err != nil {
		middleware.LogFailure(
			log,
			err,
			"failed to set article draft",
			zap.String("stage", "set_draft_version"),
			zap.String("article_id", state.article.ID().String()),
		)
		return err
	}
	if state.cmd.IdempotencyKey != nil {
		snapshot, encodeErr := encodeCreationSnapshot(state.article, state.version)
		if encodeErr != nil {
			return encodeErr
		}
		if err = uc.attempts.SetResultSnapshot(
			ctx,
			state.actor.UUID(),
			*state.cmd.IdempotencyKey,
			snapshot,
		); err != nil {
			return err
		}
	}
	if err = uc.audit.Append(ctx, ports.AuditEvent{
		ActorID:    state.actor,
		Action:     "article.created",
		EntityType: "article",
		EntityID:   ptrUUID(state.article.ID().UUID()),
		CreatedAt:  state.now,
	}); err != nil {
		middleware.LogFailure(
			log,
			err,
			"failed to append article audit",
			zap.String("stage", "append_audit"),
			zap.String("article_id", state.article.ID().String()),
		)
		return err
	}
	return nil
}
