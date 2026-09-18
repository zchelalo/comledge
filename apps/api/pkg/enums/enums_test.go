package enums

import "testing"

func TestParsePermissionEffect(t *testing.T) {
	effect, err := ParsePermissionEffect(" allow ")
	if err != nil {
		t.Fatalf("ParsePermissionEffect returned error: %v", err)
	}
	if effect != PermissionEffectAllow {
		t.Fatalf("expected %q, got %q", PermissionEffectAllow, effect)
	}
}

func TestParseArticleVersionStatusRejectsUnknownValue(t *testing.T) {
	if _, err := ParseArticleVersionStatus("deleted"); err == nil {
		t.Fatal("expected unknown article version status to be rejected")
	}
}

func TestParseArticleFileStatusRejectsUnknownValue(t *testing.T) {
	if _, err := ParseArticleFileStatus("pending"); err == nil {
		t.Fatal("expected unknown article file status to be rejected")
	}
}

func TestEnumValues(t *testing.T) {
	values := []struct {
		name  string
		value string
		valid func() bool
	}{
		{"permission allow", PermissionEffectAllow.String(), PermissionEffectAllow.Valid},
		{"permission deny", PermissionEffectDeny.String(), PermissionEffectDeny.Valid},
		{"version draft", ArticleVersionStatusDraft.String(), ArticleVersionStatusDraft.Valid},
		{"version published", ArticleVersionStatusPublished.String(), ArticleVersionStatusPublished.Valid},
		{"version archived", ArticleVersionStatusArchived.String(), ArticleVersionStatusArchived.Valid},
		{"file uploading", ArticleFileStatusUploading.String(), ArticleFileStatusUploading.Valid},
		{"file available", ArticleFileStatusAvailable.String(), ArticleFileStatusAvailable.Valid},
		{"file error", ArticleFileStatusError.String(), ArticleFileStatusError.Valid},
		{"file deleted", ArticleFileStatusDeleted.String(), ArticleFileStatusDeleted.Valid},
	}

	for _, test := range values {
		t.Run(test.name, func(t *testing.T) {
			if !test.valid() || test.value == "" {
				t.Fatalf("expected valid non-empty enum value, got %q", test.value)
			}
		})
	}
}
