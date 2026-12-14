package v1

import (
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/archive"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/confirmupload"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/create"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/createexternallink"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/createlevel"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/createsection"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/createtype"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/delete"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/deleteexternallink"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/deletefile"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/deletelevel"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/deletesection"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/deletetype"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/edit"
	exportarticle "github.com/zchelalo/comledge/apps/api/internal/modules/article/application/export"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/get"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/getfile"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/getlevel"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/getsection"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/gettype"
	articlelist "github.com/zchelalo/comledge/apps/api/internal/modules/article/application/list"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listallsections"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listarticleacl"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listarticlelevelacl"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listarticletypeacl"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listcreateleveloptions"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listcreatetypeoptions"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listdirectorypermissions"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listdirectoryroles"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listdirectoryusers"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listexternallinks"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listfiles"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listleveloptions"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listlevels"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listsectionoptions"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listsections"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listtypeoptions"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listtypes"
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

type UseCases struct {
	Create                    *create.UseCase
	Get                       *get.UseCase
	Edit                      *edit.UseCase
	Rename                    *rename.UseCase
	Publish                   *publish.UseCase
	Archive                   *archive.UseCase
	Delete                    *delete.UseCase
	Export                    *exportarticle.UseCase
	RequestUpload             *requestupload.UseCase
	ConfirmUpload             *confirmupload.UseCase
	ListFiles                 *listfiles.UseCase
	GetFile                   *getfile.UseCase
	DeleteFile                *deletefile.UseCase
	ListExternalLinks         *listexternallinks.UseCase
	CreateExternalLink        *createexternallink.UseCase
	DeleteExternalLink        *deleteexternallink.UseCase
	ReassignOwner             *reassignowner.UseCase
	CreateType                *createtype.UseCase
	GetType                   *gettype.UseCase
	ListTypes                 *listtypes.UseCase
	UpdateType                *updatetype.UseCase
	DeleteType                *deletetype.UseCase
	CreateLevel               *createlevel.UseCase
	GetLevel                  *getlevel.UseCase
	ListLevels                *listlevels.UseCase
	UpdateLevel               *updatelevel.UseCase
	DeleteLevel               *deletelevel.UseCase
	CreateSection             *createsection.UseCase
	GetSection                *getsection.UseCase
	ListAllSections           *listallsections.UseCase
	ListSections              *listsections.UseCase
	UpdateSection             *updatesection.UseCase
	DeleteSection             *deletesection.UseCase
	ListArticleACL            *listarticleacl.UseCase
	ListArticleTypeACL        *listarticletypeacl.UseCase
	ListArticleLevelACL       *listarticlelevelacl.UseCase
	List                      *articlelist.UseCase
	ListTypeOptions           *listtypeoptions.UseCase
	ListLevelOptions          *listleveloptions.UseCase
	ListSectionOptions        *listsectionoptions.UseCase
	ListCreateTypeOptions     *listcreatetypeoptions.UseCase
	ListCreateLevelOptions    *listcreateleveloptions.UseCase
	ListDirectoryUsers        *listdirectoryusers.UseCase
	ListDirectoryRoles        *listdirectoryroles.UseCase
	ListDirectoryPermissions  *listdirectorypermissions.UseCase
	SetUserPermission         *setuserpermission.UseCase
	RemoveUserPermission      *removeuserpermission.UseCase
	SetRolePermission         *setrolepermission.UseCase
	RemoveRolePermission      *removerolepermission.UseCase
	SetUserTypePermission     *setusertypepermission.UseCase
	RemoveUserTypePermission  *removeusertypepermission.UseCase
	SetRoleTypePermission     *setroletypepermission.UseCase
	RemoveRoleTypePermission  *removeroletypepermission.UseCase
	SetUserLevelPermission    *setuserlevelpermission.UseCase
	RemoveUserLevelPermission *removeuserlevelpermission.UseCase
	SetRoleLevelPermission    *setrolelevelpermission.UseCase
	RemoveRoleLevelPermission *removerolelevelpermission.UseCase
	SetArticleUserPermissions *setarticleuserpermissions.UseCase
	SetArticleRolePermissions *setarticlerolepermissions.UseCase
	SetUserTypePermissions    *setusertypepermissions.UseCase
	SetRoleTypePermissions    *setroletypepermissions.UseCase
	SetUserLevelPermissions   *setuserlevelpermissions.UseCase
	SetRoleLevelPermissions   *setrolelevelpermissions.UseCase
}

type Handler struct {
	UseCases
	defaultLimit int32
}

func NewHandler(useCases UseCases, defaultLimit int32) *Handler {
	return &Handler{UseCases: useCases, defaultLimit: defaultLimit}
}
