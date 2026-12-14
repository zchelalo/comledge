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
	actor ports.AuthorizationActor
	loads int
}

func (reader *staticReader) GlobalRules(context.Context, domain.UserID) (ports.AuthorizationActor, error) {
	reader.loads++
	return reader.actor, nil
}

func (reader *staticReader) TypeLevelRules(
	context.Context,
	domain.UserID,
	domain.ArticleTypeID,
	domain.ArticleLevelID,
) (ports.AuthorizationActor, error) {
	reader.loads++
	return reader.actor, nil
}

func (reader *staticReader) ArticleRules(
	context.Context,
	domain.UserID,
	domain.ArticleID,
	domain.ArticleTypeID,
	domain.ArticleLevelID,
) (ports.AuthorizationActor, error) {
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
		actor: ports.AuthorizationActor{Global: []ports.AuthorizationRule{{Permission: permissions.ArticlePublish, Effect: enums.PermissionEffectAllow}}},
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
		actor: ports.AuthorizationActor{Global: []ports.AuthorizationRule{{Permission: permissions.ArticleView, Effect: enums.PermissionEffectAllow}}},
	}
	checker := NewChecker(reader)

	err := checker.CheckVisibleArticle(context.Background(), actorID, article, articleType, permissions.ArticlePublish)
	if err != ErrForbidden {
		t.Fatalf("CheckVisibleArticle() error = %v, want %v", err, ErrForbidden)
	}
}

func TestCheckVisibleArticleAllowsOwnerOwnLifecycleActions(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name       string
		permission string
		own        string
	}{
		{"archive", permissions.ArticleArchive, permissions.ArticleArchiveOwn},
		{"delete", permissions.ArticleDelete, permissions.ArticleDeleteOwn},
		{"reassign owner", permissions.ArticleReassignOwner, permissions.ArticleReassignOwnerOwn},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			ctx, _ := contextWithLogger(t)
			article, articleType, ownerID := checkPermissionFixture(t)
			reader := &staticReader{actor: ports.AuthorizationActor{Global: []ports.AuthorizationRule{
				{Permission: permissions.ArticleView, Effect: enums.PermissionEffectAllow},
				{Permission: test.own, Effect: enums.PermissionEffectAllow},
			}}}
			checker := NewChecker(reader)

			if err := checker.CheckVisibleArticle(ctx, ownerID, article, articleType, test.permission); err != nil {
				t.Fatalf("owner %s error = %v, want nil", test.permission, err)
			}
		})
	}
}

func TestCheckVisibleArticleDeniesNonOwnerOwnLifecycleActions(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name       string
		permission string
		own        string
	}{
		{"archive", permissions.ArticleArchive, permissions.ArticleArchiveOwn},
		{"delete", permissions.ArticleDelete, permissions.ArticleDeleteOwn},
		{"reassign owner", permissions.ArticleReassignOwner, permissions.ArticleReassignOwnerOwn},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			ctx, observed := contextWithLogger(t)
			article, articleType, _ := checkPermissionFixture(t)
			otherID, _ := domain.NewUserID(uuid.NewV7())
			reader := &staticReader{actor: ports.AuthorizationActor{Global: []ports.AuthorizationRule{
				{Permission: permissions.ArticleView, Effect: enums.PermissionEffectAllow},
				{Permission: test.own, Effect: enums.PermissionEffectAllow},
			}}}
			checker := NewChecker(reader)

			err := checker.CheckVisibleArticle(ctx, otherID, article, articleType, test.permission)
			if !errors.Is(err, ErrForbidden) {
				t.Fatalf("error = %v, want %v", err, ErrForbidden)
			}
			requireDenial(t, observed, test.permission)
		})
	}
}

func TestCheckVisibleArticleSpecificDenyBeatsOwnArchive(t *testing.T) {
	t.Parallel()

	ctx, observed := contextWithLogger(t)
	article, articleType, ownerID := checkPermissionFixture(t)
	reader := &staticReader{actor: ports.AuthorizationActor{
		Global: []ports.AuthorizationRule{
			{Permission: permissions.ArticleView, Effect: enums.PermissionEffectAllow},
			{Permission: permissions.ArticleArchiveOwn, Effect: enums.PermissionEffectAllow},
		},
		ArticleUser: map[domain.ArticleID][]ports.AuthorizationRule{
			article.ID(): {
				{Permission: permissions.ArticleArchive, Effect: enums.PermissionEffectDeny},
			},
		},
	}}
	checker := NewChecker(reader)

	err := checker.CheckVisibleArticle(ctx, ownerID, article, articleType, permissions.ArticleArchive)
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("error = %v, want %v", err, ErrForbidden)
	}
	requireDenial(t, observed, permissions.ArticleArchive)
}

func TestEffectiveArticleCapabilitiesIncludesOwnerArchiveOwn(t *testing.T) {
	t.Parallel()

	article, articleType, ownerID := checkPermissionFixture(t)
	reader := &staticReader{actor: ports.AuthorizationActor{Global: []ports.AuthorizationRule{
		{Permission: permissions.ArticleView, Effect: enums.PermissionEffectAllow},
		{Permission: permissions.ArticleArchiveOwn, Effect: enums.PermissionEffectAllow},
	}}}
	checker := NewChecker(reader)

	capabilities, err := checker.EffectiveArticleCapabilities(
		context.Background(),
		ownerID,
		article,
		articleType,
		[]string{permissions.ArticleArchive},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(capabilities) != 1 || capabilities[0] != permissions.ArticleArchive {
		t.Fatalf("capabilities = %v", capabilities)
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
	reader := &staticReader{actor: ports.AuthorizationActor{Global: []ports.AuthorizationRule{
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
	actor := ports.AuthorizationActor{
		Global: []ports.AuthorizationRule{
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
	actor := ports.AuthorizationActor{
		TypeUser: map[domain.ArticleTypeID][]ports.AuthorizationRule{
			typeID: {
				{
					Permission: permissions.ArticleView,
					Effect:     enums.PermissionEffectDeny,
				},
			},
		},
		TypeRole: map[domain.ArticleTypeID]map[domain.RoleID][]ports.AuthorizationRule{
			typeID: {
				roleID: {
					{
						Permission: permissions.ArticleView,
						Effect:     enums.PermissionEffectAllow,
					},
				},
			},
		},
		LevelUser: map[domain.ArticleLevelID][]ports.AuthorizationRule{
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
		actor ports.AuthorizationActor
		want  bool
	}{
		{
			name:  "no rules deny",
			actor: ports.AuthorizationActor{},
			want:  false,
		},
		{
			name: "global allow",
			actor: ports.AuthorizationActor{Global: []ports.AuthorizationRule{{
				Permission: permissions.ArticleCreate,
				Effect:     enums.PermissionEffectAllow,
			}}},
			want: true,
		},
		{
			name: "type deny overrides global allow",
			actor: ports.AuthorizationActor{
				Global: []ports.AuthorizationRule{{
					Permission: permissions.ArticleCreate,
					Effect:     enums.PermissionEffectAllow,
				}},
				TypeUser: map[domain.ArticleTypeID][]ports.AuthorizationRule{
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
			actor: ports.AuthorizationActor{
				LevelUser: map[domain.ArticleLevelID][]ports.AuthorizationRule{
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
			actor: ports.AuthorizationActor{Global: []ports.AuthorizationRule{{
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

	levelOnly := ports.AuthorizationActor{LevelUser: map[domain.ArticleLevelID][]ports.AuthorizationRule{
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
		actor: ports.AuthorizationActor{Global: []ports.AuthorizationRule{{Permission: permissions.ArticleExport, Effect: enums.PermissionEffectAllow}}},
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
	reader := &staticReader{actor: ports.AuthorizationActor{Global: []ports.AuthorizationRule{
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
	reader := &staticReader{actor: ports.AuthorizationActor{Global: []ports.AuthorizationRule{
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

func ownerEditableArticleType(
	t *testing.T,
	articleType domain.ArticleType,
	ownerCanEdit bool,
) domain.ArticleType {
	t.Helper()
	return domain.NewArticleType(
		articleType.ID(),
		articleType.Key(),
		articleType.Name(),
		articleType.Description(),
		ownerCanEdit,
		articleType.OwnerCanManagePermissions(),
		articleType.RequiresPublication(),
		now(),
	)
}

func TestCheckVisibleArticleAllowsOwnerEditWhenTypeAllows(t *testing.T) {
	t.Parallel()

	ctx, _ := contextWithLogger(t)
	article, articleType, ownerID := checkPermissionFixture(t)
	reader := &staticReader{actor: ports.AuthorizationActor{Global: []ports.AuthorizationRule{
		{Permission: permissions.ArticleView, Effect: enums.PermissionEffectAllow},
	}}}
	checker := NewChecker(reader)

	err := checker.CheckVisibleArticle(
		ctx,
		ownerID,
		article,
		ownerEditableArticleType(t, articleType, true),
		permissions.ArticleEdit,
	)
	if err != nil {
		t.Fatalf("owner edit error = %v, want nil", err)
	}
}

func TestCheckVisibleArticleDeniesNonOwnerEdit(t *testing.T) {
	t.Parallel()

	ctx, observed := contextWithLogger(t)
	article, articleType, _ := checkPermissionFixture(t)
	otherID, _ := domain.NewUserID(uuid.NewV7())
	reader := &staticReader{actor: ports.AuthorizationActor{Global: []ports.AuthorizationRule{
		{Permission: permissions.ArticleView, Effect: enums.PermissionEffectAllow},
	}}}
	checker := NewChecker(reader)

	err := checker.CheckVisibleArticle(
		ctx,
		otherID,
		article,
		ownerEditableArticleType(t, articleType, true),
		permissions.ArticleEdit,
	)
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("error = %v, want %v", err, ErrForbidden)
	}
	requireDenial(t, observed, permissions.ArticleEdit)
}

func TestCheckVisibleArticleAllowsOwnerPublishWithPublishOwn(t *testing.T) {
	t.Parallel()

	ctx, _ := contextWithLogger(t)
	article, articleType, ownerID := checkPermissionFixture(t)
	reader := &staticReader{actor: ports.AuthorizationActor{Global: []ports.AuthorizationRule{
		{Permission: permissions.ArticleView, Effect: enums.PermissionEffectAllow},
		{Permission: permissions.ArticlePublishOwn, Effect: enums.PermissionEffectAllow},
	}}}
	checker := NewChecker(reader)

	err := checker.CheckVisibleArticle(ctx, ownerID, article, articleType, permissions.ArticlePublish)
	if err != nil {
		t.Fatalf("owner publish error = %v, want nil", err)
	}
}

func TestCheckVisibleArticleDeniesNonOwnerPublishWithPublishOwn(t *testing.T) {
	t.Parallel()

	ctx, observed := contextWithLogger(t)
	article, articleType, _ := checkPermissionFixture(t)
	otherID, _ := domain.NewUserID(uuid.NewV7())
	reader := &staticReader{actor: ports.AuthorizationActor{Global: []ports.AuthorizationRule{
		{Permission: permissions.ArticleView, Effect: enums.PermissionEffectAllow},
		{Permission: permissions.ArticlePublishOwn, Effect: enums.PermissionEffectAllow},
	}}}
	checker := NewChecker(reader)

	err := checker.CheckVisibleArticle(ctx, otherID, article, articleType, permissions.ArticlePublish)
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("error = %v, want %v", err, ErrForbidden)
	}
	requireDenial(t, observed, permissions.ArticlePublish)
}

func TestCheckVisibleArticleSpecificDenyBeatsPublishOwn(t *testing.T) {
	t.Parallel()

	ctx, observed := contextWithLogger(t)
	article, articleType, ownerID := checkPermissionFixture(t)
	reader := &staticReader{actor: ports.AuthorizationActor{
		Global: []ports.AuthorizationRule{
			{Permission: permissions.ArticleView, Effect: enums.PermissionEffectAllow},
			{Permission: permissions.ArticlePublishOwn, Effect: enums.PermissionEffectAllow},
		},
		ArticleUser: map[domain.ArticleID][]ports.AuthorizationRule{
			article.ID(): {
				{Permission: permissions.ArticlePublish, Effect: enums.PermissionEffectDeny},
			},
		},
	}}
	checker := NewChecker(reader)

	err := checker.CheckVisibleArticle(ctx, ownerID, article, articleType, permissions.ArticlePublish)
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("error = %v, want %v", err, ErrForbidden)
	}
	requireDenial(t, observed, permissions.ArticlePublish)
}

func TestCheckVisibleArticleAllowsEditorialPublishForNonOwner(t *testing.T) {
	t.Parallel()

	ctx, _ := contextWithLogger(t)
	article, articleType, _ := checkPermissionFixture(t)
	otherID, _ := domain.NewUserID(uuid.NewV7())
	reader := &staticReader{actor: ports.AuthorizationActor{Global: []ports.AuthorizationRule{
		{Permission: permissions.ArticleView, Effect: enums.PermissionEffectAllow},
		{Permission: permissions.ArticlePublish, Effect: enums.PermissionEffectAllow},
	}}}
	checker := NewChecker(reader)

	err := checker.CheckVisibleArticle(ctx, otherID, article, articleType, permissions.ArticlePublish)
	if err != nil {
		t.Fatalf("editorial publish error = %v, want nil", err)
	}
}

func TestEffectiveArticleCapabilitiesIncludesOwnerPublishOwn(t *testing.T) {
	t.Parallel()

	article, articleType, ownerID := checkPermissionFixture(t)
	reader := &staticReader{actor: ports.AuthorizationActor{Global: []ports.AuthorizationRule{
		{Permission: permissions.ArticleView, Effect: enums.PermissionEffectAllow},
		{Permission: permissions.ArticlePublishOwn, Effect: enums.PermissionEffectAllow},
	}}}
	checker := NewChecker(reader)

	capabilities, err := checker.EffectiveArticleCapabilities(
		context.Background(),
		ownerID,
		article,
		articleType,
		[]string{permissions.ArticlePublish},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(capabilities) != 1 || capabilities[0] != permissions.ArticlePublish {
		t.Fatalf("capabilities = %v", capabilities)
	}
}
