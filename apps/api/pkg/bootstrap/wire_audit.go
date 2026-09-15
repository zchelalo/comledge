package bootstrap

import (
	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	articlepg "github.com/zchelalo/comledge/apps/api/internal/modules/article/adapters/persistence/postgres"
	articleauthorize "github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	audithttp "github.com/zchelalo/comledge/apps/api/internal/modules/audit/adapters/http/v1"
	auditpg "github.com/zchelalo/comledge/apps/api/internal/modules/audit/adapters/persistence/postgres"
	"github.com/zchelalo/comledge/apps/api/internal/modules/audit/application/listbyentity"
	"github.com/zchelalo/comledge/apps/api/internal/modules/audit/ports"
	userpg "github.com/zchelalo/comledge/apps/api/internal/modules/user/adapters/persistence/postgres"
	userauthorize "github.com/zchelalo/comledge/apps/api/internal/modules/user/application/authorize"
)

func newAuditStore(deps dependencies) ports.AuditStore {
	return auditpg.NewAuditRepository(deps.db)
}

func wireAudit(deps dependencies, mdw *middleware.Middleware, cfg Config) *audithttp.Router {
	auditStore := newAuditStore(deps)
	articles := articlepg.NewArticleRepository(deps.db)
	catalog := articlepg.NewCatalogRepository(deps.db)
	articleChecker := articleauthorize.NewChecker(articlepg.NewAuthorizationReader(deps.db))
	userChecker := userauthorize.NewChecker(userpg.NewGrantRepository(deps.db))
	authorizer := NewAuditAuthorizer(articles, catalog, articleChecker, userChecker)
	return audithttp.NewRouter(listbyentity.New(auditStore, authorizer), int32(cfg.PaginatorLimitDefault), mdw)
}
