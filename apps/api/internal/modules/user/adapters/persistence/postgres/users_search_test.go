package postgres

import (
	"bufio"
	"os"
	"strings"
	"testing"
)

func TestListUsersSearchCompactsOptionalNameParts(t *testing.T) {
	source, err := os.ReadFile("queries/users.sql")
	if err != nil {
		t.Fatalf("read users queries: %v", err)
	}

	normalizedNameExpression := `lower(BTRIM(
      COALESCE(NULLIF(BTRIM(first_name), '') || ' ', '') ||
      COALESCE(NULLIF(BTRIM(second_name), '') || ' ', '') ||
      COALESCE(NULLIF(BTRIM(first_last_name), '') || ' ', '') ||
      COALESCE(NULLIF(BTRIM(second_last_name), ''), '')
    ))`
	queries := parseUserQueries(t, string(source))

	for _, name := range []string{"ListUsers", "ListUsersPrevious"} {
		t.Run(name, func(t *testing.T) {
			query, ok := queries[name]
			if !ok {
				t.Fatalf("query %q not found", name)
			}
			if !strings.Contains(query, normalizedNameExpression) {
				t.Fatalf("query %q does not compact optional name parts:\n%s", name, query)
			}
		})
	}
}

func parseUserQueries(t *testing.T, source string) map[string]string {
	t.Helper()

	queries := make(map[string]string)
	var name string
	var body strings.Builder
	flush := func() {
		if name != "" {
			queries[name] = body.String()
		}
	}

	scanner := bufio.NewScanner(strings.NewReader(source))
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "-- name: ") {
			flush()
			fields := strings.Fields(strings.TrimPrefix(line, "-- name: "))
			if len(fields) == 0 {
				t.Fatalf("malformed query header: %q", line)
			}
			name = fields[0]
			body.Reset()
			continue
		}
		if name != "" {
			body.WriteString(line)
			body.WriteByte('\n')
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatalf("scan users queries: %v", err)
	}
	flush()

	return queries
}
