package v1

import (
	"net/http"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/createexternallink"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/deleteexternallink"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listexternallinks"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/pkg/meta"
	"github.com/zchelalo/comledge/apps/api/pkg/response"
)

type externalLinkBody struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

type externalLinkResponse struct {
	ID        string `json:"id"`
	ArticleID string `json:"article_id"`
	Label     string `json:"label"`
	URL       string `json:"url"`
	CreatedBy string `json:"created_by"`
	CreatedAt string `json:"created_at"`
}

func (handler *Handler) ListArticleExternalLinks(
	w http.ResponseWriter,
	r *http.Request,
) {
	actorID, articleID, ok := fileRequestIDs(w, r)
	if !ok {
		return
	}
	pageSize, ok := limit(w, r, handler.defaultLimit)
	if !ok {
		return
	}
	result, err := handler.ListExternalLinks.Execute(
		r.Context(),
		listexternallinks.Command{
			ActorID:   actorID,
			ArticleID: articleID,
			Cursor:    r.URL.Query().Get("cursor"),
			Limit:     pageSize,
		},
	)
	if err != nil {
		response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
		return
	}
	items := make([]externalLinkResponse, 0, len(result.Links))
	for _, link := range result.Links {
		items = append(items, toExternalLink(link))
	}
	response.WriteJSON(
		w,
		http.StatusOK,
		map[string]any{"external_links": items},
		meta.New(result.NextCursor, "", pageSize),
		middleware.RequestIDFrom(r.Context()),
	)
}

func (handler *Handler) CreateArticleExternalLink(
	w http.ResponseWriter,
	r *http.Request,
) {
	actorID, articleID, ok := fileRequestIDs(w, r)
	if !ok {
		return
	}
	var body externalLinkBody
	if !decode(w, r, &body) {
		return
	}
	link, err := handler.CreateExternalLink.Execute(
		r.Context(),
		createexternallink.Command{
			ActorID:   actorID,
			ArticleID: articleID,
			Label:     body.Label,
			URL:       body.URL,
		},
	)
	if err != nil {
		response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
		return
	}
	response.WriteJSON(
		w,
		http.StatusCreated,
		map[string]any{"external_link": toExternalLink(link)},
		nil,
		middleware.RequestIDFrom(r.Context()),
	)
}

func (handler *Handler) DeleteArticleExternalLink(
	w http.ResponseWriter,
	r *http.Request,
) {
	actorID, articleID, linkID, ok := externalLinkRequestIDs(w, r)
	if !ok {
		return
	}
	if err := handler.DeleteExternalLink.Execute(
		r.Context(),
		deleteexternallink.Command{
			ActorID:   actorID,
			ArticleID: articleID,
			LinkID:    linkID,
		},
	); err != nil {
		response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func externalLinkRequestIDs(
	w http.ResponseWriter,
	r *http.Request,
) (actorID, articleID, linkID uuid.UUID, ok bool) {
	actorID, articleID, ok = fileRequestIDs(w, r)
	if !ok {
		return actorID, articleID, linkID, false
	}
	linkID, ok = pathID(w, r, "linkId")
	return actorID, articleID, linkID, ok
}

func toExternalLink(link domain.ArticleExternalLink) externalLinkResponse {
	return externalLinkResponse{
		ID:        link.ID().String(),
		ArticleID: link.ArticleID().String(),
		Label:     link.Label(),
		URL:       link.URL(),
		CreatedBy: link.CreatedBy().String(),
		CreatedAt: link.CreatedAt().UTC().Format(time.RFC3339),
	}
}
