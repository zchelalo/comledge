package list

import (
	"testing"
	"uuid"
)

func TestArticleQueryPreservesUnsectionedFilter(t *testing.T) {
	query, _, err := articleQuery(Command{
		ActorID:     uuid.NewV7(),
		Limit:       20,
		SectionNone: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !query.SectionNone {
		t.Fatal("SectionNone = false, want true")
	}
	if query.SectionID != nil {
		t.Fatal("SectionID must remain nil for the unsectioned filter")
	}
}
