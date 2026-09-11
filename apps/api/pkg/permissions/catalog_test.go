package permissions

import "testing"

func TestCatalogScopes(t *testing.T) {
	tests := []struct {
		name, key string
		scope     Scope
		allowed   bool
	}{
		{"system admin user", SystemAdmin, ScopeGlobalUser, true},
		{"system admin role", SystemAdmin, ScopeGlobalRole, false},
		{"management role", UserManage, ScopeGlobalRole, true},
		{"article create article", ArticleCreate, ScopeArticle, false},
		{"article view article", ArticleView, ScopeArticle, true},
		{"article export article", ArticleExport, ScopeArticle, true},
		{"article assign article", ArticleAssign, ScopeArticle, true},
		{"article change status article", ArticleChangeStatus, ScopeArticle, true},
		{"unknown", "unknown.permission", ScopeGlobalUser, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := AllowsScope(test.key, test.scope); got != test.allowed {
				t.Fatalf("AllowsScope(%q, %q) = %v, want %v", test.key, test.scope, got, test.allowed)
			}
		})
	}
}
