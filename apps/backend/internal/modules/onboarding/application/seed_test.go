package application

import (
	"contractors-platform/backend/internal/modules/onboarding/definitions"
	"contractors-platform/backend/internal/modules/onboarding/domain"
	"errors"
	"testing"
)

func seedInput() domain.Input {
	return domain.Input{
		Name: "Ana García López", Profession: "Electricista",
		Client:       domain.Client{Name: "Carlos", Phone: "5512345678", Email: "carlos@empresa.mx"},
		BusinessName: "Servicios Eléctricos García", BusinessActivity: "Electricidad y plomería",
		RFC: "GALA900101AB1", CLABE: "002180000000000012",
	}
}

// bankUsers guarda lo que RecordBankAccount anota, para ver el estado final.
type bankUsers struct{ memoryUsers }

func (repository *bankUsers) RecordBankAccount(user domain.User) (domain.User, error) {
	repository.users[user.ID] = user
	return user, nil
}

func TestSeedRegistersTheDemoCLABEWithPeyOnce(t *testing.T) {
	repository := &bankUsers{memoryUsers{users: map[string]domain.User{}}}
	banks := &scriptedBanks{response: []byte(`{"id":"01BANKDEMO","codiStatus":"PENDING"}`)}
	clients := &recordingClients{saved: map[string]domain.Customer{}}
	seed := NewSeedUser(repository, banks, clients)

	id, err := seed.Ensure(seedInput())
	if err != nil || id == "" {
		t.Fatalf("ensure: id=%q err=%v", id, err)
	}
	stored, _ := repository.Find(id)
	if banks.calls != 1 || stored.BankAccountID != "01BANKDEMO" || stored.CodiStatus != definitions.CodiPending {
		t.Fatalf("calls=%d stored=%+v", banks.calls, stored)
	}
	if _, found, _ := clients.First(id); !found {
		t.Fatal("first client missing")
	}

	if again, err := seed.Ensure(seedInput()); err != nil || again != id || banks.calls != 1 {
		t.Fatalf("second ensure must not call pey: id=%q err=%v calls=%d", again, err, banks.calls)
	}
}

func TestSeedStaysHonestWhenPeyIsUnavailable(t *testing.T) {
	repository := &bankUsers{memoryUsers{users: map[string]domain.User{}}}
	banks := &scriptedBanks{err: errors.New("pey no está configurado")}
	id, err := NewSeedUser(repository, banks, &recordingClients{saved: map[string]domain.Customer{}}).Ensure(seedInput())
	if err != nil || id == "" {
		t.Fatalf("seed must not fail when pey is down: id=%q err=%v", id, err)
	}
	stored, _ := repository.Find(id)
	if stored.BankAccountID != "" || domain.BankReady(stored) || domain.View(stored).CodiStatus != definitions.CodiNotRegistered {
		t.Fatalf("seed must stay not_registered: %+v", stored)
	}
}
