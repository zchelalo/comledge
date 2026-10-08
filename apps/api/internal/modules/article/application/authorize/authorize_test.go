package authorize

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

type staticReader struct {
	actor Actor
	loads int
}

func (reader *staticReader) GlobalRules(context.Context, domain.UserID) (Actor, error) {
	reader.loads++
	return reader.actor, nil
}

func (reader *staticReader) TypeLevelRules(
	context.Context,
	domain.UserID,
	domain.ArticleTypeID,
	domain.ArticleLevelID,
) (Actor, error) {
	reader.loads++
	return reader.actor, nil
}

func (reader *staticReader) ArticleRules(
	context.Context,
	domain.UserID,
	domain.ArticleID,
	domain.ArticleTypeID,
	domain.ArticleLevelID,
) (Actor, error) {
	reader.loads++
	return reader.actor, nil
}

func TestCheckVisibleArticleHidesArticleWithoutView(t *testing.T) {
	actorID, _ := domain.NewUserID(uuid.NewV7())
	articleID, _ := domain.NewArticleID(uuid.NewV7())
	typeID, _ := domain.NewArticleTypeID(uuid.NewV7())
	levelID, _ := domain.NewArticleLevelID(uuid.NewV7())
	slug, _ := domain.NewSlug("article")
	article := domain.NewArticle(articleID, slug, typeID, levelID, nil, actorID, actorID, now())
	articleType := domain.NewArticleType(typeID, "guide", "Guide", "", false, false, false, now())
	reader := &staticReader{
		actor: Actor{Global: []Rule{{Permission: permissions.ArticlePublish, Effect: enums.PermissionEffectAllow}}},
	}
	checker := NewChecker(reader)

	err := checker.CheckVisibleArticle(context.Background(), actorID, article, articleType, permissions.ArticlePublish)
	if err != ports.ErrArticleNotFound {
		t.Fatalf("CheckVisibleArticle() error = %v, want %v", err, ports.ErrArticleNotFound)
	}
	if reader.loads != 1 {
		t.Fatalf("reader loads = %d, want 1", reader.loads)
	}
}

func TestCheckVisibleArticleRequiresOperationPermission(t *testing.T) {
	actorID, _ := domain.NewUserID(uuid.NewV7())
	articleID, _ := domain.NewArticleID(uuid.NewV7())
	typeID, _ := domain.NewArticleTypeID(uuid.NewV7())
	levelID, _ := domain.NewArticleLevelID(uuid.NewV7())
	slug, _ := domain.NewSlug("article")
	article := domain.NewArticle(articleID, slug, typeID, levelID, nil, actorID, actorID, now())
	articleType := domain.NewArticleType(typeID, "guide", "Guide", "", false, false, false, now())
	reader := &staticReader{
		actor: Actor{Global: []Rule{{Permission: permissions.ArticleView, Effect: enums.PermissionEffectAllow}}},
	}
	checker := NewChecker(reader)

	err := checker.CheckVisibleArticle(context.Background(), actorID, article, articleType, permissions.ArticlePublish)
	if err != ErrForbidden {
		t.Fatalf("CheckVisibleArticle() error = %v, want %v", err, ErrForbidden)
	}
}

func TestEffectiveArticleCapabilitiesLoadsRulesOnceAndPreservesViewGate(t *testing.T) {
	actorID, _ := domain.NewUserID(uuid.NewV7())
	articleID, _ := domain.NewArticleID(uuid.NewV7())
	typeID, _ := domain.NewArticleTypeID(uuid.NewV7())
	levelID, _ := domain.NewArticleLevelID(uuid.NewV7())
	slug, _ := domain.NewSlug("article")
	article := domain.NewArticle(articleID, slug, typeID, levelID, nil, actorID, actorID, now())
	articleType := domain.NewArticleType(typeID, "guide", "Guide", "", true, false, false, now())
	reader := &staticReader{actor: Actor{Global: []Rule{
		{Permission: permissions.ArticleView, Effect: enums.PermissionEffectAllow},
		{Permission: permissions.ArticlePublish, Effect: enums.PermissionEffectAllow},
	}}}
	checker := NewChecker(reader)

	capabilities, err := checker.EffectiveArticleCapabilities(
		context.Background(),
		actorID,
		article,
		articleType,
		[]string{permissions.ArticleEdit, permissions.ArticlePublish, permissions.ArticleDelete},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(capabilities) != 2 || capabilities[0] != permissions.ArticleEdit || capabilities[1] != permissions.ArticlePublish {
		t.Fatalf("capabilities = %v", capabilities)
	}
	if reader.loads != 1 {
		t.Fatalf("reader loads = %d, want 1", reader.loads)
	}
}

func TestCandidateScopesUseGlobalBypassWhenEffectiveGlobalRuleAllows(t *testing.T) {
	checker := NewChecker(&staticReader{})
	actor := Actor{
		Global: []Rule{
			{
				Permission: permissions.ArticleView,
				Effect:     enums.PermissionEffectAllow,
			},
		},
	}

	allowAll, typeIDs, levelIDs := checker.CandidateScopes(
		actor,
		permissions.ArticleView,
	)
	if !allowAll || len(typeIDs) != 0 || len(levelIDs) != 0 {
		t.Fatalf("allowAll=%t typeIDs=%v levelIDs=%v", allowAll, typeIDs, levelIDs)
	}
}

func TestCandidateScopesRemainConservativeWhenSpecificRulesDisagree(t *testing.T) {
	checker := NewChecker(&staticReader{})
	typeID, _ := domain.NewArticleTypeID(uuid.NewV7())
	levelID, _ := domain.NewArticleLevelID(uuid.NewV7())
	roleID, _ := domain.NewRoleID(uuid.NewV7())
	actor := Actor{
		TypeUser: map[domain.ArticleTypeID][]Rule{
			typeID: {
				{
					Permission: permissions.ArticleView,
					Effect:     enums.PermissionEffectDeny,
				},
			},
		},
		TypeRole: map[domain.ArticleTypeID]map[domain.RoleID][]Rule{
			typeID: {
				roleID: {
					{
						Permission: permissions.ArticleView,
						Effect:     enums.PermissionEffectAllow,
					},
				},
			},
		},
		LevelUser: map[domain.ArticleLevelID][]Rule{
			levelID: {
				{
					Permission: permissions.ArticleView,
					Effect:     enums.PermissionEffectAllow,
				},
			},
		},
	}

	allowAll, typeIDs, levelIDs := checker.CandidateScopes(
		actor,
		permissions.ArticleView,
	)
	if allowAll || len(typeIDs) != 1 || typeIDs[0] != typeID || len(levelIDs) != 1 || levelIDs[0] != levelID {
		t.Fatalf("allowAll=%t typeIDs=%v levelIDs=%v", allowAll, typeIDs, levelIDs)
	}
}

func TestAllowsTypeLevelReusesCanonicalPrecedence(t *testing.T) {
	checker := NewChecker(&staticReader{})
	typeID, _ := domain.NewArticleTypeID(uuid.NewV7())
	levelID, _ := domain.NewArticleLevelID(uuid.NewV7())
	otherLevelID, _ := domain.NewArticleLevelID(uuid.NewV7())

	cases := []struct {
		name  string
		actor Actor
		want  bool
	}{
		{
			name:  "no rules deny",
			actor: Actor{},
			want:  false,
		},
		{
			name: "global allow",
			actor: Actor{Global: []Rule{{
				Permission: permissions.ArticleCreate,
				Effect:     enums.PermissionEffectAllow,
			}}},
			want: true,
		},
		{
			name: "type deny overrides global allow",
			actor: Actor{
				Global: []Rule{{
					Permission: permissions.ArticleCreate,
					Effect:     enums.PermissionEffectAllow,
				}},
				TypeUser: map[domain.ArticleTypeID][]Rule{
					typeID: {{
						Permission: permissions.ArticleCreate,
						Effect:     enums.PermissionEffectDeny,
					}},
				},
			},
			want: false,
		},
		{
			name: "level allow without global",
			actor: Actor{
				LevelUser: map[domain.ArticleLevelID][]Rule{
					levelID: {{
						Permission: permissions.ArticleCreate,
						Effect:     enums.PermissionEffectAllow,
					}},
				},
			},
			want: true,
		},
		{
			name: "system admin bypasses pair rules",
			actor: Actor{Global: []Rule{{
				Permission: permissions.SystemAdmin,
				Effect:     enums.PermissionEffectAllow,
			}}},
			want: true,
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			got := checker.AllowsTypeLevel(
				testCase.actor,
				typeID,
				levelID,
				permissions.ArticleCreate,
			)
			if got != testCase.want {
				t.Fatalf("AllowsTypeLevel() = %t, want %t", got, testCase.want)
			}
		})
	}

	levelOnly := Actor{LevelUser: map[domain.ArticleLevelID][]Rule{
		levelID: {{
			Permission: permissions.ArticleCreate,
			Effect:     enums.PermissionEffectAllow,
		}},
	}}
	if checker.AllowsTypeLevel(levelOnly, typeID, otherLevelID, permissions.ArticleCreate) {
		t.Fatal("AllowsTypeLevel() allowed a level without a rule")
	}
}

func TestCheckArticlePermissionLoadsRulesOnceAndHidesWithoutView(t *testing.T) {
	ctx, observed := contextWithLogger(t)
	article, articleType, actorID := checkPermissionFixture(t)
	reader := &staticReader{
		actor: Actor{Global: []Rule{{Permission: permissions.ArticleExport, Effect: enums.PermissionEffectAllow}}},
	}
	checker := NewChecker(reader)

	_, err := checker.CheckArticlePermission(
		ctx,
		actorID,
		article,
		articleType,
		permissions.ArticleExport,
		permissions.ArticleEdit,
	)
	if !errors.Is(err, ports.ErrArticleNotFound) {
		t.Fatalf("error = %v, want %v", err, ports.ErrArticleNotFound)
	}
	if reader.loads != 1 {
		t.Fatalf("reader loads = %d, want 1", reader.loads)
	}
	requireDenial(t, observed, permissions.ArticleView)
}

func TestCheckArticlePermissionLogsRequiredDenialButNotOptional(t *testing.T) {
	ctx, observed := contextWithLogger(t)
	article, articleType, actorID := checkPermissionFixture(t)
	reader := &staticReader{actor: Actor{Global: []Rule{
		{Permission: permissions.ArticleView, Effect: enums.PermissionEffectAllow},
	}}}
	checker := NewChecker(reader)

	_, err := checker.CheckArticlePermission(
		ctx,
		actorID,
		article,
		articleType,
		permissions.ArticleExport,
		permissions.ArticleEdit,
	)
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("error = %v, want %v", err, ErrForbidden)
	}
	requireDenial(t, observed, permissions.ArticleExport)
}

func TestCheckArticlePermissionReportsOptionalWithoutDenial(t *testing.T) {
	ctx, observed := contextWithLogger(t)
	article, articleType, actorID := checkPermissionFixture(t)
	reader := &staticReader{actor: Actor{Global: []Rule{
		{Permission: permissions.ArticleView, Effect: enums.PermissionEffectAllow},
		{Permission: permissions.ArticleExport, Effect: enums.PermissionEffectAllow},
	}}}
	checker := NewChecker(reader)

	canEdit, err := checker.CheckArticlePermission(
		ctx,
		actorID,
		article,
		articleType,
		permissions.ArticleExport,
		permissions.ArticleEdit,
	)
	if err != nil {
		t.Fatal(err)
	}
	if canEdit {
		t.Fatal("optional article.edit must not be granted")
	}
	if reader.loads != 1 {
		t.Fatalf("reader loads = %d, want 1", reader.loads)
	}
	if observed.Len() != 0 {
		t.Fatalf("optional denial must not be logged: %v", observed.All())
	}
}

func contextWithLogger(t *testing.T) (context.Context, *observer.ObservedLogs) {
	t.Helper()
	core, observed := observer.New(zap.WarnLevel)
	var ctx context.Context
	capture := middleware.New(zap.New(core), "").InjectLogger(
		http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			ctx = r.Context()
		}),
	)
	capture.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
	if ctx == nil {
		t.Fatal("logger context was not captured")
	}
	return ctx, observed
}

func requireDenial(t *testing.T, observed *observer.ObservedLogs, permission string) {
	t.Helper()
	entries := observed.FilterMessage("authorization denied").All()
	if len(entries) != 1 {
		t.Fatalf("denial logs = %d, want 1: %v", len(entries), entries)
	}
	fields := entries[0].ContextMap()
	if fields["permission"] != permission || fields["stage"] != "authorize" {
		t.Fatalf("denial fields = %v", fields)
	}
	if _, ok := fields["resource_id"]; !ok {
		t.Fatalf("denial log must include resource_id: %v", fields)
	}
}

func checkPermissionFixture(t *testing.T) (domain.Article, domain.ArticleType, domain.UserID) {
	t.Helper()
	actorID, _ := domain.NewUserID(uuid.NewV7())
	articleID, _ := domain.NewArticleID(uuid.NewV7())
	typeID, _ := domain.NewArticleTypeID(uuid.NewV7())
	levelID, _ := domain.NewArticleLevelID(uuid.NewV7())
	slug, _ := domain.NewSlug("article")
	article := domain.NewArticle(articleID, slug, typeID, levelID, nil, actorID, actorID, now())
	articleType := domain.NewArticleType(typeID, "guide", "Guide", "", false, false, false, now())
	return article, articleType, actorID
}

func now() time.Time { return time.Unix(0, 0) }
