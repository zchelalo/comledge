package permissions

import (
	"reflect"
	"testing"
)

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
		{"article publish own global user", ArticlePublishOwn, ScopeGlobalUser, true},
		{"article publish own global role", ArticlePublishOwn, ScopeGlobalRole, true},
		{"article publish own article", ArticlePublishOwn, ScopeArticle, false},
		{"article archive own global user", ArticleArchiveOwn, ScopeGlobalUser, true},
		{"article archive own article", ArticleArchiveOwn, ScopeArticle, false},
		{"article delete own global role", ArticleDeleteOwn, ScopeGlobalRole, true},
		{"article delete own article", ArticleDeleteOwn, ScopeArticle, false},
		{"article reassign owner own global user", ArticleReassignOwnerOwn, ScopeGlobalUser, true},
		{"article reassign owner own article", ArticleReassignOwnerOwn, ScopeArticle, false},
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

func TestScopesReturnsStableOrder(t *testing.T) {
	want := []Scope{ScopeGlobalUser, ScopeGlobalRole, ScopeArticleType, ScopeArticleLevel, ScopeArticle}
	if got := Scopes(ArticleView); !reflect.DeepEqual(got, want) {
		t.Fatalf("Scopes(%q) = %v, want %v", ArticleView, got, want)
	}
	if got := Scopes(SystemAdmin); !reflect.DeepEqual(got, []Scope{ScopeGlobalUser}) {
		t.Fatalf("Scopes(%q) = %v", SystemAdmin, got)
	}
}

func TestGlobalKeysReturnsOnlyGloballyApplicableCatalogEntries(t *testing.T) {
	keys := GlobalKeys()
	if len(keys) == 0 || keys[0] != SystemAdmin {
		t.Fatalf("GlobalKeys() = %v", keys)
	}
	seen := make(map[string]struct{}, len(keys))
	for _, key := range keys {
		if _, exists := seen[key]; exists {
			t.Fatalf("duplicate key %q", key)
		}
		seen[key] = struct{}{}
		if !AllowsScope(key, ScopeGlobalUser) && !AllowsScope(key, ScopeGlobalRole) {
			t.Fatalf("non-global key %q", key)
		}
	}
	expected := 0
	for key := range scopes {
		if AllowsScope(key, ScopeGlobalUser) || AllowsScope(key, ScopeGlobalRole) {
			expected++
		}
	}
	if len(keys) != expected {
		t.Fatalf("GlobalKeys() returned %d keys, want %d", len(keys), expected)
	}
}
