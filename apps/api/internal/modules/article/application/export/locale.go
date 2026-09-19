package exportarticle

import (
	"strings"
	"time"
	_ "time/tzdata"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"golang.org/x/text/language"
)

func exportOptions(languageHeader, timezoneHeader string) ports.ExportOptions {
	options := ports.ExportOptions{
		Language: "en",
		Location: time.UTC,
	}
	if tags, _, err := language.ParseAcceptLanguage(languageHeader); err == nil && len(tags) > 0 {
		for _, tag := range tags {
			base, _ := tag.Base()
			switch base.String() {
			case language.Spanish.String():
				options.Language = "es"
				return withExportTimezone(options, timezoneHeader)
			case language.English.String():
				return withExportTimezone(options, timezoneHeader)
			}
		}
	}
	return withExportTimezone(options, timezoneHeader)
}

func withExportTimezone(options ports.ExportOptions, timezoneHeader string) ports.ExportOptions {
	timezoneHeader = strings.TrimSpace(timezoneHeader)
	if location, err := time.LoadLocation(timezoneHeader); err == nil && timezoneHeader != "" {
		options.Location = location
	}
	return options
}
