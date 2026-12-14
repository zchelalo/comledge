package updatesection

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
)

type sectionLockStore struct {
	ids []uuid.UUID
}

func (store *sectionLockStore) Create(context.Context, domain.Section) error { return nil }

func (store *sectionLockStore) ByID(context.Context, domain.SectionID) (domain.Section, error) {
	return domain.Section{}, nil
}

func (store *sectionLockStore) BySlug(context.Context, domain.Slug) (domain.Section, error) {
	return domain.Section{}, nil
}

func (store *sectionLockStore) List(
	context.Context,
	string,
	string,
	int32,
) ([]domain.Section, string, string, error) {
	return nil, "", "", nil
}

func (store *sectionLockStore) ListChildren(
	context.Context,
	*domain.SectionID,
	string,
	string,
	int32,
) ([]domain.Section, []bool, string, string, error) {
	return nil, nil, "", "", nil
}

func (store *sectionLockStore) HasAncestor(
	context.Context,
	domain.SectionID,
	domain.SectionID,
) (bool, error) {
	return false, nil
}

func (store *sectionLockStore) LockHierarchy(context.Context) error { return nil }

func (store *sectionLockStore) Update(context.Context, domain.Section) error { return nil }

func (store *sectionLockStore) ByIDForUpdate(_ context.Context, id domain.SectionID) (domain.Section, error) {
	store.ids = append(store.ids, id.UUID())
	return domain.Section{}, nil
}

func TestLockSectionAndParentUsesUUIDOrder(t *testing.T) {
	first, _ := domain.NewSectionID(uuid.MustParse("00000000-0000-0000-0000-000000000001"))
	second, _ := domain.NewSectionID(uuid.MustParse("00000000-0000-0000-0000-000000000002"))
	for _, test := range []struct {
		name            string
		section, parent domain.SectionID
	}{
		{name: "parent lower", section: second, parent: first},
		{name: "section lower", section: first, parent: second},
	} {
		t.Run(test.name, func(t *testing.T) {
			store := &sectionLockStore{}
			uc := &UseCase{sections: store}
			if _, err := uc.lockSectionAndParent(context.Background(), test.section, &test.parent); err != nil {
				t.Fatal(err)
			}
			if len(store.ids) != 2 || store.ids[0] != first.UUID() || store.ids[1] != second.UUID() {
				t.Fatalf("lock order = %v, want UUID ascending", store.ids)
			}
		})
	}
}

type callRecorder struct{ calls []string }

func (recorder *callRecorder) add(call string) { recorder.calls = append(recorder.calls, call) }

func assertCalls(t *testing.T, recorder *callRecorder, want ...string) {
	t.Helper()
	if !reflect.DeepEqual(recorder.calls, want) {
		t.Fatalf("calls = %v, want %v", recorder.calls, want)
	}
}

type mutationSectionStore struct {
	ports.SectionStore
	recorder    *callRecorder
	hasAncestor bool
	ancestorErr error
	updated     bool
}

func (store *mutationSectionStore) ByIDForUpdate(context.Context, domain.SectionID) (domain.Section, error) {
	store.recorder.add("section.lock")
	return domain.Section{}, nil
}

func (store *mutationSectionStore) LockHierarchy(context.Context) error {
	store.recorder.add("section.hierarchy_lock")
	return nil
}

func (store *mutationSectionStore) HasAncestor(
	context.Context,
	domain.SectionID,
	domain.SectionID,
) (bool, error) {
	store.recorder.add("section.ancestor")
	return store.hasAncestor, store.ancestorErr
}

func (store *mutationSectionStore) Update(context.Context, domain.Section) error {
	store.recorder.add("section.update")
	store.updated = true
	return nil
}

type mutationAuditStore struct {
	recorder *callRecorder
	calls    int
}

func (store *mutationAuditStore) Append(context.Context, ports.AuditEvent) error {
	store.recorder.add("audit.append")
	store.calls++
	return nil
}

type mutationTransactions struct{ recorder *callRecorder }

func (manager mutationTransactions) Within(ctx context.Context, fn func(context.Context) error) error {
	manager.recorder.add("tx.begin")
	if err := fn(ctx); err != nil {
		manager.recorder.add("tx.rollback")
		return err
	}
	manager.recorder.add("tx.commit")
	return nil
}

type mutationClock struct{}

func (mutationClock) Now() time.Time { return time.Unix(1_700_000_000, 0).UTC() }

type manageReader struct{}

func (manageReader) GlobalRules(context.Context, domain.UserID) (ports.AuthorizationActor, error) {
	return ports.AuthorizationActor{
		Global: []ports.AuthorizationRule{{
			Permission: permissions.SectionManage,
			Effect:     enums.PermissionEffectAllow,
		}},
	}, nil
}

func (manageReader) TypeLevelRules(
	context.Context,
	domain.UserID,
	domain.ArticleTypeID,
	domain.ArticleLevelID,
) (ports.AuthorizationActor, error) {
	return ports.AuthorizationActor{}, nil
}

func (manageReader) ArticleRules(
	context.Context,
	domain.UserID,
	domain.ArticleID,
	domain.ArticleTypeID,
	domain.ArticleLevelID,
) (ports.AuthorizationActor, error) {
	return ports.AuthorizationActor{}, nil
}

func newMutationFixture(
	hasAncestor bool,
	ancestorErr error,
) (*UseCase, *mutationSectionStore, *mutationAuditStore, *callRecorder, Command) {
	recorder := &callRecorder{}
	sectionID := uuid.MustParse("00000000-0000-7000-8000-000000000001")
	parentID := uuid.MustParse("00000000-0000-7000-8000-000000000002")
	actorID := uuid.MustParse("00000000-0000-7000-8000-000000000003")
	store := &mutationSectionStore{
		recorder:    recorder,
		hasAncestor: hasAncestor,
		ancestorErr: ancestorErr,
	}
	audit := &mutationAuditStore{recorder: recorder}
	useCase := New(
		store,
		authorize.NewChecker(manageReader{}),
		audit,
		mutationTransactions{recorder: recorder},
		mutationClock{},
	)
	return useCase, store, audit, recorder, Command{
		ActorID:     actorID,
		SectionID:   sectionID,
		ParentID:    &parentID,
		Name:        "Section",
		Slug:        "section",
		Description: "Description",
		SortOrder:   1,
	}
}

func TestExecuteRejectsCycleBeforeMutation(t *testing.T) {
	useCase, store, audit, recorder, cmd := newMutationFixture(true, nil)

	err := useCase.Execute(context.Background(), cmd)
	if !errors.Is(err, ports.ErrSectionCycle) {
		t.Fatalf("error = %v, want section cycle", err)
	}
	if store.updated || audit.calls != 0 {
		t.Fatalf("updated=%t audit=%d", store.updated, audit.calls)
	}
	assertCalls(
		t,
		recorder,
		"tx.begin",
		"section.hierarchy_lock",
		"section.lock",
		"section.lock",
		"section.ancestor",
		"tx.rollback",
	)
}

func TestExecuteSurfacesBrokenAncestry(t *testing.T) {
	useCase, store, audit, recorder, cmd := newMutationFixture(false, ports.ErrSectionNotFound)

	err := useCase.Execute(context.Background(), cmd)
	if !errors.Is(err, ports.ErrSectionNotFound) {
		t.Fatalf("error = %v, want section not found", err)
	}
	if store.updated || audit.calls != 0 {
		t.Fatalf("updated=%t audit=%d", store.updated, audit.calls)
	}
	assertCalls(
		t,
		recorder,
		"tx.begin",
		"section.hierarchy_lock",
		"section.lock",
		"section.lock",
		"section.ancestor",
		"tx.rollback",
	)
}

func TestExecuteUpdatesAndAuditsWhenParentIsSafe(t *testing.T) {
	useCase, store, audit, recorder, cmd := newMutationFixture(false, nil)

	if err := useCase.Execute(context.Background(), cmd); err != nil {
		t.Fatal(err)
	}
	if !store.updated || audit.calls != 1 {
		t.Fatalf("updated=%t audit=%d", store.updated, audit.calls)
	}
	assertCalls(
		t,
		recorder,
		"tx.begin",
		"section.hierarchy_lock",
		"section.lock",
		"section.lock",
		"section.ancestor",
		"section.update",
		"audit.append",
		"tx.commit",
	)
}

func TestExecuteLocksHierarchyBeforeCheckingAncestors(t *testing.T) {
	useCase, _, _, recorder, cmd := newMutationFixture(false, nil)

	if err := useCase.Execute(context.Background(), cmd); err != nil {
		t.Fatal(err)
	}
	if len(recorder.calls) < 2 ||
		recorder.calls[0] != "tx.begin" ||
		recorder.calls[1] != "section.hierarchy_lock" {
		t.Fatalf(
			"calls = %v, want hierarchy lock immediately after transaction begin",
			recorder.calls,
		)
	}
}
