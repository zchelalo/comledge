package postgres

import (
	"testing"
	"time"
	"uuid"

	articledb "github.com/zchelalo/comledge/apps/api/internal/db/sqlc/article"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
)

func TestShortArticleCandidatePageDoesNotReturnCursors(t *testing.T) {
	rows := []articleListRow{{article: articledb.Article{ID: uuid.NewV7()}}}
	next, prev := articleCursors(rows, "", false, domain.ArticleCollectionAll, "")
	if next != "" || prev != "" {
		t.Fatalf("cursors = (%q, %q)", next, prev)
	}
}

func TestContinueArticleCursorIncludesUpdatedAt(t *testing.T) {
	updatedAt := time.Now().UTC().Truncate(time.Microsecond)
	row := articleListRow{article: articledb.Article{
		ID:        uuid.NewV7(),
		UpdatedAt: ts(updatedAt),
	}}
	next, _ := articleCursors(
		[]articleListRow{row},
		"",
		true,
		domain.ArticleCollectionContinue,
		"",
	)
	decoded, err := decodeArticleCursor(next)
	if err != nil {
		t.Fatal(err)
	}
	if decoded.UpdatedAt == nil || !decoded.UpdatedAt.Equal(updatedAt) {
		t.Fatalf("cursor updated_at=%v", decoded.UpdatedAt)
	}
}

func TestUpdatedSortCursorIncludesUpdatedAt(t *testing.T) {
	updatedAt := time.Now().UTC().Truncate(time.Microsecond)
	row := articleListRow{article: articledb.Article{
		ID:        uuid.NewV7(),
		UpdatedAt: ts(updatedAt),
	}}
	next, _ := articleCursors(
		[]articleListRow{row},
		"",
		true,
		domain.ArticleCollectionAll,
		"updated",
	)
	decoded, err := decodeArticleCursor(next)
	if err != nil {
		t.Fatal(err)
	}
	if decoded.UpdatedAt == nil || !decoded.UpdatedAt.Equal(updatedAt) {
		t.Fatalf("cursor updated_at=%v", decoded.UpdatedAt)
	}
}

func TestArticleFiltersMapAuthorizationCandidates(t *testing.T) {
	actorID, _ := domain.NewUserID(uuid.NewV7())
	viewTypeID, _ := domain.NewArticleTypeID(uuid.NewV7())
	viewLevelID, _ := domain.NewArticleLevelID(uuid.NewV7())
	editTypeID, _ := domain.NewArticleTypeID(uuid.NewV7())
	editLevelID, _ := domain.NewArticleLevelID(uuid.NewV7())

	filters := articleFilters(ports.ArticleListQuery{
		ActorID:      actorID,
		Collection:   domain.ArticleCollectionContinue,
		AllowAllView: true,
		ViewTypeIDs:  []domain.ArticleTypeID{viewTypeID},
		ViewLevelIDs: []domain.ArticleLevelID{viewLevelID},
		EditTypeIDs:  []domain.ArticleTypeID{editTypeID},
		EditLevelIDs: []domain.ArticleLevelID{editLevelID},
		Limit:        10,
	})

	if !filters.AllowAllView || filters.AllowAllEdit {
		t.Fatalf("allow all view=%t edit=%t", filters.AllowAllView, filters.AllowAllEdit)
	}
	if len(filters.ViewTypeIds) != 1 || filters.ViewTypeIds[0] != viewTypeID.UUID() {
		t.Fatalf("view type ids=%v", filters.ViewTypeIds)
	}
	if len(filters.ViewLevelIds) != 1 || filters.ViewLevelIds[0] != viewLevelID.UUID() {
		t.Fatalf("view level ids=%v", filters.ViewLevelIds)
	}
	if len(filters.EditTypeIds) != 1 || filters.EditTypeIds[0] != editTypeID.UUID() {
		t.Fatalf("edit type ids=%v", filters.EditTypeIds)
	}
	if len(filters.EditLevelIds) != 1 || filters.EditLevelIds[0] != editLevelID.UUID() {
		t.Fatalf("edit level ids=%v", filters.EditLevelIds)
	}
}

func TestArticleTypeFromListRowPreservesOwnerCapabilities(t *testing.T) {
	typeID := uuid.NewV7()
	now := time.Now().UTC().Truncate(time.Microsecond)
	value, err := typeFrom(articleTypeFromListRow(articledb.ListArticlesRow{
		ArticleTypeID:                 typeID,
		TypeKey:                       "guide",
		TypeName:                      "Guide",
		TypeDescription:               text("Description"),
		TypeOwnerCanEdit:              true,
		TypeOwnerCanManagePermissions: true,
		TypeRequiresPublication:       true,
		TypeCreatedAt:                 ts(now),
		TypeUpdatedAt:                 ts(now),
	}))
	if err != nil {
		t.Fatal(err)
	}
	if value.ID().UUID() != typeID || !value.OwnerCanEdit() || !value.OwnerCanManagePermissions() || !value.RequiresPublication() {
		t.Fatalf("article type=%#v", value)
	}
}
