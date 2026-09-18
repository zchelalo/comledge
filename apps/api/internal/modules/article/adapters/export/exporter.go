package exportadapter

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/gif"
	"image/png"
	"strconv"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	sharedpdf "github.com/zchelalo/comledge/apps/api/internal/shared/pdf"
	sharedstorage "github.com/zchelalo/comledge/apps/api/internal/shared/storage"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"golang.org/x/image/webp"
)

var ErrInvalidContentJSON = apperror.New(
	apperror.InvalidArgument,
	"invalid_content_json",
	"content_json is not a valid TipTap document",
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
) (ports.ExportedFile, error) {
	filename := article.Slug().String()
	switch format {
	case domain.ExportFormatPlainText:
		return ports.ExportedFile{
			Data:        []byte(version.ContentText()),
			Filename:    filename + ".txt",
			ContentType: "text/plain; charset=utf-8",
		}, nil
	case domain.ExportFormatMarkdown, domain.ExportFormatPDF:
		blocks, err := parseTipTap(version.ContentJSON())
		if err != nil {
			return ports.ExportedFile{}, ErrInvalidContentJSON.Because(err)
		}
		document := sharedpdf.Document{
			Title: version.Title().String(),
			Metadata: []sharedpdf.Field{
				{Label: "Version", Value: strconv.Itoa(version.Number())},
				{Label: "Updated", Value: version.UpdatedAt().UTC().Format(time.RFC3339)},
			},
			Blocks: blocks,
		}
		if format == domain.ExportFormatMarkdown {
			return ports.ExportedFile{
				Data:        sharedpdf.RenderMarkdown(document),
				Filename:    filename + ".md",
				ContentType: "text/markdown; charset=utf-8",
			}, nil
		}
		exporter.loadImages(ctx, article.ID(), blocks)
		data, err := exporter.pdf.Render(ctx, document)
		if err != nil {
			return ports.ExportedFile{}, fmt.Errorf("render article PDF: %w", err)
		}
		return ports.ExportedFile{Data: data, Filename: filename + ".pdf", ContentType: "application/pdf"}, nil
	default:
		return ports.ExportedFile{}, domain.ValidateExportFormat(format)
	}
}

func (exporter *Exporter) loadImages(ctx context.Context, articleID domain.ArticleID, blocks []sharedpdf.Block) {
	if exporter.files == nil || exporter.storage == nil {
		return
	}
	for index := range blocks {
		block := &blocks[index]
		if block.Kind != sharedpdf.BlockImage || block.FileID == "" {
			continue
		}
		rawID, err := uuid.Parse(block.FileID)
		if err != nil {
			continue
		}
		fileID, err := domain.NewArticleFileID(rawID)
		if err != nil {
			continue
		}
		file, err := exporter.files.ByID(ctx, fileID)
		if err != nil || file.ArticleID() != articleID || file.Status() != enums.ArticleFileStatusAvailable ||
			file.DeletedAt() != nil {
			continue
		}
		if file.MimeType() == "application/pdf" {
			block.ImageType = "pdf"
			continue
		}
		object, err := exporter.storage.Get(ctx, file.StoragePath(), exporter.maxBytes)
		if err != nil {
			continue
		}
		block.ImageData, block.ImageType = imageForPDF(file.MimeType(), object.Data)
	}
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
