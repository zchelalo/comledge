package exportarticle

import "testing"

func TestExportOptionsResolveLanguageAndTimezone(t *testing.T) {
	options := exportOptions("fr-FR, es-MX;q=0.9, en;q=0.8", "America/Mexico_City")
	if options.Language != "es" || options.Location.String() != "America/Mexico_City" {
		t.Fatalf("options=%#v", options)
	}
}

func TestExportOptionsUseEnglishAndUTCAsFallback(t *testing.T) {
	for _, test := range []struct {
		name     string
		language string
		timezone string
	}{
		{name: "missing headers"},
		{name: "unsupported and invalid", language: "fr-FR", timezone: "Not/AZone"},
	} {
		t.Run(test.name, func(t *testing.T) {
			options := exportOptions(test.language, test.timezone)
			if options.Language != "en" || options.Location.String() != "UTC" {
				t.Fatalf("options=%#v", options)
			}
		})
	}
}
