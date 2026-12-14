//go:build integration

package v1

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/adapters/persistence/postgres"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	articlecreate "github.com/zchelalo/comledge/apps/api/internal/modules/article/application/create"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listcreateleveloptions"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listcreatetypeoptions"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listleveloptions"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listsectionoptions"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listtypeoptions"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/clock"
	"github.com/zchelalo/comledge/apps/api/internal/shared/idgen"
	txpostgres "github.com/zchelalo/comledge/apps/api/internal/shared/tx/postgres"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
)

// This integration test runs only against a disposable, already migrated
// PostgreSQL database provided through COMLEDGE_TEST_DATABASE_URL. It exercises
// the real HTTP route with persisted grants, the real authorization reader, and
// the real create use case, proving that the advertised create options match the
// pairs POST /articles actually accepts.
func TestCreateOptionsMatchRealAuthorization(t *testing.T) {
	dsn := os.Getenv("COMLEDGE_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("COMLEDGE_TEST_DATABASE_URL is not set; skipping create options integration test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatalf("parse test database dsn: %v", err)
	}
	config.MaxConns = 4
	config.MinConns = 0
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatalf("connect to test database: %v", err)
	}
	t.Cleanup(pool.Close)
	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("ping test database: %v", err)
	}
	var permissionID uuid.UUID
	if err := pool.QueryRow(
		ctx,
		`SELECT id FROM permissions WHERE key = $1`,
		permissions.ArticleCreate,
	).Scan(&permissionID); err != nil {
		t.Fatalf("test database missing %s permission: %v", permissions.ArticleCreate, err)
	}
	var probe int
	if err := pool.QueryRow(ctx, `SELECT 1 FROM article_types LIMIT 1`).Scan(&probe); err != nil &&
		!errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("test database is not migrated: %v", err)
	}

	fixture := seedCreateOptionsFixture(t, ctx, pool, permissionID)
	router := createOptionsRouter(pool)

	// Actor A: only T1 is offered, and only L1 is offered for it.
	types := getCreateTypes(t, router, fixture.actorA)
	if len(types) != 1 || types[0] != fixture.type1 {
		t.Fatalf("actor A create types = %v, want only %s", types, fixture.type1)
	}
	// A type-level allow expands to every active level unless a level rule
	// denies it, so the catalog legitimately includes levels created by other
	// tests. Assert this fixture's allow and deny instead of a global list.
	levels := getCreateLevels(t, router, fixture.actorA, fixture.type1)
	if !containsID(levels, fixture.level1) {
		t.Fatalf("actor A levels for T1 = %v, want to include %s", levels, fixture.level1)
	}
	if containsID(levels, fixture.level2) {
		t.Fatalf("actor A levels for T1 = %v, must exclude denied %s", levels, fixture.level2)
	}
	if got := getCreateLevels(t, router, fixture.actorA, fixture.type2); len(got) != 0 {
		t.Fatalf("actor A levels for T2 = %v, want empty", got)
	}

	// Actor B has no grants at all.
	if got := getCreateTypes(t, router, fixture.actorB); len(got) != 0 {
		t.Fatalf("actor B create types = %v, want empty", got)
	}
	if got := getCreateLevels(t, router, fixture.actorB, fixture.type1); len(got) != 0 {
		t.Fatalf("actor B levels for T1 = %v, want empty", got)
	}

	// Without the create intent, the catalog is unfiltered and still includes
	// both fixture types. Scope the lookup to this run's unique search term and
	// assert the concrete ids so foreign rows from other tests cannot satisfy
	// or break the check.
	unfiltered := getTypes(t, router, fixture.actorA, fixture.slug)
	if !containsID(unfiltered, fixture.type1) || !containsID(unfiltered, fixture.type2) {
		t.Fatalf("unfiltered types = %v, want to include %s and %s", unfiltered, fixture.type1, fixture.type2)
	}

	// A malformed level request is a 400.
	if status := getCreateLevelsStatus(t, router, fixture.actorA, "not-a-uuid"); status != http.StatusBadRequest {
		t.Fatalf("levels with invalid type status = %d, want 400", status)
	}

	// POST /articles agrees with the offered options.
	if status := createArticle(t, router, fixture.actorA, fixture.type1, fixture.level1); status != http.StatusCreated {
		t.Fatalf("actor A create T1+L1 status = %d, want 201", status)
	}
	if status := createArticle(t, router, fixture.actorA, fixture.type1, fixture.level2); status != http.StatusForbidden {
		t.Fatalf("actor A create T1+L2 status = %d, want 403", status)
	}
	if status := createArticle(t, router, fixture.actorA, fixture.type2, fixture.level1); status != http.StatusForbidden {
		t.Fatalf("actor A create T2+L1 status = %d, want 403", status)
	}
	if status := createArticle(t, router, fixture.actorB, fixture.type1, fixture.level1); status != http.StatusForbidden {
		t.Fatalf("actor B create T1+L1 status = %d, want 403", status)
	}
}

type createOptionsFixture struct {
	actorA uuid.UUID
	actorB uuid.UUID
	level1 uuid.UUID
	level2 uuid.UUID
	type1  uuid.UUID
	type2  uuid.UUID
	// slug is the unique term baked into this run's type names, used to scope
	// searches to fixture rows only.
	slug string
}

func seedCreateOptionsFixture(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	permissionID uuid.UUID,
) createOptionsFixture {
	t.Helper()
	base := uuid.NewV7()
	unique := base.String()[24:]
	fixture := createOptionsFixture{
		actorA: createOptionsID(base, 1),
		actorB: createOptionsID(base, 2),
		level1: createOptionsID(base, 3),
		level2: createOptionsID(base, 4),
		type1:  createOptionsID(base, 5),
		type2:  createOptionsID(base, 6),
		slug:   unique,
	}
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		// Articles reference their draft/published versions, so clear the
		// version pointers first, then delete versions and articles.
		if _, err := pool.Exec(
			cleanupCtx,
			`UPDATE articles
			    SET draft_version_id = NULL, published_version_id = NULL
			  WHERE created_by = ANY($1)`,
			[]uuid.UUID{fixture.actorA, fixture.actorB},
		); err != nil {
			t.Errorf("cleanup integration article version pointers: %v", err)
		}
		if _, err := pool.Exec(
			cleanupCtx,
			`DELETE FROM article_versions WHERE article_id IN (
			   SELECT id FROM articles WHERE created_by = ANY($1)
			 )`,
			[]uuid.UUID{fixture.actorA, fixture.actorB},
		); err != nil {
			t.Errorf("cleanup integration versions: %v", err)
		}
		// Slug routes keep a foreign key to their article and are only removed by
		// the soft-delete trigger, so a hard delete must clear them first.
		if _, err := pool.Exec(
			cleanupCtx,
			`DELETE FROM article_slug_routes WHERE article_id IN (
			   SELECT id FROM articles WHERE created_by = ANY($1)
			 )`,
			[]uuid.UUID{fixture.actorA, fixture.actorB},
		); err != nil {
			t.Errorf("cleanup integration slug routes: %v", err)
		}
		if _, err := pool.Exec(
			cleanupCtx,
			`DELETE FROM articles WHERE created_by = ANY($1)`,
			[]uuid.UUID{fixture.actorA, fixture.actorB},
		); err != nil {
			t.Errorf("cleanup integration articles: %v", err)
		}
		if _, err := pool.Exec(
			cleanupCtx,
			`DELETE FROM user_article_type_permissions WHERE user_id = ANY($1)`,
			[]uuid.UUID{fixture.actorA, fixture.actorB},
		); err != nil {
			t.Errorf("cleanup integration type grants: %v", err)
		}
		if _, err := pool.Exec(
			cleanupCtx,
			`DELETE FROM user_article_level_permissions WHERE user_id = ANY($1)`,
			[]uuid.UUID{fixture.actorA, fixture.actorB},
		); err != nil {
			t.Errorf("cleanup integration level grants: %v", err)
		}
		if _, err := pool.Exec(
			cleanupCtx,
			`DELETE FROM users WHERE id = ANY($1)`,
			[]uuid.UUID{fixture.actorA, fixture.actorB},
		); err != nil {
			t.Errorf("cleanup integration users: %v", err)
		}
		if _, err := pool.Exec(
			cleanupCtx,
			`DELETE FROM article_types WHERE id = ANY($1)`,
			[]uuid.UUID{fixture.type1, fixture.type2},
		); err != nil {
			t.Errorf("cleanup integration types: %v", err)
		}
		if _, err := pool.Exec(
			cleanupCtx,
			`DELETE FROM article_levels WHERE id = ANY($1)`,
			[]uuid.UUID{fixture.level1, fixture.level2},
		); err != nil {
			t.Errorf("cleanup integration levels: %v", err)
		}
	})

	for index, actor := range []uuid.UUID{fixture.actorA, fixture.actorB} {
		if _, err := pool.Exec(
			ctx,
			`INSERT INTO users (id, email, password_hash) VALUES ($1, $2, 'integration')`,
			actor,
			fmt.Sprintf("it-create-options-%d-%s@example.com", index, unique),
		); err != nil {
			t.Fatalf("seed user: %v", err)
		}
	}
	for index, typeID := range []uuid.UUID{fixture.type1, fixture.type2} {
		if _, err := pool.Exec(
			ctx,
			`INSERT INTO article_types (id, key, name) VALUES ($1, $2, $3)`,
			typeID,
			fmt.Sprintf("it-create-type-%d-%s", index, unique),
			fmt.Sprintf("IT Create Type %d %s", index, unique),
		); err != nil {
			t.Fatalf("seed article type: %v", err)
		}
	}
	for index, levelID := range []uuid.UUID{fixture.level1, fixture.level2} {
		if _, err := pool.Exec(
			ctx,
			`INSERT INTO article_levels (id, key, name, sort_order) VALUES ($1, $2, $3, $4)`,
			levelID,
			fmt.Sprintf("it-create-level-%d-%s", index, unique),
			fmt.Sprintf("IT Create Level %d %s", index, unique),
			index,
		); err != nil {
			t.Fatalf("seed article level: %v", err)
		}
	}
	if _, err := pool.Exec(
		ctx,
		`INSERT INTO user_article_type_permissions
		   (user_id, article_type_id, permission_id, effect, granted_by)
		 VALUES ($1, $2, $3, $4, $1)`,
		fixture.actorA,
		fixture.type1,
		permissionID,
		string(enums.PermissionEffectAllow),
	); err != nil {
		t.Fatalf("seed type allow: %v", err)
	}
	if _, err := pool.Exec(
		ctx,
		`INSERT INTO user_article_level_permissions
		   (user_id, article_level_id, permission_id, effect, granted_by)
		 VALUES ($1, $2, $3, $4, $1)`,
		fixture.actorA,
		fixture.level2,
		permissionID,
		string(enums.PermissionEffectDeny),
	); err != nil {
		t.Fatalf("seed level deny: %v", err)
	}
	return fixture
}

func createOptionsID(base uuid.UUID, suffix byte) uuid.UUID {
	id := base
	id[15] = suffix
	return id
}

// createOptionsRouter wires the real repositories, authorization reader, and
// use cases behind the real HTTP router. Only token verification is faked, and
// it solely maps a request to an actor identity.
func createOptionsRouter(pool *pgxpool.Pool) *Router {
	articles := postgres.NewArticleRepository(pool)
	versions := postgres.NewVersionRepository(pool)
	catalog := postgres.NewCatalogRepository(pool)
	sections := postgres.NewSectionRepository(pool)
	authorizer := authorize.NewChecker(postgres.NewAuthorizationReader(pool))
	useCases := UseCases{
		ListTypeOptions:        listtypeoptions.New(catalog),
		ListLevelOptions:       listleveloptions.New(catalog),
		ListSectionOptions:     listsectionoptions.New(sections),
		ListCreateTypeOptions:  listcreatetypeoptions.New(catalog, authorizer),
		ListCreateLevelOptions: listcreateleveloptions.New(catalog, authorizer),
		Create: articlecreate.New(
			articles,
			versions,
			catalog,
			sections,
			postgres.NewCreationAttemptRepository(pool),
			authorizer,
			noopAudit{},
			txpostgres.NewPostgresManager(pool),
			idgen.UUIDGenerator{},
			clock.SystemClock{},
		),
	}
	handler := NewHandler(useCases, 20)
	mdw := middleware.New(nil, "", actorTokenVerifier{})
	router := NewRouter(handler, mdw)
	return router
}

type actorTokenVerifier struct{}

func (actorTokenVerifier) VerifyAccess(
	_ context.Context,
	token string,
) (uuid.UUID, error) {
	return uuid.Parse(token)
}

type noopAudit struct{}

func (noopAudit) Append(context.Context, ports.AuditEvent) error { return nil }

func serve(router *Router, actor uuid.UUID, method, target string, body []byte) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, target, bytes.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set(middleware.HeaderAuthMode, middleware.AuthModeMobile)
	request.Header.Set(middleware.HeaderAccessToken, actor.String())
	recorder := httptest.NewRecorder()
	router.Register(http.NewServeMux())
	mux := http.NewServeMux()
	router.Register(mux)
	mux.ServeHTTP(recorder, request)
	return recorder
}

func getCreateTypes(t *testing.T, router *Router, actor uuid.UUID) []uuid.UUID {
	t.Helper()
	recorder := serve(router, actor, http.MethodGet, "/article-options/types?intent=create&limit=100", nil)
	if recorder.Code != http.StatusOK {
		t.Fatalf("create types status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	return articleTypeIDs(t, recorder.Body.Bytes())
}

func getCreateLevels(t *testing.T, router *Router, actor, typeID uuid.UUID) []uuid.UUID {
	t.Helper()
	recorder := serve(
		router,
		actor,
		http.MethodGet,
		fmt.Sprintf("/article-options/levels?intent=create&article_type_id=%s&limit=100", typeID),
		nil,
	)
	if recorder.Code != http.StatusOK {
		t.Fatalf("create levels status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	return articleLevelIDs(t, recorder.Body.Bytes())
}

func getCreateLevelsStatus(t *testing.T, router *Router, actor uuid.UUID, typeID string) int {
	t.Helper()
	recorder := serve(
		router,
		actor,
		http.MethodGet,
		fmt.Sprintf("/article-options/levels?intent=create&article_type_id=%s", typeID),
		nil,
	)
	return recorder.Code
}

func getTypes(t *testing.T, router *Router, actor uuid.UUID, search string) []uuid.UUID {
	t.Helper()
	target := "/article-options/types?limit=100"
	if search != "" {
		target += "&search=" + search
	}
	recorder := serve(router, actor, http.MethodGet, target, nil)
	if recorder.Code != http.StatusOK {
		t.Fatalf("types status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	return articleTypeIDs(t, recorder.Body.Bytes())
}

func containsID(ids []uuid.UUID, target uuid.UUID) bool {
	for _, id := range ids {
		if id == target {
			return true
		}
	}
	return false
}

func articleTypeIDs(t *testing.T, body []byte) []uuid.UUID {
	t.Helper()
	var envelope struct {
		Data struct {
			ArticleTypes []struct {
				ID string `json:"id"`
			} `json:"article_types"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		t.Fatalf("decode article types: %v", err)
	}
	ids := make([]uuid.UUID, 0, len(envelope.Data.ArticleTypes))
	for _, item := range envelope.Data.ArticleTypes {
		id, err := uuid.Parse(item.ID)
		if err != nil {
			t.Fatalf("parse article type id %q: %v", item.ID, err)
		}
		ids = append(ids, id)
	}
	return ids
}

func articleLevelIDs(t *testing.T, body []byte) []uuid.UUID {
	t.Helper()
	var envelope struct {
		Data struct {
			ArticleLevels []struct {
				ID string `json:"id"`
			} `json:"article_levels"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		t.Fatalf("decode article levels: %v", err)
	}
	ids := make([]uuid.UUID, 0, len(envelope.Data.ArticleLevels))
	for _, item := range envelope.Data.ArticleLevels {
		id, err := uuid.Parse(item.ID)
		if err != nil {
			t.Fatalf("parse article level id %q: %v", item.ID, err)
		}
		ids = append(ids, id)
	}
	return ids
}

func createArticle(t *testing.T, router *Router, actor, typeID, levelID uuid.UUID) int {
	t.Helper()
	body, err := json.Marshal(map[string]any{
		"slug":             "it-create-" + uuid.NewV7().String(),
		"article_type_id":  typeID.String(),
		"article_level_id": levelID.String(),
		"title":            "Integration",
		"content_json":     map[string]any{"type": "doc", "content": []any{}},
		"content_text":     "Integration",
	})
	if err != nil {
		t.Fatal(err)
	}
	recorder := serve(router, actor, http.MethodPost, "/articles", body)
	return recorder.Code
}
