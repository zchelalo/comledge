package exportadapter

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	sharedpdf "github.com/zchelalo/comledge/apps/api/internal/shared/pdf"
	sharedstorage "github.com/zchelalo/comledge/apps/api/internal/shared/storage"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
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
