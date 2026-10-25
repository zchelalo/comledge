package v1

import (
	"net/http"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/confirmupload"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/deletefile"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/getfile"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listfiles"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/requestupload"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"github.com/zchelalo/comledge/apps/api/pkg/meta"
	"github.com/zchelalo/comledge/apps/api/pkg/response"
)

type requestUploadBody struct {
	OriginalName string `json:"original_name"`
	MimeType     string `json:"mime_type"`
	SizeBytes    int64  `json:"size_bytes"`
	InlineImage  bool   `json:"inline_image"`
}

type confirmUploadBody struct {
	Status string `json:"status"`
}

type uploadResponse struct {
	ID        string `json:"id"`
	UploadURL string `json:"upload_url"`
	ExpiresAt string `json:"expires_at"`
}

type fileResponse struct {
	ID           string  `json:"id"`
	ArticleID    string  `json:"article_id"`
	OriginalName string  `json:"original_name"`
	MimeType     string  `json:"mime_type"`
	SizeBytes    int64   `json:"size_bytes"`
	Status       string  `json:"status"`
	UploadedBy   string  `json:"uploaded_by"`
	UploadedAt   *string `json:"uploaded_at,omitempty"`
	CreatedAt    string  `json:"created_at"`
	DownloadURL  string  `json:"download_url,omitempty"`
	ExpiresAt    string  `json:"expires_at,omitempty"`
}

func (handler *Handler) RequestFileUpload(w http.ResponseWriter, r *http.Request) {
	actorID, articleID, ok := fileRequestIDs(w, r)
	if !ok {
		return
	}
	var body requestUploadBody
	if !decode(w, r, &body) {
		return
	}
	result, err := handler.RequestUpload.Execute(
		r.Context(),
		requestupload.Command{
			ActorID:      actorID,
			ArticleID:    articleID,
			OriginalName: body.OriginalName,
			MimeType:     body.MimeType,
			SizeBytes:    body.SizeBytes,
			InlineImage:  body.InlineImage,
		},
	)
	if err != nil {
		response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
		return
	}
	response.WriteJSON(
		w,
		http.StatusOK,
		uploadResponse{
			ID:        result.ID.String(),
			UploadURL: result.UploadURL,
			ExpiresAt: result.ExpiresAt.Format(time.RFC3339),
		},
		nil,
		middleware.RequestIDFrom(r.Context()),
	)
}

func (handler *Handler) ConfirmFileUpload(w http.ResponseWriter, r *http.Request) {
	actorID, articleID, fileID, ok := fileRequestIDsWithFile(w, r)
	if !ok {
		return
	}
	var body confirmUploadBody
	if !decode(w, r, &body) {
		return
	}
	status, err := enums.ParseArticleFileStatus(body.Status)
	if err != nil {
		response.WriteAppError(w, confirmupload.ErrInvalidConfirmationStatus, middleware.RequestIDFrom(r.Context()))
		return
	}
	result, err := handler.ConfirmUpload.Execute(
		r.Context(),
		confirmupload.Command{ActorID: actorID, ArticleID: articleID, FileID: fileID, Status: status},
	)
	if err != nil {
		response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
		return
	}
	response.WriteJSON(
		w,
		http.StatusOK,
		fileView(result.File, result.DownloadURL, result.ExpiresAt),
		nil,
		middleware.RequestIDFrom(r.Context()),
	)
}

func (handler *Handler) ListArticleFiles(w http.ResponseWriter, r *http.Request) {
	actorID, articleID, ok := fileRequestIDs(w, r)
	if !ok {
		return
	}
	pageSize, ok := limit(w, r, handler.defaultLimit)
	if !ok {
		return
	}
	result, err := handler.ListFiles.Execute(
		r.Context(),
		listfiles.Command{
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
	items := make([]fileResponse, 0, len(result.Files))
	for _, file := range result.Files {
		items = append(items, fileView(file, "", time.Time{}))
	}
	writeFileList(
		w,
		items,
		result.NextCursor,
		pageSize,
		middleware.RequestIDFrom(r.Context()),
	)
}

// writeFileList always serializes the data field, including an empty array.
// The envelope omits empty values, so passing the slice directly would make an
// article without attachments look like a malformed response to clients.
func writeFileList(
	w http.ResponseWriter,
	items []fileResponse,
	nextCursor string,
	pageSize int32,
	requestID string,
) {
	if items == nil {
		items = make([]fileResponse, 0)
	}
	response.WriteJSON(
		w,
		http.StatusOK,
		&items,
		meta.New(nextCursor, "", pageSize),
		requestID,
	)
}

func (handler *Handler) GetArticleFile(w http.ResponseWriter, r *http.Request) {
	actorID, articleID, fileID, ok := fileRequestIDsWithFile(w, r)
	if !ok {
		return
	}
	result, err := handler.GetFile.Execute(
		r.Context(),
		getfile.Command{ActorID: actorID, ArticleID: articleID, FileID: fileID},
	)
	if err != nil {
		response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
		return
	}
	response.WriteJSON(
		w,
		http.StatusOK,
		fileView(result.File, result.DownloadURL, result.ExpiresAt),
		nil,
		middleware.RequestIDFrom(r.Context()),
	)
}

func (handler *Handler) DeleteArticleFile(w http.ResponseWriter, r *http.Request) {
	actorID, articleID, fileID, ok := fileRequestIDsWithFile(w, r)
	if !ok {
		return
	}
	if err := handler.DeleteFile.Execute(r.Context(), deletefile.Command{ActorID: actorID, ArticleID: articleID, FileID: fileID}); err != nil {
		response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func fileRequestIDs(w http.ResponseWriter, r *http.Request) (actorID, articleID uuid.UUID, ok bool) {
	actorID, ok = actor(w, r)
	if !ok {
		return actorID, articleID, false
	}
	articleID, ok = pathID(w, r, "id")
	return actorID, articleID, ok
}

func fileRequestIDsWithFile(w http.ResponseWriter, r *http.Request) (actorID, articleID, fileID uuid.UUID, ok bool) {
	actorID, articleID, ok = fileRequestIDs(w, r)
	if !ok {
		return actorID, articleID, fileID, false
	}
	fileID, ok = pathID(w, r, "fileId")
	return actorID, articleID, fileID, ok
}

func fileView(file domain.ArticleFile, downloadURL string, expiresAt time.Time) fileResponse {
	view := fileResponse{
		ID:           file.ID().String(),
		ArticleID:    file.ArticleID().String(),
		OriginalName: file.OriginalName(),
		MimeType:     file.MimeType(),
		SizeBytes:    file.SizeBytes(),
		Status:       file.Status().String(),
		UploadedBy:   file.UploadedBy().String(),
		CreatedAt:    file.CreatedAt().Format(time.RFC3339),
		DownloadURL:  downloadURL,
	}
	if file.UploadedAt() != nil {
		value := file.UploadedAt().Format(time.RFC3339)
		view.UploadedAt = &value
	}
	if !expiresAt.IsZero() {
		view.ExpiresAt = expiresAt.Format(time.RFC3339)
	}
	return view
}
