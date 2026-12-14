package listsectionoptions

import (
	"context"
	"testing"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
)

type stubSections struct {
	ports.SectionStore
	sections []domain.Section
}

func (stub stubSections) List(
	context.Context,
	string,
	string,
	int32,
) ([]domain.Section, string, string, error) {
	return stub.sections, "next", "prev", nil
}

func TestExecuteReturnsSectionsAndCursors(t *testing.T) {
	id, _ := domain.NewSectionID(uuid.NewV7())
	userID, _ := domain.NewUserID(uuid.NewV7())
	slug, _ := domain.NewSlug("guide")
	item := domain.NewSection(
		id,
		nil,
		"Guide",
		slug,
		"",
		1,
		userID,
		time.Unix(0, 0),
	)

	result, err := New(stubSections{sections: []domain.Section{item}}).Execute(
		context.Background(),
		Command{ActorID: uuid.NewV7(), Limit: 20},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Sections) != 1 || result.Sections[0].ID() != id {
		t.Fatalf("sections = %#v, want %s", result.Sections, id)
	}
	if result.NextCursor != "next" || result.PrevCursor != "prev" {
		t.Fatalf("cursors = %q/%q", result.NextCursor, result.PrevCursor)
	}
}

func TestExecuteRejectsNilActor(t *testing.T) {
	if _, err := New(stubSections{}).Execute(
		context.Background(),
		Command{ActorID: uuid.Nil()},
	); err == nil {
		t.Fatal("expected an invalid actor error")
	}
}
