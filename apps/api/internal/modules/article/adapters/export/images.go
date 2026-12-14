package exportadapter

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/gif"
	"image/png"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	sharedpdf "github.com/zchelalo/comledge/apps/api/internal/shared/pdf"
	sharedstorage "github.com/zchelalo/comledge/apps/api/internal/shared/storage"
	"golang.org/x/image/webp"
)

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
