package create

import (
	"context"
	"errors"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
	"go.uber.org/zap"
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
		return Result{}, err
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
	var article domain.Article
	var attemptID uuid.UUID
	bodyHash := ""
	if cmd.IdempotencyKey != nil {
		bodyHash = creationBodyHash(cmd)
		attemptID = uc.ids.NewUUID()
	}
	var replayed *Result
	err = uc.transactions.Within(ctx, func(ctx context.Context) error {
		if cmd.IdempotencyKey != nil {
			reserved, reserveErr := uc.attempts.Reserve(ctx, ports.CreationAttempt{
				ID:        attemptID,
				ActorID:   actor.UUID(),
				Key:       *cmd.IdempotencyKey,
				BodyHash:  bodyHash,
				ArticleID: id.UUID(),
				VersionID: versionID.UUID(),
			})
			if reserveErr != nil {
				return reserveErr
			}
			if !reserved {
				existing, findErr := uc.attempts.ByActorAndKey(
					ctx,
					actor.UUID(),
					*cmd.IdempotencyKey,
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
				if existing.BodyHash != bodyHash {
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
					actor,
					replayedArticle,
					replayedType,
					permissions.ArticleView,
				); visErr != nil {
					return visErr
				}
				replayed = &stored
				return nil
			}
		}
		// A replay is authorized by the current visibility of the stored article,
		// not by the permission to create a new one. These checks only run when a
		// new article is actually being created.
		if _, err = uc.types.ArticleTypeByID(ctx, typeID); err != nil {
			return err
		}
		if _, err = uc.types.ArticleLevelByID(ctx, levelID); err != nil {
			return err
		}
		if err = uc.authorizer.CheckTypeLevel(ctx, actor, typeID, levelID, permissions.ArticleCreate); err != nil {
			log.Warn(
				"article creation denied",
				zap.String("stage", "authorize"),
				zap.String("actor_id", actor.String()),
				zap.String("permission", permissions.ArticleCreate),
			)
			return err
		}
		var section *domain.SectionID
		if cmd.SectionID != nil {
			value, sectionErr := domain.NewSectionID(*cmd.SectionID)
			if sectionErr != nil {
				return sectionErr
			}
			if _, sectionErr = uc.sections.ByID(ctx, value); sectionErr != nil {
				return sectionErr
			}
			section = &value
		}
		article = domain.NewArticle(id, slug, typeID, levelID, section, actor, actor, now)
		if err = uc.articles.Create(ctx, article); err != nil {
			middleware.LogFailure(
				log,
				err,
				"failed to create article",
				zap.String("stage", "create_article"),
				zap.String("actor_id", actor.String()),
			)
			return err
		}
		if err = uc.versions.Create(ctx, version); err != nil {
			middleware.LogFailure(
				log,
				err,
				"failed to create article version",
				zap.String("stage", "create_version"),
				zap.String("article_id", article.ID().String()),
			)
			return err
		}
		if err = article.SetDraftVersion(versionID, now); err != nil {
			return err
		}
		if err = uc.articles.Update(ctx, article); err != nil {
			log.Error(
				"failed to set article draft",
				zap.String("stage", "set_draft_version"),
				zap.String("article_id", article.ID().String()),
				zap.Error(err),
			)
			return err
		}
		if cmd.IdempotencyKey != nil {
			snapshot, encodeErr := encodeCreationSnapshot(article, version)
			if encodeErr != nil {
				return encodeErr
			}
			if err = uc.attempts.SetResultSnapshot(
				ctx,
				actor.UUID(),
				*cmd.IdempotencyKey,
				snapshot,
			); err != nil {
				return err
			}
		}
		if err = uc.audit.Append(ctx, ports.AuditEvent{
			ActorID:    actor,
			Action:     "article.created",
			EntityType: "article",
			EntityID:   ptrUUID(article.ID().UUID()),
			CreatedAt:  now,
		}); err != nil {
			log.Error(
				"failed to append article audit",
				zap.String("stage", "append_audit"),
				zap.String("article_id", article.ID().String()),
				zap.Error(err),
			)
			return err
		}
		return nil
	})
	if err != nil {
		return Result{}, err
	}
	if replayed != nil {
		log.Info(
			"article creation replayed",
			zap.String("stage", "create_replay"),
			zap.String("actor_id", actor.String()),
			zap.String("article_id", replayed.Article.ID().String()),
		)
		return *replayed, nil
	}
	log.Info(
		"article created",
		zap.String("stage", "create_complete"),
		zap.String("actor_id", actor.String()),
		zap.String("article_id", article.ID().String()),
		zap.String("version_id", version.ID().String()),
	)
	return Result{Article: article, Version: version}, nil
}
