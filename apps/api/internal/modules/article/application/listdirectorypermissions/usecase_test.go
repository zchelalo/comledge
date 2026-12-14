package listdirectorypermissions

import (
	"context"
	"errors"
	"testing"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
)

type articleStore struct {
	ports.ArticleStore
	article domain.Article
}

func (store articleStore) ByID(context.Context, domain.ArticleID) (domain.Article, error) {
	return store.article, nil
}

type catalogStore struct {
	ports.CatalogStore
	articleType domain.ArticleType
}

func (store catalogStore) ArticleTypeByID(
	context.Context,
	domain.ArticleTypeID,
) (domain.ArticleType, error) {
	return store.articleType, nil
}

type permissionReader struct{ allowed map[string]bool }

func (reader permissionReader) GlobalRules(
	context.Context,
	domain.UserID,
) (ports.AuthorizationActor, error) {
	return ports.AuthorizationActor{}, nil
}

func (reader permissionReader) TypeLevelRules(
	context.Context,
	domain.UserID,
	domain.ArticleTypeID,
	domain.ArticleLevelID,
) (ports.AuthorizationActor, error) {
	return ports.AuthorizationActor{}, nil
}

func (reader permissionReader) ArticleRules(
	_ context.Context,
	userID domain.UserID,
	articleID domain.ArticleID,
	_ domain.ArticleTypeID,
	_ domain.ArticleLevelID,
) (ports.AuthorizationActor, error) {
	rules := make([]ports.AuthorizationRule, 0, len(reader.allowed))
	for permission, allowed := range reader.allowed {
		if allowed {
			rules = append(rules, ports.AuthorizationRule{
				Permission: permission,
				Effect:     enums.PermissionEffectAllow,
			})
		}
	}
	return ports.AuthorizationActor{
		UserID:      userID,
		ArticleUser: map[domain.ArticleID][]ports.AuthorizationRule{articleID: rules},
	}, nil
}

type directoryStore struct {
	permissions []ports.DirectoryPermission
}

func (store directoryStore) Permissions(
	context.Context,
	string,
	string,
	int32,
) (ports.DirectoryPage[ports.DirectoryPermission], error) {
	return ports.DirectoryPage[ports.DirectoryPermission]{
		Items:      store.permissions,
		NextCursor: "next",
		PrevCursor: "prev",
	}, nil
}

func fixture() (domain.Article, domain.ArticleType) {
	articleID, _ := domain.NewArticleID(uuid.NewV7())
	typeID, _ := domain.NewArticleTypeID(uuid.NewV7())
	levelID, _ := domain.NewArticleLevelID(uuid.NewV7())
	userID, _ := domain.NewUserID(uuid.NewV7())
	slug, _ := domain.NewSlug("article")
	now := time.Unix(0, 0)
	article := domain.RehydrateArticle(
		articleID,
		slug,
		typeID,
		levelID,
		nil,
		userID,
		userID,
		nil,
		nil,
		0,
		now,
		now,
		nil,
		nil,
	)
	articleType := domain.NewArticleType(typeID, "guide", "Guide", "", false, false, false, now)
	return article, articleType
}

func TestExecuteReturnsAuthorizedPermissionsAndCursors(t *testing.T) {
	article, articleType := fixture()
	userID, _ := domain.NewUserID(uuid.NewV7())
	checker := authorize.NewChecker(permissionReader{allowed: map[string]bool{
		permissions.ArticleView:              true,
		permissions.ArticleManagePermissions: true,
	}})
	store := directoryStore{permissions: []ports.DirectoryPermission{{
		ID:          userID.UUID(),
		Key:         "article.view",
		Description: "View",
	}}}

	result, err := New(
		articleStore{article: article},
		catalogStore{articleType: articleType},
		store,
		checker,
	).Execute(context.Background(), Command{
		ActorID:   article.OwnerID().UUID(),
		ArticleID: article.ID().UUID(),
		Limit:     20,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Permissions) != 1 || result.Permissions[0].Key != "article.view" {
		t.Fatalf("permissions = %#v", result.Permissions)
	}
	if result.NextCursor != "next" || result.PrevCursor != "prev" {
		t.Fatalf("cursors = %q/%q", result.NextCursor, result.PrevCursor)
	}
}

func TestExecuteHidesDirectoryWithoutArticlePermission(t *testing.T) {
	article, articleType := fixture()
	checker := authorize.NewChecker(permissionReader{})
	store := directoryStore{permissions: []ports.DirectoryPermission{{Key: "article.view"}}}

	_, err := New(
		articleStore{article: article},
		catalogStore{articleType: articleType},
		store,
		checker,
	).Execute(context.Background(), Command{
		ActorID:   article.OwnerID().UUID(),
		ArticleID: article.ID().UUID(),
		Limit:     20,
	})
	if !errors.Is(err, ports.ErrArticleNotFound) {
		t.Fatalf("error = %v, want ErrArticleNotFound", err)
	}
}
