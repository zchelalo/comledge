package linkcommon

import (
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
)

const (
	maxLabelLength = 200
	maxURLLength   = 2048
)

var (
	ErrInvalidLinkLabel = apperror.New(
		apperror.InvalidArgument,
		"invalid_external_link_label",
		"label is required and must be at most 200 characters",
	)
	ErrInvalidLinkURL = apperror.New(
		apperror.InvalidArgument,
		"invalid_external_link_url",
		"url must be a valid https link",
	)
)

// Normalize validates a user-provided external resource. Only HTTPS links are
// accepted: this is a reference list, not a navigation or script surface.
func Normalize(label, rawURL string) (string, string, error) {
	normalizedLabel := strings.TrimSpace(label)
	if normalizedLabel == "" || utf8.RuneCountInString(normalizedLabel) > maxLabelLength {
		return "", "", ErrInvalidLinkLabel
	}
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" || len(trimmed) > maxURLLength {
		return "", "", ErrInvalidLinkURL
	}
	parsed, err := url.Parse(trimmed)
	if err != nil ||
		!strings.EqualFold(parsed.Scheme, "https") ||
		parsed.User != nil ||
		parsed.Hostname() == "" {
		return "", "", ErrInvalidLinkURL
	}
	parsed.Scheme = "https"
	return normalizedLabel, parsed.String(), nil
}

// Host returns the host shown next to a stored link so the reader can tell
// where an external resource leads without following it.
func Host(rawURL string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}
	return parsed.Host
}
