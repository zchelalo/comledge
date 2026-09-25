package create

import "testing"

func TestNewArticleSlugRejectsReservedAndAmbiguousValues(t *testing.T) {
	for _, value := range []string{
		"new",
		"NEW",
		"with/slash",
		"with?query",
		"with#fragment",
		"00000000-0000-7000-8000-000000000001",
	} {
		t.Run(value, func(t *testing.T) {
			if _, err := newArticleSlug(value); err == nil {
				t.Fatalf("newArticleSlug(%q) did not return an error", value)
			}
		})
	}
}

func TestNewArticleSlugAcceptsBrowserSafeValue(t *testing.T) {
	slug, err := newArticleSlug("editorial-guide")
	if err != nil {
		t.Fatal(err)
	}
	if slug.String() != "editorial-guide" {
		t.Fatalf("slug = %q", slug.String())
	}
}
