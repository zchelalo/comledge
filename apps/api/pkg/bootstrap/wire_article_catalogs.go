package bootstrap

import (
	articlehttp "github.com/zchelalo/comledge/apps/api/internal/modules/article/adapters/http/v1"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/createlevel"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/createsection"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/createtype"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/deletelevel"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/deletesection"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/deletetype"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/getlevel"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/getlevelbykey"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/getsection"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/getsectionbyslug"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/gettype"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/gettypebykey"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listallsections"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listarticleacl"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listarticlelevelacl"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listarticletypeacl"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listdirectory"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listlevels"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listsections"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listtypes"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/updatelevel"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/updatesection"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/updatetype"
)

func wireArticleCatalogUseCases(useCases *articlehttp.UseCases, w articleWiring) {
	useCases.CreateType = createtype.New(
		w.catalog,
		w.authorizer,
		w.audit,
		w.deps.transactions,
		w.deps.ids,
		w.deps.clock,
	)
	useCases.GetType = gettype.New(w.catalog, w.authorizer)
	useCases.GetTypeByKey = gettypebykey.New(w.catalog, w.authorizer)
	useCases.ListTypes = listtypes.New(w.catalog, w.authorizer)
	useCases.UpdateType = updatetype.New(
		w.catalog,
		w.authorizer,
		w.audit,
		w.deps.transactions,
		w.deps.clock,
	)
	useCases.DeleteType = deletetype.New(
		w.catalog,
		w.authorizer,
		w.audit,
		w.deps.transactions,
		w.deps.clock,
	)
	useCases.CreateLevel = createlevel.New(
		w.catalog,
		w.authorizer,
		w.audit,
		w.deps.transactions,
		w.deps.ids,
		w.deps.clock,
	)
	useCases.GetLevel = getlevel.New(w.catalog, w.authorizer)
	useCases.GetLevelByKey = getlevelbykey.New(w.catalog, w.authorizer)
	useCases.ListLevels = listlevels.New(w.catalog, w.authorizer)
	useCases.UpdateLevel = updatelevel.New(
		w.catalog,
		w.authorizer,
		w.audit,
		w.deps.transactions,
		w.deps.clock,
	)
	useCases.DeleteLevel = deletelevel.New(
		w.catalog,
		w.authorizer,
		w.audit,
		w.deps.transactions,
		w.deps.clock,
	)
	useCases.CreateSection = createsection.New(
		w.sections,
		w.authorizer,
		w.audit,
		w.deps.transactions,
		w.deps.ids,
		w.deps.clock,
	)
	useCases.GetSection = getsection.New(w.sections, w.authorizer)
	useCases.GetSectionBySlug = getsectionbyslug.New(
		w.sections,
		w.authorizer,
	)
	useCases.ListAllSections = listallsections.New(
		w.sections,
		w.authorizer,
	)
	useCases.ListSections = listsections.New(
		w.sections,
		w.authorizer,
	)
	useCases.UpdateSection = updatesection.New(
		w.sections,
		w.authorizer,
		w.audit,
		w.deps.transactions,
		w.deps.clock,
	)
	useCases.DeleteSection = deletesection.New(
		w.sections,
		w.authorizer,
		w.audit,
		w.deps.transactions,
		w.deps.clock,
	)
	useCases.ListDirectory = listdirectory.New(
		w.articles,
		w.catalog,
		w.directory,
		w.authorizer,
	)
	useCases.ListArticleACL = listarticleacl.New(w.articles, w.catalog, w.permissionStore, w.authorizer)
	useCases.ListArticleTypeACL = listarticletypeacl.New(w.catalog, w.permissionStore, w.authorizer)
	useCases.ListArticleLevelACL = listarticlelevelacl.New(w.catalog, w.permissionStore, w.authorizer)
}
