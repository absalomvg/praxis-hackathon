package application

import (
	"contractors-platform/backend/internal/modules/accounts/domain"
	"contractors-platform/backend/internal/modules/accounts/infrastructure"
	"errors"
	"testing"
)

type scriptedErasure struct {
	err   error
	calls int
	id    string
}

func (erasure *scriptedErasure) Erase(contractorID string) error {
	erasure.calls++
	erasure.id = contractorID
	return erasure.err
}

func TestDeleteAccountRefusesDemoAndStopsWhenErasureFails(t *testing.T) {
	repo := infrastructure.NewMemoryRepository()
	demo, err := repo.Create(domain.Account{Email: "demo@praxis.mx", Phone: "+525500000000", PINHash: "h", IsDemo: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.LinkContractor(demo.ID, "vendor-demo"); err != nil {
		t.Fatal(err)
	}
	erasure := &scriptedErasure{}
	deletion := NewAccountDeletion(repo, erasure)
	if err := deletion.Delete(demo.ID); !errors.Is(err, domain.ErrDemoProtected) {
		t.Fatalf("demo: %v", err)
	}
	if erasure.calls != 0 {
		t.Fatal("demo deletion must not erase contractor data")
	}
	if _, found, _ := repo.Find(demo.ID); !found {
		t.Fatal("demo account was deleted")
	}

	linked, err := repo.Create(domain.Account{Email: "ana@praxis.mx", Phone: "+525511111111", PINHash: "h"})
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.LinkContractor(linked.ID, "vendor-ana"); err != nil {
		t.Fatal(err)
	}
	erasure.err = errors.New("payments down")
	if err := deletion.Delete(linked.ID); err == nil || errors.Is(err, domain.ErrDemoProtected) {
		t.Fatalf("expected erasure failure, got %v", err)
	}
	if erasure.id != "vendor-ana" || erasure.calls != 1 {
		t.Fatalf("erasure calls: %+v", erasure)
	}
	if _, found, _ := repo.Find(linked.ID); !found {
		t.Fatal("account deleted after a failed erasure")
	}

	erasure.err = nil
	if err := deletion.Delete(linked.ID); err != nil {
		t.Fatal(err)
	}
	if _, found, err := repo.Find(linked.ID); err != nil || found {
		t.Fatalf("account still present: found=%v err=%v", found, err)
	}

	plain, err := repo.Create(domain.Account{Email: "solo@praxis.mx", Phone: "+525522222222", PINHash: "h"})
	if err != nil {
		t.Fatal(err)
	}
	calls := erasure.calls
	if err := NewAccountDeletion(repo, nil).Delete(plain.ID); err != nil {
		t.Fatal(err)
	}
	if erasure.calls != calls {
		t.Fatal("an account without a contractor must not erase business data")
	}
	if err := deletion.Delete(plain.ID); err != nil {
		t.Fatal(err)
	}
}
