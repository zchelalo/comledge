package archive

import (
	"context"
	"encoding/json"
	"sort"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/clock"
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
	"go.uber.org/zap"
)

type UseCase struct {
	articles     ports.ArticleStore
	versions     ports.VersionStore
	catalog      ports.CatalogStore
	authorizer   *authorize.Checker
	audit        ports.AuditAppender
	transactions tx.Manager
	clock        clock.Clock
}

func New(
	articles ports.ArticleStore,
	versions ports.VersionStore,
	catalog ports.CatalogStore,
	authorizer *authorize.Checker,
	audit ports.AuditAppender,
	transactions tx.Manager,
	clock clock.Clock,
) *UseCase {
	return &UseCase{
		articles:     articles,
		versions:     versions,
		catalog:      catalog,
		authorizer:   authorizer,
		audit:        audit,
		transactions: transactions,
		clock:        clock,
	}
}

func (uc *UseCase) Execute(ctx context.Context, cmd Command) error {
	log := middleware.LoggerFrom(ctx)
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return err
	}
	articleID, err := domain.NewArticleID(cmd.ArticleID)
	if err != nil {
		return err
	}
	now := uc.clock.Now()
	changed := false
	err = uc.transactions.Within(ctx, func(ctx context.Context) error {
		article, err := uc.articles.ByIDForUpdate(ctx, articleID)
		if err != nil {
			return err
		}
		articleType, err := uc.catalog.ArticleTypeByID(ctx, article.ArticleTypeID())
		if err != nil {
			return err
		}
		if err := uc.authorizer.CheckVisibleArticle(
			ctx,
			actor,
			article,
			articleType,
			permissions.ArticleArchive,
		); err != nil {
			return err
		}
		if article.IsArchived() {
			return nil
		}
		versionIDs := make([]domain.VersionID, 0, 2)
		if versionID := article.PublishedVersionID(); versionID != nil {
			versionIDs = append(versionIDs, *versionID)
		}
		if versionID := article.DraftVersionID(); versionID != nil &&
			(len(versionIDs) == 0 || *versionID != versionIDs[0]) {
			versionIDs = append(versionIDs, *versionID)
		}
		sort.Slice(versionIDs, func(i, j int) bool { return versionIDs[i].String() < versionIDs[j].String() })
		archivedVersions := make([]string, 0, len(versionIDs))
		for _, versionID := range versionIDs {
			version, err := uc.versions.ByIDForUpdate(ctx, versionID)
			if err != nil {
				return err
			}
			version.Archive(now)
			if err := uc.versions.Update(ctx, version); err != nil {
				return err
			}
			archivedVersions = append(archivedVersions, versionID.String())
		}
		article.Archive(now)
		if err := uc.articles.Update(ctx, article); err != nil {
			return err
		}
		changed = true
		id := article.ID().UUID()
		metadata, err := json.Marshal(struct {
			VersionIDs []string `json:"version_ids"`
		}{VersionIDs: archivedVersions})
		if err != nil {
			return err
		}
		return uc.audit.Append(ctx, ports.AuditEvent{
			ActorID:    actor,
			Action:     "article.archived",
			EntityType: "article",
			EntityID:   &id,
			Metadata:   metadata,
			CreatedAt:  now,
		})
	})
	if err != nil {
		middleware.LogFailure(
			log,
			err,
			"failed to archive article",
			zap.String("stage", "archive_article"),
			zap.String("article_id", articleID.String()),
		)
		return err
	}
	if changed {
		log.Info(
			"article archived",
			zap.String("stage", "archive_article_complete"),
			zap.String("actor_id", actor.String()),
			zap.String("article_id", articleID.String()),
		)
	} else {
		log.Debug(
			"article already archived",
			zap.String("stage", "archive_article_noop"),
			zap.String("article_id", articleID.String()),
		)
	}
	return nil
}
