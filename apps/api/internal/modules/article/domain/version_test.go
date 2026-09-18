package domain

import (
	"encoding/json"
	"testing"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/pkg/enums"
)

func TestVersionArchiveMakesVersionImmutable(t *testing.T) {
	versionID, _ := NewVersionID(uuid.NewV7())
	articleID, _ := NewArticleID(uuid.NewV7())
	title, _ := NewTitle("Title")
	userID, _ := NewUserID(uuid.NewV7())
	version, err := NewVersion(
		versionID,
		articleID,
		1,
		title,
		json.RawMessage(`{}`),
		"content",
		enums.ArticleVersionStatusPublished,
		userID,
		userID,
		time.Unix(0, 0),
	)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1, 0)
	version.Archive(now)
	if version.Status() != enums.ArticleVersionStatusArchived || version.ArchivedAt() == nil ||
		!version.ArchivedAt().Equal(now) {
		t.Fatalf("version was not archived: %#v", version)
	}
	if err := version.UpdateContent(title, json.RawMessage(`{"updated":true}`), "updated", userID, time.Unix(2, 0)); err == nil {
		t.Fatal("UpdateContent() unexpectedly succeeded for archived version")
	}
}
