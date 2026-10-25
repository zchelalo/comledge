package get

import (
	"context"
	"errors"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/clock"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
	"go.uber.org/zap"
)

type UseCase struct {
	articles           ports.ArticleStore
	versions           ports.VersionStore
	catalog            ports.CatalogStore
	contributors       ports.ContributorStore
	sections           ports.SectionPathStore
	authorizer         *authorize.Checker
	attachmentMaxBytes int64
	clock              clock.Clock
}

func New(
	articles ports.ArticleStore,
	versions ports.VersionStore,
	catalog ports.CatalogStore,
	contributors ports.ContributorStore,
	sections ports.SectionPathStore,
	authorizer *authorize.Checker,
	attachmentMaxBytes int64,
	clock clock.Clock,
) *UseCase {
	return &UseCase{
		articles:           articles,
		versions:           versions,
		catalog:            catalog,
		contributors:       contributors,
		sections:           sections,
		authorizer:         authorizer,
		attachmentMaxBytes: attachmentMaxBytes,
		clock:              clock,
	}
}

type Result struct {
	Article            domain.Article
	Version            domain.Version
	Contributors       []domain.Contributor
	ContributorLabels  map[domain.UserID]string
	OwnerLabel         string
	ArticleType        domain.ArticleType
	ArticleLevel       domain.ArticleLevel
	SectionPath        []domain.Section
	Capabilities       []string
	AttachmentMaxBytes int64
}

func (uc *UseCase) Execute(ctx context.Context, cmd Command) (Result, error) {
	log := middleware.LoggerFrom(ctx)
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		log.Warn("invalid article actor", zap.String("stage", "validate_input"))
		return Result{}, err
	}
	var article domain.Article
	if cmd.Slug != "" {
		slug, slugErr := domain.NewSlug(cmd.Slug)
		if slugErr != nil {
			return Result{}, ports.ErrArticleNotFound
		}
		article, err = uc.articles.BySlug(ctx, slug)
	} else {
		articleID, idErr := domain.NewArticleID(cmd.ArticleID)
		if idErr != nil {
			log.Warn(
				"invalid article id",
				zap.String("stage", "validate_input"),
				zap.String("actor_id", actor.String()),
			)
			return Result{}, idErr
		}
		article, err = uc.articles.ByID(ctx, articleID)
	}
	if err != nil {
		return Result{}, err
	}
	articleType, err := uc.catalog.ArticleTypeByID(ctx, article.ArticleTypeID())
	if err != nil {
		return Result{}, err
	}
	capabilities, err := uc.authorizer.EffectiveArticleCapabilities(
		ctx,
		actor,
		article,
		articleType,
		[]string{
			permissions.ArticleEdit,
			permissions.ArticlePublish,
			permissions.ArticleArchive,
			permissions.ArticleDelete,
			permissions.ArticleManagePermissions,
			permissions.ArticleReassignOwner,
			permissions.ArticleExport,
		},
	)
	if err != nil {
		return Result{}, err
	}

	versionID := article.PublishedVersionID()
	if draftID := article.DraftVersionID(); draftID != nil {
		if !articleType.RequiresPublication() || hasCapability(capabilities, permissions.ArticleEdit) {
			versionID = draftID
		}
	}
	if versionID == nil {
		return Result{}, ports.ErrArticleNotFound
	}
	version, err := uc.versions.ByID(ctx, *versionID)
	if err != nil {
		if errors.Is(err, ports.ErrVersionNotFound) {
			return Result{}, ports.ErrArticleNotFound
		}
		return Result{}, err
	}
	if version.ArticleID() != article.ID() {
		return Result{}, ports.ErrVersionNotFound
	}
	contributors, err := uc.contributors.ListByArticle(ctx, article.ID())
	if err != nil {
		return Result{}, err
	}
	userIDs := []domain.UserID{article.OwnerID()}
	for _, contributor := range contributors {
		userIDs = append(userIDs, contributor.UserID())
	}
	labels, err := uc.contributors.LabelsByUserIDs(ctx, userIDs)
	if err != nil {
		return Result{}, err
	}
	articleLevel, err := uc.catalog.ArticleLevelByID(ctx, article.ArticleLevelID())
	if err != nil {
		if errors.Is(err, ports.ErrArticleLevelNotFound) {
			articleLevel = domain.NewArticleLevel(
				article.ArticleLevelID(),
				"",
				"",
				"",
				0,
				article.UpdatedAt(),
			)
		} else {
			return Result{}, err
		}
	}
	var sectionPath []domain.Section
	if sectionID := article.SectionID(); sectionID != nil {
		sectionPath, err = uc.sections.Path(ctx, *sectionID)
		if err != nil {
			return Result{}, err
		}
	}
	return Result{
		Article:            article,
		Version:            version,
		Contributors:       contributors,
		ContributorLabels:  labels,
		OwnerLabel:         labels[article.OwnerID()],
		ArticleType:        articleType,
		ArticleLevel:       articleLevel,
		SectionPath:        sectionPath,
		Capabilities:       capabilities,
		AttachmentMaxBytes: uc.attachmentMaxBytes,
	}, nil
}

func hasCapability(values []string, expected string) bool {
	for _, value := range values {
		if value == expected {
			return true
		}
	}
	return false
}
