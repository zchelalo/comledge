package bootstrap

import (
	articlehttp "github.com/zchelalo/comledge/apps/api/internal/modules/article/adapters/http/v1"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/archive"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/create"
	articledelete "github.com/zchelalo/comledge/apps/api/internal/modules/article/application/delete"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/edit"
	exportarticle "github.com/zchelalo/comledge/apps/api/internal/modules/article/application/export"
	articleget "github.com/zchelalo/comledge/apps/api/internal/modules/article/application/get"
	articlelist "github.com/zchelalo/comledge/apps/api/internal/modules/article/application/list"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listcreateleveloptions"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listcreatetypeoptions"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listleveloptions"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listsectionoptions"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listtypeoptions"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/publish"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/reassignowner"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/rename"
)

func wireArticleContentUseCases(useCases *articlehttp.UseCases, w articleWiring) {
	useCases.ListTypeOptions = listtypeoptions.New(w.catalog)
	useCases.ListLevelOptions = listleveloptions.New(w.catalog)
	useCases.ListSectionOptions = listsectionoptions.New(w.sections)
	useCases.ListCreateTypeOptions = listcreatetypeoptions.New(
		w.catalog,
		w.authorizer,
	)
	useCases.ListCreateLevelOptions = listcreateleveloptions.New(
		w.catalog,
		w.authorizer,
	)
	useCases.Create = create.New(
		w.articles,
		w.versions,
		w.catalog,
		w.sections,
		w.creationAttempts,
		w.authorizer,
		w.audit,
		w.deps.transactions,
		w.deps.ids,
		w.deps.clock,
	)
	useCases.Get = articleget.New(
		w.articles,
		w.versions,
		w.catalog,
		w.contributors,
		w.sections,
		w.authorizer,
		w.cfg.AttachmentMaxBytes,
		w.deps.clock,
	)
	useCases.Edit = edit.New(
		w.articles,
		w.versions,
		w.files,
		w.catalog,
		w.authorizer,
		w.audit,
		w.deps.transactions,
		w.deps.ids,
		w.deps.clock,
	)
	useCases.Rename = rename.New(
		w.articles,
		w.versions,
		w.catalog,
		w.authorizer,
		w.audit,
		w.deps.transactions,
		w.deps.ids,
		w.deps.clock,
	)
	useCases.Publish = publish.New(
		w.articles,
		w.versions,
		w.files,
		w.catalog,
		w.authorizer,
		w.audit,
		w.deps.transactions,
		w.deps.ids,
		w.deps.clock,
	)
	useCases.Archive = archive.New(
		w.articles,
		w.versions,
		w.catalog,
		w.authorizer,
		w.audit,
		w.deps.transactions,
		w.deps.clock,
	)
	useCases.Delete = articledelete.New(
		w.articles,
		w.catalog,
		w.authorizer,
		w.audit,
		w.deps.transactions,
		w.deps.clock,
	)
	useCases.Export = exportarticle.New(
		w.articles,
		w.versions,
		w.catalog,
		w.contributors,
		w.authorizer,
		w.exporter,
		w.audit,
		w.deps.clock,
	)
	useCases.List = articlelist.New(w.articles, w.authorizer)
	useCases.ReassignOwner = reassignowner.New(
		w.articles,
		w.catalog,
		w.userReferences,
		w.authorizer,
		w.audit,
		w.deps.transactions,
		w.deps.clock,
	)
}
