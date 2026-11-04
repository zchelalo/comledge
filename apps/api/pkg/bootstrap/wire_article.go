package bootstrap

import (
	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	exportadapter "github.com/zchelalo/comledge/apps/api/internal/modules/article/adapters/export"
	articlehttp "github.com/zchelalo/comledge/apps/api/internal/modules/article/adapters/http/v1"
	articlepg "github.com/zchelalo/comledge/apps/api/internal/modules/article/adapters/persistence/postgres"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/archive"
	articleauthorize "github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/confirmupload"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/contribute"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/create"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/createexternallink"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/createlevel"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/createsection"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/createtype"
	articledelete "github.com/zchelalo/comledge/apps/api/internal/modules/article/application/delete"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/deleteexternallink"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/deletefile"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/deletelevel"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/deletesection"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/deletetype"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/edit"
	exportarticle "github.com/zchelalo/comledge/apps/api/internal/modules/article/application/export"
	articleget "github.com/zchelalo/comledge/apps/api/internal/modules/article/application/get"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/getfile"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/getlevel"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/getlevelbykey"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/getsection"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/getsectionbyslug"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/gettype"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/gettypebykey"
	articlelist "github.com/zchelalo/comledge/apps/api/internal/modules/article/application/list"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listallsections"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listarticleacl"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listarticlelevelacl"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listarticletypeacl"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listcreateoptions"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listdirectory"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listexternallinks"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listfiles"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listlevels"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listoptions"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listsections"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listtypes"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/markabandoned"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/publish"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/reassignowner"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/removerolelevelpermission"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/removerolepermission"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/removeroletypepermission"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/removeuserlevelpermission"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/removeuserpermission"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/removeusertypepermission"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/rename"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/requestupload"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/setarticlerolepermissions"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/setarticleuserpermissions"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/setrolelevelpermission"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/setrolelevelpermissions"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/setrolepermission"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/setroletypepermission"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/setroletypepermissions"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/setuserlevelpermission"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/setuserlevelpermissions"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/setuserpermission"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/setusertypepermission"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/setusertypepermissions"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/updatelevel"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/updatesection"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/updatetype"
)

func wireArticle(
	deps dependencies,
	mdw *middleware.Middleware,
	cfg Config,
) (*articlehttp.Router, *markabandoned.UseCase) {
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

	useCases := articlehttp.UseCases{
		ListOptions:       listoptions.New(catalog, sections),
		ListCreateOptions: listcreateoptions.New(catalog, authorizer),
		ListDirectory: listdirectory.New(
			articles,
			catalog,
			directory,
			authorizer,
		),
		Create: create.New(
			articles,
			versions,
			catalog,
			sections,
			creationAttempts,
			authorizer,
			audit,
			deps.transactions,
			deps.ids,
			deps.clock,
		),
		Get: articleget.New(
			articles,
			versions,
			catalog,
			contributors,
			sections,
			authorizer,
			cfg.AttachmentMaxBytes,
			deps.clock,
		),
		Edit: edit.New(
			articles,
			versions,
			files,
			catalog,
			authorizer,
			audit,
			deps.transactions,
			deps.ids,
			deps.clock,
		),
		Rename: rename.New(
			articles,
			versions,
			catalog,
			authorizer,
			audit,
			deps.transactions,
			deps.ids,
			deps.clock,
		),
		Publish: publish.New(
			articles,
			versions,
			files,
			catalog,
			authorizer,
			audit,
			deps.transactions,
			deps.ids,
			deps.clock,
		),
		Archive: archive.New(
			articles,
			versions,
			catalog,
			authorizer,
			audit,
			deps.transactions,
			deps.clock,
		),
		Delete: articledelete.New(
			articles,
			catalog,
			authorizer,
			audit,
			deps.transactions,
			deps.clock,
		),
		Export: exportarticle.New(
			articles,
			versions,
			catalog,
			contributors,
			authorizer,
			exporter,
			audit,
			deps.clock,
		),
		RequestUpload: requestupload.New(
			requestupload.Config{
				Provider:            cfg.StorageProvider,
				InlineImageMaxBytes: cfg.StorageMaxUploadBytes,
				AttachmentMaxBytes:  cfg.AttachmentMaxBytes,
				UploadURLTTL:        cfg.StorageUploadURLTTL,
			},
			articles,
			files,
			catalog,
			authorizer,
			deps.storage,
			deps.transactions,
			deps.ids,
			deps.clock,
		),
		ConfirmUpload: confirmupload.New(
			cfg.StorageDownloadURLTTL,
			cfg.StorageMaxUploadBytes,
			cfg.AttachmentMaxBytes,
			articles,
			files,
			catalog,
			authorizer,
			deps.storage,
			audit,
			deps.transactions,
			deps.clock,
		),
		ListFiles: listfiles.New(articles, files, catalog, authorizer),
		GetFile: getfile.New(
			cfg.StorageDownloadURLTTL,
			articles,
			files,
			catalog,
			authorizer,
			deps.storage,
		),
		DeleteFile: deletefile.New(
			articles,
			files,
			catalog,
			authorizer,
			deps.storage,
			audit,
			versions,
			deps.transactions,
			deps.clock,
		),
		ListExternalLinks: listexternallinks.New(
			articles,
			externalLinks,
			catalog,
			authorizer,
		),
		CreateExternalLink: createexternallink.New(
			articles,
			externalLinks,
			catalog,
			authorizer,
			audit,
			deps.transactions,
			deps.ids,
			deps.clock,
		),
		DeleteExternalLink: deleteexternallink.New(
			articles,
			externalLinks,
			catalog,
			authorizer,
			audit,
			deps.transactions,
			deps.clock,
		),
		ReassignOwner: reassignowner.New(
			articles,
			catalog,
			userReferences,
			authorizer,
			audit,
			deps.transactions,
			deps.clock,
		),
		CreateType: createtype.New(
			catalog,
			authorizer,
			audit,
			deps.transactions,
			deps.ids,
			deps.clock,
		),
		GetType:      gettype.New(catalog, authorizer),
		GetTypeByKey: gettypebykey.New(catalog, authorizer),
		ListTypes:    listtypes.New(catalog, authorizer),
		UpdateType: updatetype.New(
			catalog,
			authorizer,
			audit,
			deps.transactions,
			deps.clock,
		),
		DeleteType: deletetype.New(
			catalog,
			authorizer,
			audit,
			deps.transactions,
			deps.clock,
		),
		CreateLevel: createlevel.New(
			catalog,
			authorizer,
			audit,
			deps.transactions,
			deps.ids,
			deps.clock,
		),
		GetLevel:      getlevel.New(catalog, authorizer),
		GetLevelByKey: getlevelbykey.New(catalog, authorizer),
		ListLevels:    listlevels.New(catalog, authorizer),
		UpdateLevel: updatelevel.New(
			catalog,
			authorizer,
			audit,
			deps.transactions,
			deps.clock,
		),
		DeleteLevel: deletelevel.New(
			catalog,
			authorizer,
			audit,
			deps.transactions,
			deps.clock,
		),
		CreateSection: createsection.New(
			sections,
			authorizer,
			audit,
			deps.transactions,
			deps.ids,
			deps.clock,
		),
		GetSection: getsection.New(sections, authorizer),
		GetSectionBySlug: getsectionbyslug.New(
			sections,
			authorizer,
		),
		ListAllSections: listallsections.New(
			sections,
			authorizer,
		),
		ListSections: listsections.New(
			sections,
			authorizer,
		),
		UpdateSection: updatesection.New(
			sections,
			authorizer,
			audit,
			deps.transactions,
			deps.clock,
		),
		DeleteSection: deletesection.New(
			sections,
			authorizer,
			audit,
			deps.transactions,
			deps.clock,
		),
		SetUserPermission: setuserpermission.New(
			articles,
			catalog,
			permissionStore,
			permissionReferences,
			userReferences,
			authorizer,
			audit,
			deps.transactions,
			deps.clock,
		),
		RemoveUserPermission: removeuserpermission.New(
			articles,
			catalog,
			permissionStore,
			permissionReferences,
			authorizer,
			audit,
			deps.transactions,
			deps.clock,
		),
		SetRolePermission: setrolepermission.New(
			articles,
			catalog,
			permissionStore,
			permissionReferences,
			roleReferences,
			authorizer,
			audit,
			deps.transactions,
			deps.clock,
		),
		RemoveRolePermission: removerolepermission.New(
			articles,
			catalog,
			permissionStore,
			permissionReferences,
			authorizer,
			audit,
			deps.transactions,
			deps.clock,
		),
		SetUserTypePermission: setusertypepermission.New(
			permissionStore,
			permissionReferences,
			userReferences,
			catalog,
			authorizer,
			audit,
			deps.transactions,
			deps.clock,
		),
		RemoveUserTypePermission: removeusertypepermission.New(
			permissionStore,
			permissionReferences,
			authorizer,
			audit,
			deps.transactions,
			deps.clock,
		),
		SetRoleTypePermission: setroletypepermission.New(
			permissionStore,
			permissionReferences,
			roleReferences,
			catalog,
			authorizer,
			audit,
			deps.transactions,
			deps.clock,
		),
		RemoveRoleTypePermission: removeroletypepermission.New(
			permissionStore,
			permissionReferences,
			authorizer,
			audit,
			deps.transactions,
			deps.clock,
		),
		SetUserLevelPermission: setuserlevelpermission.New(
			permissionStore,
			permissionReferences,
			userReferences,
			catalog,
			authorizer,
			audit,
			deps.transactions,
			deps.clock,
		),
		RemoveUserLevelPermission: removeuserlevelpermission.New(
			permissionStore,
			permissionReferences,
			authorizer,
			audit,
			deps.transactions,
			deps.clock,
		),
		SetRoleLevelPermission: setrolelevelpermission.New(
			permissionStore,
			permissionReferences,
			roleReferences,
			catalog,
			authorizer,
			audit,
			deps.transactions,
			deps.clock,
		),
		RemoveRoleLevelPermission: removerolelevelpermission.New(
			permissionStore,
			permissionReferences,
			authorizer,
			audit,
			deps.transactions,
			deps.clock,
		),
		ListArticleACL:      listarticleacl.New(articles, catalog, permissionStore, authorizer),
		ListArticleTypeACL:  listarticletypeacl.New(catalog, permissionStore, authorizer),
		ListArticleLevelACL: listarticlelevelacl.New(catalog, permissionStore, authorizer),
		List:                articlelist.New(articles, authorizer),
		SetArticleUserPermissions: setarticleuserpermissions.New(
			articles,
			catalog,
			permissionStore,
			permissionReferences,
			userReferences,
			authorizer,
			audit,
			deps.transactions,
			deps.clock,
		),
		SetArticleRolePermissions: setarticlerolepermissions.New(
			articles,
			catalog,
			permissionStore,
			permissionReferences,
			roleReferences,
			authorizer,
			audit,
			deps.transactions,
			deps.clock,
		),
		SetUserTypePermissions: setusertypepermissions.New(
			permissionStore,
			permissionReferences,
			userReferences,
			catalog,
			authorizer,
			audit,
			deps.transactions,
			deps.clock,
		),
		SetRoleTypePermissions: setroletypepermissions.New(
			permissionStore,
			permissionReferences,
			roleReferences,
			catalog,
			authorizer,
			audit,
			deps.transactions,
			deps.clock,
		),
		SetUserLevelPermissions: setuserlevelpermissions.New(
			permissionStore,
			permissionReferences,
			userReferences,
			catalog,
			authorizer,
			audit,
			deps.transactions,
			deps.clock,
		),
		SetRoleLevelPermissions: setrolelevelpermissions.New(
			permissionStore,
			permissionReferences,
			roleReferences,
			catalog,
			authorizer,
			audit,
			deps.transactions,
			deps.clock,
		),
	}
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
	return articlehttp.NewRouter(articlehttp.NewHandler(useCases, int32(cfg.PaginatorLimitDefault)), mdw), cleanup
}
