package slugcommon

import (
	"strings"
	"unicode/utf8"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
)

var ErrInvalidSlug = apperror.New(
	apperror.InvalidArgument,
	"invalid_slug",
	"invalid article slug",
)

// Parse applies the browser-safe slug rules shared by creation and renaming.
func Parse(value string) (domain.Slug, error) {
	slug, err := domain.NewSlug(value)
	if err != nil {
		return domain.Slug{}, ErrInvalidSlug.Because(err)
	}
	if utf8.RuneCountInString(slug.String()) > 100 ||
		strings.EqualFold(slug.String(), "new") ||
		strings.ContainsAny(slug.String(), "/?#") {
		return domain.Slug{}, ErrInvalidSlug
	}
	if _, parseErr := uuid.Parse(slug.String()); parseErr == nil {
		return domain.Slug{}, ErrInvalidSlug
	}
	return slug, nil
}
