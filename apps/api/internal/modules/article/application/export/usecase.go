package exportarticle

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/clock"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
)

var ErrInvalidExportFormat = apperror.New(
	apperror.InvalidArgument,
	"invalid_export_format",
	"format must be markdown, plain_text, or pdf",
)

type UseCase struct {
	articles     ports.ArticleStore
	versions     ports.VersionStore
	catalog      ports.CatalogStore
	contributors ports.ContributorStore
	authorizer   *authorize.Checker
	exporter     ports.Exporter
	audit        ports.AuditAppender
	clock        clock.Clock
}

func New(
	articles ports.ArticleStore,
	versions ports.VersionStore,
	catalog ports.CatalogStore,
	contributors ports.ContributorStore,
	authorizer *authorize.Checker,
	exporter ports.Exporter,
	audit ports.AuditAppender,
	clock clock.Clock,
) *UseCase {
	return &UseCase{
		articles:     articles,
		versions:     versions,
		catalog:      catalog,
		contributors: contributors,
		authorizer:   authorizer,
		exporter:     exporter,
		audit:        audit,
		clock:        clock,
	}
}

func (uc *UseCase) Execute(ctx context.Context, cmd Command) (ports.ExportedFile, error) {
	if !cmd.Format.Valid() {
		return ports.ExportedFile{}, ErrInvalidExportFormat
	}
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return ports.ExportedFile{}, err
	}
	articleID, err := domain.NewArticleID(cmd.ArticleID)
	if err != nil {
		return ports.ExportedFile{}, err
	}
	article, err := uc.articles.ByID(ctx, articleID)
	if err != nil {
		return ports.ExportedFile{}, err
	}
	articleType, err := uc.catalog.ArticleTypeByID(ctx, article.ArticleTypeID())
	if err != nil {
		return ports.ExportedFile{}, err
	}
	if err = uc.authorizer.CheckVisibleArticle(ctx, actor, article, articleType, permissions.ArticleView); err != nil {
		return ports.ExportedFile{}, err
	}
	if err = uc.authorizer.CheckVisibleArticle(ctx, actor, article, articleType, permissions.ArticleExport); err != nil {
		return ports.ExportedFile{}, err
	}

	versionID := article.PublishedVersionID()
	if draftID := article.DraftVersionID(); draftID != nil {
		if !articleType.RequiresPublication() {
			versionID = draftID
		} else {
			err = uc.authorizer.CheckVisibleArticle(ctx, actor, article, articleType, permissions.ArticleEdit)
			if err == nil {
				versionID = draftID
			} else if !errors.Is(err, authorize.ErrForbidden) {
				return ports.ExportedFile{}, err
			}
		}
	}
	if versionID == nil {
		return ports.ExportedFile{}, ports.ErrVersionNotFound
	}
	version, err := uc.versions.ByID(ctx, *versionID)
	if err != nil {
		return ports.ExportedFile{}, err
	}
	if version.ArticleID() != article.ID() {
		return ports.ExportedFile{}, ports.ErrVersionNotFound
	}

	options := exportOptions(cmd.Language, cmd.Timezone)
	if cmd.Format != domain.ExportFormatPlainText {
		contributors, contributorErr := uc.contributors.ListByArticle(ctx, article.ID())
		if contributorErr != nil {
			return ports.ExportedFile{}, contributorErr
		}
		userIDs := make([]domain.UserID, 0, len(contributors))
		for _, contributor := range contributors {
			userIDs = append(userIDs, contributor.UserID())
		}
		emails, contributorErr := uc.contributors.EmailsByUserIDs(ctx, userIDs)
		if contributorErr != nil {
			return ports.ExportedFile{}, contributorErr
		}
		options.Contributors = make([]string, 0, len(contributors))
		for _, contributor := range contributors {
			label := emails[contributor.UserID()]
			if label == "" {
				label = contributor.UserID().String()
			}
			options.Contributors = append(options.Contributors, label)
		}
	}

	file, err := uc.exporter.Export(ctx, article, version, cmd.Format, options)
	if err != nil {
		return ports.ExportedFile{}, err
	}
	metadata, err := json.Marshal(map[string]any{"format": cmd.Format, "version_id": version.ID().UUID()})
	if err != nil {
		return ports.ExportedFile{}, err
	}
	entityID := article.ID().UUID()
	err = uc.audit.Append(
		ctx,
		ports.AuditEvent{
			ActorID:    actor,
			Action:     "article.exported",
			EntityType: "article",
			EntityID:   &entityID,
			Metadata:   metadata,
			CreatedAt:  uc.clock.Now(),
		},
	)
	if err != nil {
		return ports.ExportedFile{}, err
	}
	return file, nil
}
