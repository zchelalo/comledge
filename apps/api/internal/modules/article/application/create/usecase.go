package create

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"strings"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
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

var ErrIdempotencyConflict = apperror.New(
	apperror.Conflict,
	"idempotency_conflict",
	"the idempotency key was reused with a different request body",
)

var ErrInvalidIdempotencyKey = apperror.New(
	apperror.InvalidArgument,
	"invalid_idempotency_key",
	"the idempotency key must be a UUID",
)

// ErrIdempotencyResultUnavailable is returned for attempts persisted before the
// immutable result snapshot existed. Returning the current, mutable version as
// if it were the original response could overwrite another editor's work, so the
// replay is refused and the client must check the article manually.
var ErrIdempotencyResultUnavailable = apperror.New(
	apperror.Conflict,
	"idempotency_result_unavailable",
	"the original creation response is not available for this idempotency key",
)

type UseCase struct {
	articles     ports.ArticleStore
	versions     ports.VersionStore
	types        ports.CatalogStore
	sections     ports.SectionStore
	attempts     ports.CreationAttemptStore
	authorizer   *authorize.Checker
	ids          idgen.Generator
	clock        clock.Clock
	audit        ports.AuditAppender
	transactions tx.Manager
}

func New(
	articles ports.ArticleStore,
	versions ports.VersionStore,
	types ports.CatalogStore,
	sections ports.SectionStore,
	attempts ports.CreationAttemptStore,
	authorizer *authorize.Checker,
	audit ports.AuditAppender,
	transactions tx.Manager,
	ids idgen.Generator,
	clock clock.Clock,
) *UseCase {
	return &UseCase{
		articles:     articles,
		versions:     versions,
		types:        types,
		sections:     sections,
		attempts:     attempts,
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
			log.Error(
				"failed to create article",
				zap.String("stage", "create_article"),
				zap.String("actor_id", actor.String()),
				zap.Error(err),
			)
			return err
		}
		if err = uc.versions.Create(ctx, version); err != nil {
			log.Error(
				"failed to create article version",
				zap.String("stage", "create_version"),
				zap.String("article_id", article.ID().String()),
				zap.Error(err),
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

func creationBodyHash(cmd Command) string {
	hash := sha256.New()
	write := func(value string) {
		_, _ = io.WriteString(hash, value)
		_, _ = hash.Write([]byte{0})
	}
	// The version tag keeps hashes comparable only within the same rule set.
	write("v1")
	write(cmd.Slug)
	write(cmd.ArticleTypeID.String())
	write(cmd.ArticleLevelID.String())
	if cmd.SectionID != nil {
		write(cmd.SectionID.String())
	} else {
		write("")
	}
	write(cmd.Title)
	_, _ = hash.Write(canonicalJSON(cmd.ContentJSON))
	_, _ = hash.Write([]byte{0})
	write(cmd.ContentText)
	return hex.EncodeToString(hash.Sum(nil))
}

// canonicalJSON re-encodes a JSON document so that equivalent serializations
// (key order, whitespace, number formatting) hash identically. Object keys are
// sorted by encoding/json and UseNumber avoids float precision loss.
func canonicalJSON(raw json.RawMessage) []byte {
	if len(raw) == 0 {
		return []byte{}
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return raw
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return raw
	}
	return encoded
}

func invalidSlug(err error) error {
	return apperror.Wrap(
		"article.Create",
		apperror.InvalidArgument,
		"invalid_slug",
		"invalid article slug",
		err,
	)
}

func newArticleSlug(value string) (domain.Slug, error) {
	slug, err := domain.NewSlug(value)
	if err != nil {
		return domain.Slug{}, invalidSlug(err)
	}
	if strings.EqualFold(slug.String(), "new") || strings.ContainsAny(slug.String(), "/?#") {
		return domain.Slug{}, invalidSlug(domain.ErrInvalidSlug)
	}
	if _, parseErr := uuid.Parse(slug.String()); parseErr == nil {
		return domain.Slug{}, invalidSlug(domain.ErrInvalidSlug)
	}
	return slug, nil
}

func ptrUUID(value uuid.UUID) *uuid.UUID { return &value }
