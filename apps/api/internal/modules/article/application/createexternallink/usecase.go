package createexternallink

import (
	"context"
	"encoding/json"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/filecommon"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/linkcommon"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/clock"
	"github.com/zchelalo/comledge/apps/api/internal/shared/idgen"
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
	"go.uber.org/zap"
)

type UseCase struct {
	articles     ports.ArticleStore
	links        ports.ExternalLinkStore
	catalog      ports.CatalogStore
	authorizer   *authorize.Checker
	audit        ports.AuditAppender
	transactions tx.Manager
	ids          idgen.Generator
	clock        clock.Clock
}

func New(
	articles ports.ArticleStore,
	links ports.ExternalLinkStore,
	catalog ports.CatalogStore,
	authorizer *authorize.Checker,
	audit ports.AuditAppender,
	transactions tx.Manager,
	ids idgen.Generator,
	clock clock.Clock,
) *UseCase {
	return &UseCase{
		articles:     articles,
		links:        links,
		catalog:      catalog,
		authorizer:   authorizer,
		audit:        audit,
		transactions: transactions,
		ids:          ids,
		clock:        clock,
	}
}

func (useCase *UseCase) Execute(
	ctx context.Context,
	command Command,
) (domain.ArticleExternalLink, error) {
	log := middleware.LoggerFrom(ctx)
	label, value, err := linkcommon.Normalize(command.Label, command.URL)
	if err != nil {
		log.Warn(
			"invalid article external link",
			zap.String("stage", "validate_link"),
			zap.Error(err),
		)
		return domain.ArticleExternalLink{}, err
	}
	actor, err := domain.NewUserID(command.ActorID)
	if err != nil {
		return domain.ArticleExternalLink{}, err
	}
	articleID, err := domain.NewArticleID(command.ArticleID)
	if err != nil {
		return domain.ArticleExternalLink{}, err
	}
	linkID, err := domain.NewArticleExternalLinkID(useCase.ids.NewUUID())
	if err != nil {
		return domain.ArticleExternalLink{}, err
	}
	now := useCase.clock.Now().UTC()
	link := domain.NewArticleExternalLink(
		linkID,
		articleID,
		label,
		value,
		actor,
		now,
	)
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
		if err := useCase.links.Create(ctx, link); err != nil {
			return err
		}
		metadata, _ := json.Marshal(map[string]any{
			"link_id": link.ID().UUID(),
			"label":   link.Label(),
			"url":     link.URL(),
		})
		entityID := articleID.UUID()
		return useCase.audit.Append(
			ctx,
			ports.AuditEvent{
				ActorID:    actor,
				Action:     "article.external_link_created",
				EntityType: "article",
				EntityID:   &entityID,
				Metadata:   metadata,
				CreatedAt:  now,
			},
		)
	})
	if err != nil {
		middleware.LogFailure(
			log,
			err,
			"failed to create article external link",
			zap.String("stage", "create_link"),
			zap.String("article_id", articleID.String()),
		)
		return domain.ArticleExternalLink{}, err
	}
	log.Info(
		"article external link created",
		zap.String("article_id", articleID.String()),
		zap.String("link_id", link.ID().String()),
	)
	return link, nil
}
