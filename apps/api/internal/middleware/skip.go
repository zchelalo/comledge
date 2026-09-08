package middleware

import "strings"

var excludedPaths = map[string]struct{}{
	"/api/health":  {},
	"/api/metrics": {},
}

func ShouldInstrument(path string) bool {
	if path != "/" {
		path = strings.TrimSuffix(path, "/")
	}
	_, excluded := excludedPaths[path]
	return !excluded
}
