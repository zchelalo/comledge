package filecommon

import (
	"context"
	"path"
	"strings"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
)

var (
	ErrInvalidFileName = apperror.New(apperror.InvalidArgument, "invalid_file_name", "original_name is required")
	ErrInvalidMimeType = apperror.New(apperror.InvalidArgument, "invalid_mime_type", "mime_type is not supported")
	ErrInvalidFileSize = apperror.New(
		apperror.InvalidArgument,
		"invalid_file_size",
		"size_bytes is outside the allowed range",
	)
)

var allowedMimeTypes = map[string]struct{}{
	"image/png": {}, "image/jpeg": {}, "image/gif": {}, "image/webp": {}, "application/pdf": {},
}

func AuthorizeArticle(
	ctx context.Context,
	articles ports.ArticleStore,
	catalog ports.CatalogStore,
	authorizer *authorize.Checker,
	actor domain.UserID,
	articleID domain.ArticleID,
	permission string,
	lock bool,
) (domain.Article, error) {
	var article domain.Article
	var err error
	if lock {
		article, err = articles.ByIDForUpdate(ctx, articleID)
	} else {
		article, err = articles.ByID(ctx, articleID)
	}
	if err != nil {
		return domain.Article{}, err
	}
	if article.IsArchived() {
		return domain.Article{}, ports.ErrArticleNotFound
	}
	articleType, err := catalog.ArticleTypeByID(ctx, article.ArticleTypeID())
	if err != nil {
		return domain.Article{}, err
	}
	if err = authorizer.CheckVisibleArticle(ctx, actor, article, articleType, permission); err != nil {
		return domain.Article{}, err
	}
	return article, nil
}

func ParseIDs(
	actorValue, articleValue, fileValue uuid.UUID,
) (domain.UserID, domain.ArticleID, domain.ArticleFileID, error) {
	actor, err := domain.NewUserID(actorValue)
	if err != nil {
		return domain.UserID{}, domain.ArticleID{}, domain.ArticleFileID{}, err
	}
	articleID, err := domain.NewArticleID(articleValue)
	if err != nil {
		return domain.UserID{}, domain.ArticleID{}, domain.ArticleFileID{}, err
	}
	fileID, err := domain.NewArticleFileID(fileValue)
	return actor, articleID, fileID, err
}

func ValidateUpload(originalName, mimeType string, sizeBytes, maxBytes int64) error {
	if strings.TrimSpace(originalName) == "" {
		return ErrInvalidFileName
	}
	if _, ok := allowedMimeTypes[strings.ToLower(strings.TrimSpace(mimeType))]; !ok {
		return ErrInvalidMimeType
	}
	if sizeBytes <= 0 || sizeBytes > maxBytes {
		return ErrInvalidFileSize
	}
	return nil
}

func BuildStoragePath(id uuid.UUID, originalName string, now time.Time) string {
	return strings.Join(
		[]string{
			"articles",
			now.Format("2006"),
			now.Format("01"),
			now.Format("02"),
			id.String() + "-" + sanitizeFileName(originalName),
		},
		"/",
	)
}

func sanitizeFileName(value string) string {
	base := path.Base(strings.ReplaceAll(strings.TrimSpace(value), "\\", "/"))
	if base == "." || base == "/" || base == "" {
		return "file"
	}
	value = strings.ToLower(base)
	var builder strings.Builder
	lastDash := false
	for _, char := range value {
		allowed := (char >= 'a' && char <= 'z') || (char >= '0' && char <= '9') || char == '.' || char == '_' ||
			char == '-'
		if allowed {
			builder.WriteRune(char)
			lastDash = false
			continue
		}
		if !lastDash {
			builder.WriteByte('-')
			lastDash = true
		}
	}
	result := strings.Trim(builder.String(), "-.")
	if result == "" {
		return "file"
	}
	return result
}
