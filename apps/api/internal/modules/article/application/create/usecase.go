package create

import (
	"context"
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

type UseCase struct {
	articles     ports.ArticleStore
	versions     ports.VersionStore
	types        ports.CatalogStore
	sections     ports.SectionStore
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
	if _, err = uc.types.ArticleTypeByID(ctx, typeID); err != nil {
		return Result{}, err
	}
	if _, err = uc.types.ArticleLevelByID(ctx, levelID); err != nil {
		return Result{}, err
	}
	if err = uc.authorizer.CheckTypeLevel(ctx, actor, typeID, levelID, permissions.ArticleCreate); err != nil {
		log.Warn(
			"article creation denied",
			zap.String("stage", "authorize"),
			zap.String("actor_id", actor.String()),
			zap.String("permission", permissions.ArticleCreate),
		)
		return Result{}, err
	}
	var section *domain.SectionID
	if cmd.SectionID != nil {
		value, e := domain.NewSectionID(*cmd.SectionID)
		if e != nil {
			return Result{}, e
		}
		if _, e = uc.sections.ByID(ctx, value); e != nil {
			return Result{}, e
		}
		section = &value
	}
	now := uc.clock.Now()
	article := domain.NewArticle(id, slug, typeID, levelID, section, actor, actor, now)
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
	err = uc.transactions.Within(ctx, func(ctx context.Context) error {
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
	log.Info(
		"article created",
		zap.String("stage", "create_complete"),
		zap.String("actor_id", actor.String()),
		zap.String("article_id", article.ID().String()),
		zap.String("version_id", version.ID().String()),
	)
	return Result{Article: article, Version: version}, nil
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
