package bootstrap

import (
	"time"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	exportadapter "github.com/zchelalo/comledge/apps/api/internal/modules/article/adapters/export"
	articlehttp "github.com/zchelalo/comledge/apps/api/internal/modules/article/adapters/http/v1"
	articlepg "github.com/zchelalo/comledge/apps/api/internal/modules/article/adapters/persistence/postgres"
	articleauthorize "github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/contribute"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/markabandoned"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/purgefile"
)

// storageDeletionGrace delays the first object deletion after a manual file
// deletion, so a signed upload URL that was already issued cannot recreate the
// object after it is removed.
const storageDeletionGrace = 15 * time.Minute

// articleWiring holds the composed repositories and adapters shared by the
// article use-case builders.
type articleWiring struct {
	articles             *articlepg.ArticleRepository
	versions             *articlepg.VersionRepository
	catalog              *articlepg.CatalogRepository
	sections             *articlepg.SectionRepository
	permissionStore      *articlepg.PermissionRepository
	permissionReferences *articlepg.PermissionReferenceRepository
	userReferences       *articlepg.UserReferenceRepository
	roleReferences       *articlepg.RoleReferenceRepository
	files                *articlepg.FileRepository
	externalLinks        *articlepg.ExternalLinkRepository
	contributors         *articlepg.ContributorRepository
	creationAttempts     *articlepg.CreationAttemptRepository
	directory            *articlepg.DirectoryRepository
	authorizer           *articleauthorize.Checker
	audit                *contribute.Appender
	exporter             *exportadapter.Exporter
	deps                 dependencies
	cfg                  Config
}

func wireArticle(
	deps dependencies,
	mdw *middleware.Middleware,
	cfg Config,
) (*articlehttp.Router, *markabandoned.UseCase, *purgefile.UseCase) {
	articles := articlepg.NewArticleRepository(deps.db)
	versions := articlepg.NewVersionRepository(deps.db)
	catalog := articlepg.NewCatalogRepository(deps.db)
	sections := articlepg.NewSectionRepository(deps.db)
	permissionStore := articlepg.NewPermissionRepository(deps.db)
	permissionReferences := articlepg.NewPermissionReferenceRepository(deps.db)
	userReferences := articlepg.NewUserReferenceRepository(deps.db)
	roleReferences := articlepg.NewRoleReferenceRepository(deps.db)
	files := articlepg.NewFileRepository(deps.db)
	externalLinks := articlepg.NewExternalLinkRepository(deps.db)
	contributors := articlepg.NewContributorRepository(deps.db)
	creationAttempts := articlepg.NewCreationAttemptRepository(deps.db)
	directory := articlepg.NewDirectoryRepository(deps.db)
	authorizer := articleauthorize.NewChecker(articlepg.NewAuthorizationReader(deps.db))
	audit := contribute.New(NewArticleAuditAppender(newAuditStore(deps), deps.ids), contributors)
	exporter := exportadapter.NewWithFiles(files, deps.storage, cfg.StorageMaxUploadBytes)

	wiring := articleWiring{
		articles:             articles,
		versions:             versions,
		catalog:              catalog,
		sections:             sections,
		permissionStore:      permissionStore,
		permissionReferences: permissionReferences,
		userReferences:       userReferences,
		roleReferences:       roleReferences,
		files:                files,
		externalLinks:        externalLinks,
		contributors:         contributors,
		creationAttempts:     creationAttempts,
		directory:            directory,
		authorizer:           authorizer,
		audit:                audit,
		exporter:             exporter,
		deps:                 deps,
		cfg:                  cfg,
	}

	useCases := articlehttp.UseCases{}
	wireArticleContentUseCases(&useCases, wiring)
	wireArticleResourceUseCases(&useCases, wiring)
	wireArticleCatalogUseCases(&useCases, wiring)
	wireArticlePermissionUseCases(&useCases, wiring)
	cleanup := markabandoned.New(
		cfg.AbandonedUploadTTL,
		cfg.InlineImageOrphanTTL,
		cfg.AbandonedUploadBatchSize,
		articles,
		files,
		versions,
		deps.storage,
		deps.transactions,
		deps.clock,
	)
	purge := purgefile.New(
		cfg.AbandonedUploadBatchSize,
		files,
		deps.storage,
		deps.clock,
	)
	return articlehttp.NewRouter(articlehttp.NewHandler(useCases, int32(cfg.PaginatorLimitDefault)), mdw),
		cleanup,
		purge
}
