package updatesection

import (
	"context"
	"testing"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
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
