package v1

import (
	"fmt"
	"net/http"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	exportarticle "github.com/zchelalo/comledge/apps/api/internal/modules/article/application/export"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/pkg/response"
)

type exportRequest struct {
	Format string `json:"format"`
}

func (handler *Handler) ExportArticle(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	articleID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	var body exportRequest
	if !decode(w, r, &body) {
		return
	}
	file, err := handler.Export.Execute(
		r.Context(),
		exportarticle.Command{
			ActorID:   actorID,
			ArticleID: articleID,
			Format:    domain.ExportFormat(body.Format),
			Language:  r.Header.Get("Accept-Language"),
			Timezone:  r.Header.Get("X-Timezone"),
		},
	)
	if err != nil {
		response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
		return
	}
	w.Header().Set("Content-Type", file.ContentType)
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", file.Filename))
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(file.Data)))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(file.Data)
}
