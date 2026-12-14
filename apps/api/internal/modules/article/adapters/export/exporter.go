package exportadapter

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/gif"
	"image/png"
	"strconv"
	"strings"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	sharedpdf "github.com/zchelalo/comledge/apps/api/internal/shared/pdf"
	sharedstorage "github.com/zchelalo/comledge/apps/api/internal/shared/storage"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"golang.org/x/image/webp"
)

var ErrInvalidContentJSON = apperror.New(
	apperror.InvalidArgument,
	"invalid_content_json",
	"content_json is not a valid TipTap document",
)

// ErrExportUnavailable keeps an unexpected storage failure from being reported
// as a successful export while hiding infrastructure details from the client.
var ErrExportUnavailable = apperror.New(
	apperror.Unavailable,
	"export_unavailable",
	"the article could not be exported",
)

var ErrExportRender = apperror.New(
	apperror.Internal,
	"export_failed",
	"the article could not be rendered",
)

type Exporter struct {
	pdf      *sharedpdf.NativeRenderer
	files    ports.FileStore
	storage  sharedstorage.Storage
	maxBytes int64
}

func New() *Exporter { return &Exporter{pdf: sharedpdf.NewNativeRenderer(sharedpdf.DefaultStyles())} }

func NewWithFiles(files ports.FileStore, storage sharedstorage.Storage, maxBytes int64) *Exporter {
	return &Exporter{
		pdf:      sharedpdf.NewNativeRenderer(sharedpdf.DefaultStyles()),
		files:    files,
		storage:  storage,
		maxBytes: maxBytes,
	}
}

var _ ports.Exporter = (*Exporter)(nil)

func (exporter *Exporter) Export(
	ctx context.Context,
	article domain.Article,
	version domain.Version,
	format domain.ExportFormat,
	options ports.ExportOptions,
) (ports.ExportedFile, error) {
	filename := article.Slug().String()
	switch format {
	case domain.ExportFormatPlainText:
		return ports.ExportedFile{
			Data:        []byte(version.ContentText()),
			Filename:    filename + ".txt",
			ContentType: "text/plain; charset=utf-8",
		}, nil
	case domain.ExportFormatPDF:
		blocks, err := parseTipTap(version.ContentJSON())
		if err != nil {
			return ports.ExportedFile{}, ErrInvalidContentJSON.Because(err)
		}
		if !hasVisibleContent(blocks) && strings.TrimSpace(version.ContentText()) != "" {
			blocks = append(blocks, sharedpdf.Block{
				Kind:  sharedpdf.BlockParagraph,
				Spans: []sharedpdf.Span{{Text: version.ContentText()}},
			})
		}
		labels := exportLabels(options.Language)
		location := options.Location
		if location == nil {
			location = time.UTC
		}
		document := sharedpdf.Document{
			Title:    version.Title().String(),
			Language: labels.language,
			Metadata: []sharedpdf.Field{
				{Label: labels.version, Value: strconv.Itoa(version.Number())},
				{Label: labels.updated, Value: version.UpdatedAt().In(location).Format(labels.dateLayout)},
			},
			Blocks: blocks,
		}
		if len(options.Contributors) > 0 {
			document.Metadata = append(document.Metadata, sharedpdf.Field{
				Label: labels.contributors,
				Value: strings.Join(options.Contributors, ", "),
			})
		}
		if err := exporter.loadImages(ctx, article.ID(), blocks); err != nil {
			return ports.ExportedFile{}, err
		}
		data, err := exporter.pdf.Render(ctx, document)
		if err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return ports.ExportedFile{}, err
			}
			return ports.ExportedFile{}, ErrExportRender.At("article.Exporter.Export").Because(err)
		}
		return ports.ExportedFile{Data: data, Filename: filename + ".pdf", ContentType: "application/pdf"}, nil
	default:
		return ports.ExportedFile{}, domain.ValidateExportFormat(format)
	}
}

type localizedExportLabels struct {
	language     string
	version      string
	updated      string
	contributors string
	dateLayout   string
}

func exportLabels(language string) localizedExportLabels {
	if language == "es" {
		return localizedExportLabels{
			language:     "es",
			version:      "Versión",
			updated:      "Actualizado",
			contributors: "Contribuidores",
			dateLayout:   "02/01/2006 15:04 MST",
		}
	}
	return localizedExportLabels{
		language:     "en",
		version:      "Version",
		updated:      "Updated",
		contributors: "Contributors",
		dateLayout:   "2006-01-02 15:04 MST",
	}
}

func hasVisibleContent(blocks []sharedpdf.Block) bool {
	for _, block := range blocks {
		switch block.Kind {
		case sharedpdf.BlockImage, sharedpdf.BlockTable:
			return true
		case sharedpdf.BlockBulletList, sharedpdf.BlockOrderedList, sharedpdf.BlockTaskList:
			for _, item := range block.Items {
				if spansHaveText(item.Spans) {
					return true
				}
			}
		default:
			if spansHaveText(block.Spans) {
				return true
			}
		}
	}
	return false
}

func spansHaveText(spans []sharedpdf.Span) bool {
	for _, span := range spans {
		if strings.TrimSpace(span.Text) != "" {
			return true
		}
	}
	return false
}

type loadedImage struct {
	data []byte
	kind string
}

// loadImages resolves the referenced attachments into renderable image data.
// A file that cannot be read as an image degrades to a placeholder, but a
// persistence or storage failure aborts the export instead of returning a
// silently incomplete document.
func (exporter *Exporter) loadImages(ctx context.Context, articleID domain.ArticleID, blocks []sharedpdf.Block) error {
	if exporter.files == nil || exporter.storage == nil {
		return nil
	}
	fileIDs := referencedFileIDs(blocks)
	if len(fileIDs) == 0 {
		return nil
	}
	files, err := exporter.files.AvailableByIDsForArticle(ctx, articleID, fileIDs)
	if err != nil {
		return err
	}
	available := make(map[domain.ArticleFileID]domain.ArticleFile, len(files))
	for _, file := range files {
		available[file.ID()] = file
	}
	cache := make(map[domain.ArticleFileID]loadedImage, len(available))
	for index := range blocks {
		block := &blocks[index]
		fileID, ok := imageBlockFileID(*block)
		if !ok {
			continue
		}
		file, ok := available[fileID]
		if !ok {
			continue
		}
		if file.MimeType() == "application/pdf" {
			block.ImageType = "pdf"
			continue
		}
		if cached, ok := cache[fileID]; ok {
			block.ImageData, block.ImageType = cached.data, cached.kind
			continue
		}
		object, err := exporter.storage.Get(ctx, file.StoragePath(), exporter.maxBytes)
		if err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return err
			}
			if errors.Is(err, sharedstorage.ErrObjectNotFound) ||
				errors.Is(err, sharedstorage.ErrObjectTooLarge) {
				cache[fileID] = loadedImage{}
				continue
			}
			return ErrExportUnavailable.At("article.Exporter.loadImages").Because(err)
		}
		image := loadedImage{}
		image.data, image.kind = imageForPDF(file.MimeType(), object.Data)
		cache[fileID] = image
		block.ImageData, block.ImageType = image.data, image.kind
	}
	return nil
}

func referencedFileIDs(blocks []sharedpdf.Block) []domain.ArticleFileID {
	ids := make([]domain.ArticleFileID, 0)
	seen := make(map[domain.ArticleFileID]struct{})
	for index := range blocks {
		fileID, ok := imageBlockFileID(blocks[index])
		if !ok {
			continue
		}
		if _, exists := seen[fileID]; exists {
			continue
		}
		seen[fileID] = struct{}{}
		ids = append(ids, fileID)
	}
	return ids
}

func imageBlockFileID(block sharedpdf.Block) (domain.ArticleFileID, bool) {
	if block.Kind != sharedpdf.BlockImage || block.FileID == "" {
		return domain.ArticleFileID{}, false
	}
	rawID, err := uuid.Parse(block.FileID)
	if err != nil {
		return domain.ArticleFileID{}, false
	}
	fileID, err := domain.NewArticleFileID(rawID)
	if err != nil {
		return domain.ArticleFileID{}, false
	}
	return fileID, true
}

func imageForPDF(mimeType string, data []byte) ([]byte, string) {
	switch mimeType {
	case "image/png":
		return data, "png"
	case "image/jpeg":
		return data, "jpeg"
	case "image/gif":
		decoded, err := gif.Decode(bytes.NewReader(data))
		if err != nil {
			return nil, ""
		}
		return encodePNG(decoded)
	case "image/webp":
		decoded, err := webp.Decode(bytes.NewReader(data))
		if err != nil {
			return nil, ""
		}
		return encodePNG(decoded)
	default:
		return nil, ""
	}
}

func encodePNG(value image.Image) ([]byte, string) {
	var output bytes.Buffer
	if err := png.Encode(&output, value); err != nil {
		return nil, ""
	}
	return output.Bytes(), "png"
}
