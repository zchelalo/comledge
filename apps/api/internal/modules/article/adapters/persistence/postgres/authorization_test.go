package postgres

import (
	"context"
	"testing"

	"uuid"

	articledb "github.com/zchelalo/comledge/apps/api/internal/db/sqlc/article"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
)

type batchAuthorizationQueries struct {
	globalCalls   int
	scopeCalls    int
	articleCalls  int
	articleParams articledb.LoadArticleRulesBatchParams
	scopeRows     []articledb.LoadArticleScopeRulesRow
	articleRows   []articledb.LoadArticleRulesBatchRow
}

func (queries *batchAuthorizationQueries) LoadArticleGlobalRules(
	context.Context,
	uuid.UUID,
) ([]articledb.LoadArticleGlobalRulesRow, error) {
	queries.globalCalls++
	return nil, nil
}

func (*batchAuthorizationQueries) LoadArticleTypeRules(
	context.Context,
	articledb.LoadArticleTypeRulesParams,
) ([]articledb.LoadArticleTypeRulesRow, error) {
	return nil, nil
}

func (queries *batchAuthorizationQueries) LoadArticleScopeRules(
	_ context.Context,
	_ uuid.UUID,
) ([]articledb.LoadArticleScopeRulesRow, error) {
	queries.scopeCalls++
	return queries.scopeRows, nil
}

func (*batchAuthorizationQueries) LoadArticleLevelRules(
	context.Context,
	articledb.LoadArticleLevelRulesParams,
) ([]articledb.LoadArticleLevelRulesRow, error) {
	return nil, nil
}

func (*batchAuthorizationQueries) LoadArticleRules(
	context.Context,
	articledb.LoadArticleRulesParams,
) ([]articledb.LoadArticleRulesRow, error) {
	return nil, nil
}

func (queries *batchAuthorizationQueries) LoadArticleRulesBatch(
	_ context.Context,
	params articledb.LoadArticleRulesBatchParams,
) ([]articledb.LoadArticleRulesBatchRow, error) {
	queries.articleCalls++
	queries.articleParams = params
	return queries.articleRows, nil
}

func TestListRulesLoadScopeOnceAndArticleRulesPerBatch(t *testing.T) {
	userID, _ := domain.NewUserID(uuid.NewV7())
	typeID, _ := domain.NewArticleTypeID(uuid.NewV7())
	levelID, _ := domain.NewArticleLevelID(uuid.NewV7())
	firstArticleID, _ := domain.NewArticleID(uuid.NewV7())
	secondArticleID, _ := domain.NewArticleID(uuid.NewV7())
	roleUUID := uuid.NewV7()
	roleID, _ := domain.NewRoleID(roleUUID)
	queries := &batchAuthorizationQueries{
		scopeRows: []articledb.LoadArticleScopeRulesRow{
			{
				Scope:         "type",
				ScopeID:       pointer(typeID.UUID()),
				PermissionKey: permissions.ArticleView,
				Effect:        enums.PermissionEffectAllow,
			},
			{
				Scope:         "level",
				ScopeID:       pointer(levelID.UUID()),
				PermissionKey: permissions.ArticleView,
				Effect:        enums.PermissionEffectDeny,
			},
		},
		articleRows: []articledb.LoadArticleRulesBatchRow{
			{
				ArticleID:     firstArticleID.UUID(),
				PermissionKey: permissions.ArticleEdit,
				Effect:        enums.PermissionEffectAllow,
				RoleID:        &roleUUID,
			},
		},
	}
	reader := &AuthorizationReader{q: queries}

	actor, err := reader.ScopeRules(
		context.Background(),
		userID,
	)
	if err != nil {
		t.Fatal(err)
	}
	actor, err = reader.ArticleRulesForArticles(
		context.Background(),
		userID,
		[]domain.ArticleID{firstArticleID, secondArticleID},
		actor,
	)
	if err != nil {
		t.Fatal(err)
	}
	if queries.globalCalls != 0 || queries.scopeCalls != 1 || queries.articleCalls != 1 {
		t.Fatalf(
			"calls global=%d scope=%d article=%d",
			queries.globalCalls,
			queries.scopeCalls,
			queries.articleCalls,
		)
	}
	if len(queries.articleParams.ArticleIds) != 2 {
		t.Fatalf("article ids=%d", len(queries.articleParams.ArticleIds))
	}
	if len(actor.TypeUser[typeID]) != 1 || actor.TypeUser[typeID][0].Effect != enums.PermissionEffectAllow {
		t.Fatalf("type rules=%#v", actor.TypeUser[typeID])
	}
	if len(actor.LevelUser[levelID]) != 1 || actor.LevelUser[levelID][0].Effect != enums.PermissionEffectDeny {
		t.Fatalf("level rules=%#v", actor.LevelUser[levelID])
	}
	if len(actor.ArticleRole[firstArticleID][roleID]) != 1 {
		t.Fatalf("article role rules=%#v", actor.ArticleRole[firstArticleID][roleID])
	}
}

func pointer[T any](value T) *T {
	return &value
}
