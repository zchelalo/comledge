package getfile

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/filecommon"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	sharedstorage "github.com/zchelalo/comledge/apps/api/internal/shared/storage"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
	"github.com/zchelalo/comledge/apps/api/pkg/response"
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

type fileStore struct {
	ports.FileStore
	file domain.ArticleFile
}

func (store fileStore) ByID(context.Context, domain.ArticleFileID) (domain.ArticleFile, error) {
	return store.file, nil
}

type permissionReader struct{}

func (permissionReader) GlobalRules(
	context.Context,
	domain.UserID,
) (ports.AuthorizationActor, error) {
	return ports.AuthorizationActor{}, nil
}

func (permissionReader) TypeLevelRules(
	context.Context,
	domain.UserID,
	domain.ArticleTypeID,
	domain.ArticleLevelID,
) (ports.AuthorizationActor, error) {
	return ports.AuthorizationActor{}, nil
}

func (permissionReader) ArticleRules(
	_ context.Context,
	userID domain.UserID,
	articleID domain.ArticleID,
	_ domain.ArticleTypeID,
	_ domain.ArticleLevelID,
) (ports.AuthorizationActor, error) {
	return ports.AuthorizationActor{
		UserID: userID,
		ArticleUser: map[domain.ArticleID][]ports.AuthorizationRule{
			articleID: {{
				Permission: permissions.ArticleView,
				Effect:     enums.PermissionEffectAllow,
			}},
		},
	}, nil
}

type failingStorage struct {
	err error
}

func (storage failingStorage) PresignUpload(
	context.Context,
	string,
	string,
	time.Duration,
	bool,
) (string, time.Time, error) {
	return "", time.Time{}, nil
}

func (storage failingStorage) PresignDownload(
	context.Context,
	string,
	time.Duration,
	bool,
	string,
) (string, time.Time, error) {
	return "", time.Time{}, storage.err
}

func (storage failingStorage) Stat(
	context.Context,
	string,
) (sharedstorage.ObjectInfo, bool, error) {
	return sharedstorage.ObjectInfo{}, false, nil
}

func (storage failingStorage) Exists(context.Context, string) (bool, error) {
	return false, nil
}

func (storage failingStorage) Get(
	context.Context,
	string,
	int64,
) (sharedstorage.Object, error) {
	return sharedstorage.Object{}, nil
}

func (storage failingStorage) Delete(context.Context, string) error {
	return nil
}

func fixture(t *testing.T) (domain.Article, domain.ArticleType, domain.ArticleFile) {
	t.Helper()
	articleID, _ := domain.NewArticleID(uuid.NewV7())
	typeID, _ := domain.NewArticleTypeID(uuid.NewV7())
	levelID, _ := domain.NewArticleLevelID(uuid.NewV7())
	userID, _ := domain.NewUserID(uuid.NewV7())
	fileID, _ := domain.NewArticleFileID(uuid.NewV7())
	slug, _ := domain.NewSlug("article-file")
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
	file := domain.NewArticleFile(
		fileID,
		articleID,
		"manual.pdf",
		"articles/manual.pdf",
		"application/pdf",
		10,
		"s3",
		userID,
		false,
		now,
	)
	file.MarkAvailable(now)
	return article, articleType, file
}

func TestExecuteMapsPresignFailureToStorageUnavailable(t *testing.T) {
	article, articleType, file := fixture(t)
	cause := errors.New("s3 down")
	useCase := New(
		time.Minute,
		articleStore{article: article},
		fileStore{file: file},
		catalogStore{articleType: articleType},
		authorize.NewChecker(permissionReader{}),
		failingStorage{err: cause},
	)

	_, err := useCase.Execute(context.Background(), Command{
		ActorID:   article.OwnerID().UUID(),
		ArticleID: article.ID().UUID(),
		FileID:    file.ID().UUID(),
	})
	if !errors.Is(err, filecommon.ErrStorageUnavailable) {
		t.Fatalf("error = %v, want ErrStorageUnavailable", err)
	}
	if !errors.Is(err, cause) {
		t.Fatal("the storage cause was not preserved")
	}

	recorder := httptest.NewRecorder()
	response.WriteAppError(recorder, err, "request-id")
	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", recorder.Code)
	}
	body := recorder.Body.String()
	if !strings.Contains(body, `"code":"storage_unavailable"`) {
		t.Fatalf("body = %s", body)
	}
	if strings.Contains(body, "s3 down") || strings.Contains(body, "article.GetFile") {
		t.Fatalf("storage details leaked: %s", body)
	}
}

func TestExecutePreservesCancellationOnPresignFailure(t *testing.T) {
	article, articleType, file := fixture(t)
	useCase := New(
		time.Minute,
		articleStore{article: article},
		fileStore{file: file},
		catalogStore{articleType: articleType},
		authorize.NewChecker(permissionReader{}),
		failingStorage{err: context.Canceled},
	)

	_, err := useCase.Execute(context.Background(), Command{
		ActorID:   article.OwnerID().UUID(),
		ArticleID: article.ID().UUID(),
		FileID:    file.ID().UUID(),
	})
	if !errors.Is(err, context.Canceled) || errors.Is(err, filecommon.ErrStorageUnavailable) {
		t.Fatalf("error = %v, want the cancellation preserved", err)
	}
}
