package domain

import "errors"

type ExportFormat string

const (
	ExportFormatMarkdown  ExportFormat = "markdown"
	ExportFormatPDF       ExportFormat = "pdf"
	ExportFormatPlainText ExportFormat = "plain_text"
)

func (format ExportFormat) Valid() bool {
	switch format {
	case ExportFormatMarkdown, ExportFormatPDF, ExportFormatPlainText:
		return true
	default:
		return false
	}
}

func ValidateExportFormat(format ExportFormat) error {
	if !format.Valid() {
		return errors.New("invalid export format")
	}
	return nil
}
