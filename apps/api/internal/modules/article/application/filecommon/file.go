package filecommon

import (
	"context"
	"encoding/json"
	"errors"
	"path"
	"regexp"
	"strings"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
)

// ErrStorageUnavailable keeps an unexpected storage failure from surfacing as
// an internal error while hiding infrastructure details from the client.
var ErrStorageUnavailable = apperror.New(
	apperror.Unavailable,
	"storage_unavailable",
	"file storage is unavailable",
)

// TranslateStorageFailure maps an unexpected storage failure to the typed
// unavailable error, preserving the cause. Cancellation and deadlines pass
// through so the caller can treat them as request lifetimes, not outages.
func TranslateStorageFailure(op string, err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	return ErrStorageUnavailable.At(op).Because(err)
}

var (
	ErrInvalidFileName = apperror.New(apperror.InvalidArgument, "invalid_file_name", "original_name is required")
	ErrInvalidMimeType = apperror.New(apperror.InvalidArgument, "invalid_mime_type", "mime_type must be a valid media type")
	ErrInvalidFileSize = apperror.New(
		apperror.InvalidArgument,
		"invalid_file_size",
		"size_bytes is outside the allowed range",
	)
)

const (
	// DefaultMimeType is stored when the client cannot report a media type.
	DefaultMimeType = "application/octet-stream"

	maxMimeTypeLength = 100
)

// mimeTypePattern accepts the plain media type grammar without parameters.
var mimeTypePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9!#$&^_.+-]*/[a-z0-9][a-z0-9!#$&^_.+-]*$`)

// NormalizeMimeType lowercases the client-provided media type, drops optional
// parameters, and falls back to a generic binary type when it is absent.
// Attachments accept any format, so only the shape of the metadata is checked.
func NormalizeMimeType(value string) string {
	normalized := strings.ToLower(strings.TrimSpace(value))
	if index := strings.IndexByte(normalized, ';'); index >= 0 {
		normalized = strings.TrimSpace(normalized[:index])
	}
	if normalized == "" {
		return DefaultMimeType
	}
	return normalized
}

// IsValidMimeType reports whether the normalized media type fits the persisted
// column and the storage upload signature.
func IsValidMimeType(value string) bool {
	return len(value) <= maxMimeTypeLength && mimeTypePattern.MatchString(value)
}

var inlineImageMimeTypes = map[string]struct{}{
	"image/png": {}, "image/jpeg": {}, "image/gif": {}, "image/webp": {},
}

// IsInlineImageMimeType reports whether the mime type can be classified as an
// inline article image.
func IsInlineImageMimeType(mimeType string) bool {
	_, ok := inlineImageMimeTypes[strings.ToLower(strings.TrimSpace(mimeType))]
	return ok
}

// ContentFileIDs returns the distinct internal file references present in a
// TipTap document. Malformed or non-UUID values are ignored.
func ContentFileIDs(raw json.RawMessage) []domain.ArticleFileID {
	if len(raw) == 0 {
		return nil
	}
	var root any
	if err := json.Unmarshal(raw, &root); err != nil {
		return nil
	}
	seen := map[uuid.UUID]struct{}{}
	ids := make([]domain.ArticleFileID, 0)
	var visit func(value any)
	visit = func(value any) {
		switch typed := value.(type) {
		case []any:
			for _, item := range typed {
				visit(item)
			}
		case map[string]any:
			if attrs, ok := typed["attrs"].(map[string]any); ok {
				if rawID, ok := attrs["file_id"].(string); ok {
					if parsed, parseErr := uuid.Parse(rawID); parseErr == nil {
						if id, idErr := domain.NewArticleFileID(parsed); idErr == nil {
							if _, exists := seen[parsed]; !exists {
								seen[parsed] = struct{}{}
								ids = append(ids, id)
							}
						}
					}
				}
			}
			for _, item := range typed {
				visit(item)
			}
		}
	}
	visit(root)
	return ids
}

// ValidateContentFileReferences ensures every internal file referenced by a
// document is an available file owned by the article. It keeps writes from
// referencing files removed by durable cleanup of abandoned inline images.
func ValidateContentFileReferences(
	ctx context.Context,
	files ports.FileStore,
	articleID domain.ArticleID,
	contentJSON json.RawMessage,
) error {
	ids := ContentFileIDs(contentJSON)
	if len(ids) == 0 {
		return nil
	}
	stored, err := files.ListByArticleAndIDs(ctx, articleID, ids)
	if err != nil {
		return err
	}
	available := make(map[uuid.UUID]struct{}, len(stored))
	for _, file := range stored {
		if file.Status() == enums.ArticleFileStatusAvailable {
			available[file.ID().UUID()] = struct{}{}
		}
	}
	for _, id := range ids {
		if _, ok := available[id.UUID()]; !ok {
			return ports.ErrArticleFileNotReady
		}
	}
	return nil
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

// ValidateUpload checks the fields common to every article file. Any media
// type is allowed as long as it is well formed; inline image classification is
// validated by the caller, because a document is a valid attachment but not a
// valid inline image.
func ValidateUpload(
	originalName, mimeType string,
	sizeBytes, maxBytes int64,
) error {
	if strings.TrimSpace(originalName) == "" {
		return ErrInvalidFileName
	}
	if !IsValidMimeType(mimeType) {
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
