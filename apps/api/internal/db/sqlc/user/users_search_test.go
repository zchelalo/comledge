package userdb

import (
	"strings"
	"testing"
)

func TestListUsersSearchCompactsOptionalNameParts(t *testing.T) {
	normalizedNameExpression := `lower(BTRIM(
      COALESCE(NULLIF(BTRIM(first_name), '') || ' ', '') ||
      COALESCE(NULLIF(BTRIM(second_name), '') || ' ', '') ||
      COALESCE(NULLIF(BTRIM(first_last_name), '') || ' ', '') ||
      COALESCE(NULLIF(BTRIM(second_last_name), ''), '')
    ))`

	queries := map[string]string{
		"next page":     listUsers,
		"previous page": listUsersPrevious,
	}
	for name, query := range queries {
		t.Run(name, func(t *testing.T) {
			if !strings.Contains(query, normalizedNameExpression) {
				t.Fatalf("query does not compact optional name parts:\n%s", query)
			}
		})
	}
}
