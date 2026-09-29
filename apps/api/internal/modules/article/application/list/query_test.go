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

func TestArticleQueryUsesUpdatedSortWithoutContinueCollection(t *testing.T) {
	query, _, err := articleQuery(Command{
		ActorID: uuid.NewV7(),
		Limit:   10,
		Sort:    "updated",
	})
	if err != nil {
		t.Fatal(err)
	}
	if query.Sort != "updated" {
		t.Fatalf("Sort = %q, want updated", query.Sort)
	}
	if query.Collection.String() != "" {
		t.Fatalf("Collection = %q, want empty", query.Collection.String())
	}
}

func TestArticleQueryRejectsUnknownSort(t *testing.T) {
	_, _, err := articleQuery(Command{
		ActorID: uuid.NewV7(),
		Limit:   10,
		Sort:    "popular",
	})
	if err == nil {
		t.Fatal("articleQuery accepted an unknown sort")
	}
}
