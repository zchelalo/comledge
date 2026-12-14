package bootstrap

import (
	articlehttp "github.com/zchelalo/comledge/apps/api/internal/modules/article/adapters/http/v1"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/confirmupload"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/createexternallink"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/deleteexternallink"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/deletefile"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/getfile"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listexternallinks"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listfiles"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/requestupload"
)

func wireArticleResourceUseCases(useCases *articlehttp.UseCases, w articleWiring) {
	useCases.RequestUpload = requestupload.New(
		requestupload.Config{
			Provider:            w.cfg.StorageProvider,
			InlineImageMaxBytes: w.cfg.StorageMaxUploadBytes,
			AttachmentMaxBytes:  w.cfg.AttachmentMaxBytes,
			UploadURLTTL:        w.cfg.StorageUploadURLTTL,
		},
		w.articles,
		w.files,
		w.catalog,
		w.authorizer,
		w.deps.storage,
		w.deps.transactions,
		w.deps.ids,
		w.deps.clock,
	)
	useCases.ConfirmUpload = confirmupload.New(
		w.cfg.StorageDownloadURLTTL,
		w.cfg.StorageMaxUploadBytes,
		w.cfg.AttachmentMaxBytes,
		w.articles,
		w.files,
		w.catalog,
		w.authorizer,
		w.deps.storage,
		w.audit,
		w.deps.transactions,
		w.deps.clock,
	)
	useCases.ListFiles = listfiles.New(w.articles, w.files, w.catalog, w.authorizer)
	useCases.GetFile = getfile.New(
		w.cfg.StorageDownloadURLTTL,
		w.articles,
		w.files,
		w.catalog,
		w.authorizer,
		w.deps.storage,
	)
	useCases.DeleteFile = deletefile.New(
		w.articles,
		w.files,
		w.catalog,
		w.authorizer,
		w.audit,
		w.versions,
		w.deps.transactions,
		w.deps.clock,
		w.cfg.StorageUploadURLTTL+storageDeletionGrace,
	)
	useCases.ListExternalLinks = listexternallinks.New(
		w.articles,
		w.externalLinks,
		w.catalog,
		w.authorizer,
	)
	useCases.CreateExternalLink = createexternallink.New(
		w.articles,
		w.externalLinks,
		w.catalog,
		w.authorizer,
		w.audit,
		w.deps.transactions,
		w.deps.ids,
		w.deps.clock,
	)
	useCases.DeleteExternalLink = deleteexternallink.New(
		w.articles,
		w.externalLinks,
		w.catalog,
		w.authorizer,
		w.audit,
		w.deps.transactions,
		w.deps.clock,
	)
}
