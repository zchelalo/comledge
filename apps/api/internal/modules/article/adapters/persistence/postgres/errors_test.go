package postgres

import (
	"context"
	"errors"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	articledb "github.com/zchelalo/comledge/apps/api/internal/db/sqlc/article"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
)

type linkQueryStub struct {
	rows []articledb.ArticleVersionLink
	err  error
}

func (stub *linkQueryStub) CreateVersionLink(context.Context, articledb.CreateVersionLinkParams) error {
	return nil
}

func (stub *linkQueryStub) ListLinksByVersion(
	context.Context,
	articledb.ListLinksByVersionParams,
) ([]articledb.ArticleVersionLink, error) {
	return stub.rows, stub.err
}

func TestLinkRepositoryListByVersionMapsDatabaseError(t *testing.T) {
	cause := errors.New("connection reset")
	repository := &LinkRepository{q: &linkQueryStub{err: cause}}
	versionID, _ := domain.NewVersionID(uuid.NewV7())

	_, _, err := repository.ListByVersion(context.Background(), versionID, "", 10)

	assertPersistenceError(t, err, "article.LinkRepository.ListByVersion", cause)
}

func TestLinkRepositoryListByVersionRejectsInvalidCursor(t *testing.T) {
	repository := &LinkRepository{q: &linkQueryStub{}}
	versionID, _ := domain.NewVersionID(uuid.NewV7())

	_, _, err := repository.ListByVersion(context.Background(), versionID, "not-a-cursor", 10)

	if !errors.Is(err, apperror.ErrInvalidCursor) {
		t.Fatalf("error = %v, want invalid cursor", err)
	}
}

func TestLinkRepositoryListByVersionMapsInvalidStoredRow(t *testing.T) {
	repository := &LinkRepository{q: &linkQueryStub{rows: []articledb.ArticleVersionLink{{
		SourceVersionID: uuid.NewV7(),
		TargetArticleID: uuid.NewV7(),
	}}}}
	versionID, _ := domain.NewVersionID(uuid.NewV7())

	_, _, err := repository.ListByVersion(context.Background(), versionID, "", 10)

	assertMappingError(t, err, "article.LinkRepository.ListByVersion.created_at")
}

type catalogQueryStub struct {
	err    error
	levels []articledb.ArticleLevel
	types  []articledb.ArticleType
}

func (*catalogQueryStub) CreateArticleType(context.Context, articledb.CreateArticleTypeParams) error {
	return nil
}

func (*catalogQueryStub) GetArticleTypeByID(context.Context, uuid.UUID) (articledb.ArticleType, error) {
	return articledb.ArticleType{}, nil
}

func (*catalogQueryStub) GetArticleTypeByKey(context.Context, string) (articledb.ArticleType, error) {
	return articledb.ArticleType{}, nil
}

func (*catalogQueryStub) GetArticleTypeByIDForUpdate(context.Context, uuid.UUID) (articledb.ArticleType, error) {
	return articledb.ArticleType{}, nil
}

func (*catalogQueryStub) UpdateArticleType(context.Context, articledb.UpdateArticleTypeParams) (int64, error) {
	return 0, nil
}

func (*catalogQueryStub) CreateArticleLevel(context.Context, articledb.CreateArticleLevelParams) error {
	return nil
}

func (*catalogQueryStub) GetArticleLevelByID(context.Context, uuid.UUID) (articledb.ArticleLevel, error) {
	return articledb.ArticleLevel{}, nil
}

func (*catalogQueryStub) GetArticleLevelByKey(context.Context, string) (articledb.ArticleLevel, error) {
	return articledb.ArticleLevel{}, nil
}

func (*catalogQueryStub) GetArticleLevelByIDForUpdate(context.Context, uuid.UUID) (articledb.ArticleLevel, error) {
	return articledb.ArticleLevel{}, nil
}

func (*catalogQueryStub) UpdateArticleLevel(context.Context, articledb.UpdateArticleLevelParams) (int64, error) {
	return 0, nil
}

func (stub *catalogQueryStub) ListArticleTypes(
	context.Context,
	articledb.ListArticleTypesParams,
) ([]articledb.ArticleType, error) {
	return stub.types, stub.err
}

func (*catalogQueryStub) ListArticleTypesPrevious(
	context.Context,
	articledb.ListArticleTypesPreviousParams,
) ([]articledb.ArticleType, error) {
	return nil, nil
}

func (stub *catalogQueryStub) ListArticleLevels(
	context.Context,
	articledb.ListArticleLevelsParams,
) ([]articledb.ArticleLevel, error) {
	return stub.levels, stub.err
}

func (*catalogQueryStub) ActiveArticleTypeIDs(context.Context) ([]uuid.UUID, error) {
	return nil, nil
}

func (*catalogQueryStub) ActiveArticleLevelIDs(context.Context) ([]uuid.UUID, error) {
	return nil, nil
}

func (*catalogQueryStub) ListArticleLevelsPrevious(
	context.Context,
	articledb.ListArticleLevelsPreviousParams,
) ([]articledb.ArticleLevel, error) {
	return nil, nil
}

func TestCatalogRepositoryListArticleTypesRejectsInvalidCursor(t *testing.T) {
	repository := &CatalogRepository{q: &catalogQueryStub{}}

	_, _, _, err := repository.ListArticleTypes(context.Background(), "", "not-a-cursor", 10)

	if !errors.Is(err, apperror.ErrInvalidCursor) {
		t.Fatalf("error = %v, want invalid cursor", err)
	}
}

func TestCatalogRepositoryListArticleTypesMapsDatabaseError(t *testing.T) {
	cause := errors.New("connection reset")
	repository := &CatalogRepository{q: &catalogQueryStub{err: cause}}

	_, _, _, err := repository.ListArticleTypes(context.Background(), "", "", 10)

	assertPersistenceError(t, err, "article.CatalogRepository.ListArticleTypes", cause)
}

func TestCatalogRepositoryListArticleTypesMapsInvalidStoredRow(t *testing.T) {
	repository := &CatalogRepository{q: &catalogQueryStub{types: []articledb.ArticleType{{
		ID:  uuid.NewV7(),
		Key: "guide",
	}}}}

	_, _, _, err := repository.ListArticleTypes(context.Background(), "", "", 10)

	assertMappingError(t, err, "article.CatalogRepository.ListArticleTypes")
}

func TestCatalogRepositoryListArticleLevelsMapsValidStoredRow(t *testing.T) {
	stored := articledb.ArticleLevel{
		ID:        uuid.NewV7(),
		Key:       "advanced",
		Name:      "Advanced",
		CreatedAt: pgtype.Timestamptz{Time: time.Now(), Valid: true},
		UpdatedAt: pgtype.Timestamptz{Time: time.Now(), Valid: true},
	}
	repository := &CatalogRepository{q: &catalogQueryStub{levels: []articledb.ArticleLevel{stored}}}

	levels, _, _, err := repository.ListArticleLevels(context.Background(), "", "", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(levels) != 1 || levels[0].ID().UUID() != stored.ID {
		t.Fatalf("levels = %#v", levels)
	}
}

func TestCatalogRepositoryListArticleLevelsMapsInvalidStoredRow(t *testing.T) {
	repository := &CatalogRepository{q: &catalogQueryStub{levels: []articledb.ArticleLevel{{
		ID:  uuid.NewV7(),
		Key: "advanced",
	}}}}

	_, _, _, err := repository.ListArticleLevels(context.Background(), "", "", 10)

	assertMappingError(t, err, "article.CatalogRepository.ListArticleLevels")
}

func assertPersistenceError(t *testing.T, err error, op string, cause error) {
	t.Helper()
	assertTypedError(t, err, op, "persistence_error")
	if !errors.Is(err, cause) {
		t.Fatalf("error = %v, want preserved cause %v", err, cause)
	}
}

func assertMappingError(t *testing.T, err error, op string) {
	t.Helper()
	assertTypedError(t, err, op, "persistence_mapping_error")
}

func assertTypedError(t *testing.T, err error, op, code string) {
	t.Helper()
	appErr, ok := apperror.As(err)
	if !ok {
		t.Fatalf("error = %v, want typed application error", err)
	}
	if appErr.Op != op || appErr.Code != code {
		t.Fatalf("error = %#v, want op %q code %q", appErr, op, code)
	}
}

func TestArticleWriteErrorMapsSlugConflict(t *testing.T) {
	for _, constraint := range []string{"article_slug_routes_pkey", "articles_slug_active_idx"} {
		cause := &pgconn.PgError{Code: "23505", ConstraintName: constraint}

		err := mapArticleWriteError("article.ArticleRepository.Update", cause)

		if !errors.Is(err, ports.ErrSlugTaken) {
			t.Fatalf("constraint %q: error = %v, want slug conflict", constraint, err)
		}
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.ConstraintName != constraint {
			t.Fatalf("constraint %q: the driver cause was not preserved", constraint)
		}
		if appErr, ok := apperror.As(err); !ok || appErr.Op != "article.ArticleRepository.Update" {
			t.Fatalf("constraint %q: error = %#v, want the operation", constraint, err)
		}
	}
}

func TestArticleWriteErrorKeepsOtherConflictsGeneric(t *testing.T) {
	err := mapArticleWriteError(
		"article.ArticleRepository.Create",
		&pgconn.PgError{Code: "23505", ConstraintName: "article_versions_pkey"},
	)

	if errors.Is(err, ports.ErrSlugTaken) {
		t.Fatalf("error = %v, an unrelated conflict must not look like a slug conflict", err)
	}
	assertTypedError(t, err, "article.ArticleRepository.Create", "persistence_conflict")
}

type cleanupLimitStub struct {
	fileQueries
	called bool
}

func (stub *cleanupLimitStub) ListStaleArticleFilesForCleanup(
	context.Context,
	articledb.ListStaleArticleFilesForCleanupParams,
) ([]articledb.ArticleFile, error) {
	stub.called = true
	return nil, nil
}

func (stub *cleanupLimitStub) ListStaleInlineImagesForCleanup(
	context.Context,
	articledb.ListStaleInlineImagesForCleanupParams,
) ([]articledb.ArticleFile, error) {
	stub.called = true
	return nil, nil
}

func TestCleanupListsRejectInvalidLimits(t *testing.T) {
	for _, limit := range []int32{0, -1} {
		stub := &cleanupLimitStub{}
		repository := &FileRepository{q: stub}

		_, err := repository.ListStaleForCleanup(context.Background(), time.Now(), time.Now(), limit)
		if !errors.Is(err, apperror.ErrInvalidLimit) {
			t.Fatalf("limit %d: list stale error = %v, want invalid limit", limit, err)
		}

		_, err = repository.ListStaleInlineImagesForCleanup(context.Background(), time.Now(), limit)
		if !errors.Is(err, apperror.ErrInvalidLimit) {
			t.Fatalf("limit %d: list inline error = %v, want invalid limit", limit, err)
		}

		if stub.called {
			t.Fatalf("limit %d: an invalid limit reached the query", limit)
		}
	}
}
