package application

import (
	"context"
	"contractors-platform/backend/internal/modules/onboarding/definitions"
	"contractors-platform/backend/internal/modules/onboarding/domain"
	"errors"
	"testing"
)

type scriptedBanks struct {
	calls    int
	response []byte
	err      error
}

func (banks *scriptedBanks) Register(context.Context, []byte) ([]byte, error) {
	banks.calls++
	return banks.response, banks.err
}

type storedClients struct{ customer domain.Customer }

func (clients storedClients) SaveFirst(string, domain.Customer) error { return nil }

func (clients storedClients) First(string) (domain.Customer, bool, error) {
	return clients.customer, true, nil
}

func (clients storedClients) RemoveForVendor(string) error { return nil }

func retryUser() domain.User {
	return domain.User{
		ID: "vendor-1", Name: "Ana", Profession: "Electricista", RFC: "AAAA010101AAA",
		CLABE: "002010077777777771", CodiStatus: definitions.CodiNotRegistered,
	}
}

func TestRetryNotFound(t *testing.T) {
	repository := &memoryUsers{users: map[string]domain.User{}}
	_, _, err := NewRetryBankRegistration(repository, &scriptedBanks{}, nil).Retry(context.Background(), "missing")
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("err=%v", err)
	}
}

func TestRetryWithoutCLABEAsksForIt(t *testing.T) {
	user := retryUser()
	user.CLABE = ""
	repository := &memoryUsers{users: map[string]domain.User{user.ID: user}}
	banks := &scriptedBanks{}
	_, fieldErrors, err := NewRetryBankRegistration(repository, banks, nil).Retry(context.Background(), user.ID)
	if err != nil || fieldErrors[definitions.FieldCLABE] != definitions.MessageRequired || banks.calls != 0 {
		t.Fatalf("err=%v fields=%v calls=%d", err, fieldErrors, banks.calls)
	}
}

func TestRetryDoesNotRegisterTwiceWhenPeyAlreadyHasTheAccount(t *testing.T) {
	for _, status := range []string{definitions.CodiPending, definitions.CodiActive} {
		user := retryUser()
		user.BankAccountID = "01BANK"
		user.CodiStatus = status
		repository := &memoryUsers{users: map[string]domain.User{user.ID: user}}
		banks := &scriptedBanks{}
		view, fieldErrors, err := NewRetryBankRegistration(repository, banks, nil).Retry(context.Background(), user.ID)
		if err != nil || len(fieldErrors) > 0 || banks.calls != 0 || view.CodiStatus != status {
			t.Fatalf("%s: err=%v fields=%v calls=%d view=%+v", status, err, fieldErrors, banks.calls, view)
		}
	}
}

func TestRetryRegistersAfterAFailedAttempt(t *testing.T) {
	user := retryUser()
	repository := &memoryUsers{users: map[string]domain.User{user.ID: user}}
	banks := &scriptedBanks{err: errors.New("pey down")}
	clients := storedClients{customer: domain.Customer{Name: "Luis", Phone: "+52 555 123 4567", Email: "luis@example.com"}}
	retry := NewRetryBankRegistration(repository, banks, clients)

	view, fieldErrors, err := retry.Retry(context.Background(), user.ID)
	if err != nil || len(fieldErrors) > 0 || banks.calls != 1 || view.BankReady || view.CodiStatus != definitions.CodiNotRegistered {
		t.Fatalf("soft fail: err=%v fields=%v calls=%d view=%+v", err, fieldErrors, banks.calls, view)
	}

	banks.err = nil
	banks.response = []byte(`{"id":"01BANK","codiStatus":"ACTIVE"}`)
	view, fieldErrors, err = retry.Retry(context.Background(), user.ID)
	if err != nil || len(fieldErrors) > 0 || banks.calls != 2 || !view.BankReady || view.Client.Name != "Luis" {
		t.Fatalf("success: err=%v fields=%v calls=%d view=%+v", err, fieldErrors, banks.calls, view)
	}
}
