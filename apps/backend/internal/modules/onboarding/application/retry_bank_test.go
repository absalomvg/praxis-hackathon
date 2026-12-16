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

type refreshingBanks struct {
	registerCalls int
	lookupCalls   int
	registerBody  []byte
	lookupBody    []byte
}

func (banks *refreshingBanks) Register(context.Context, []byte) ([]byte, error) {
	banks.registerCalls++
	return banks.registerBody, nil
}

func (banks *refreshingBanks) Lookup(context.Context, string) ([]byte, error) {
	banks.lookupCalls++
	return banks.lookupBody, nil
}

func TestRetryKeepsTheIDFromARejectedPeyBody(t *testing.T) {
	user := retryUser()
	repository := &memoryUsers{users: map[string]domain.User{user.ID: user}}
	banks := &scriptedBanks{err: &domain.PeyRejection{Status: 409, Body: []byte(`{"id":"01BANK","codiStatus":"PENDING"}`)}}
	retry := NewRetryBankRegistration(repository, banks, nil)

	view, fieldErrors, err := retry.Retry(context.Background(), user.ID)
	if err != nil || len(fieldErrors) > 0 || banks.calls != 1 || view.CodiStatus != definitions.CodiPending || view.BankReady {
		t.Fatalf("first: err=%v fields=%v calls=%d view=%+v", err, fieldErrors, banks.calls, view)
	}
	stored, found := repository.Find(user.ID)
	if !found || stored.BankAccountID != "01BANK" {
		t.Fatalf("stored=%+v found=%v", stored, found)
	}

	view, fieldErrors, err = retry.Retry(context.Background(), user.ID)
	if err != nil || len(fieldErrors) > 0 || banks.calls != 1 || view.CodiStatus != definitions.CodiPending {
		t.Fatalf("second: err=%v fields=%v calls=%d view=%+v", err, fieldErrors, banks.calls, view)
	}
}

func TestRetryRefreshesAMissingStatusWithoutRegisteringAgain(t *testing.T) {
	user := retryUser()
	repository := &memoryUsers{users: map[string]domain.User{user.ID: user}}
	banks := &refreshingBanks{
		registerBody: []byte(`{"id":"01BANK"}`),
		lookupBody:   []byte(`{"id":"01BANK","codiStatus":"ACTIVE"}`),
	}
	view, _, err := NewRetryBankRegistration(repository, banks, nil).Retry(context.Background(), user.ID)
	if err != nil || banks.registerCalls != 1 || banks.lookupCalls != 1 || !view.BankReady {
		t.Fatalf("err=%v register=%d lookup=%d view=%+v", err, banks.registerCalls, banks.lookupCalls, view)
	}
	stored, _ := repository.Find(user.ID)
	if stored.BankAccountID != "01BANK" || stored.CodiStatus != definitions.CodiActive {
		t.Fatalf("stored=%+v", stored)
	}
	if _, _, err := NewRetryBankRegistration(repository, banks, nil).Retry(context.Background(), user.ID); err != nil || banks.registerCalls != 1 {
		t.Fatalf("second register=%d err=%v", banks.registerCalls, err)
	}
}

func TestRegisterKeepsWaitingWhenThePayloadHasNoStatus(t *testing.T) {
	user := retryUser()
	repository := &memoryUsers{users: map[string]domain.User{user.ID: user}}
	banks := &scriptedBanks{response: []byte(`{"id":"01BANK"}`)}
	retry := NewRetryBankRegistration(repository, banks, nil)

	view, _, err := retry.Retry(context.Background(), user.ID)
	if err != nil || banks.calls != 1 || view.CodiStatus != definitions.CodiNotRegistered || view.BankReady {
		t.Fatalf("first: err=%v calls=%d view=%+v", err, banks.calls, view)
	}
	stored, _ := repository.Find(user.ID)
	if stored.BankAccountID != "01BANK" || stored.CodiStatus != definitions.CodiNotRegistered {
		t.Fatalf("stored=%+v", stored)
	}

	view, _, err = retry.Retry(context.Background(), user.ID)
	if err != nil || banks.calls != 1 || view.CodiStatus != definitions.CodiNotRegistered {
		t.Fatalf("second: err=%v calls=%d view=%+v", err, banks.calls, view)
	}
}

func TestRetryRefreshesAnErrorAccountWithoutRegisteringAgain(t *testing.T) {
	user := retryUser()
	user.BankAccountID = "01BANK"
	user.CodiStatus = definitions.CodiError
	repository := &memoryUsers{users: map[string]domain.User{user.ID: user}}
	banks := &refreshingBanks{lookupBody: []byte(`{"id":"01BANK","codiStatus":"ACTIVE"}`)}
	view, _, err := NewRetryBankRegistration(repository, banks, nil).Retry(context.Background(), user.ID)
	if err != nil || banks.registerCalls != 0 || banks.lookupCalls != 1 || !view.BankReady {
		t.Fatalf("err=%v register=%d lookup=%d view=%+v", err, banks.registerCalls, banks.lookupCalls, view)
	}
}

func TestRegisterKeepsTheStatusWhenTheFirstSaveFails(t *testing.T) {
	user := retryUser()
	repository := &memoryUsers{users: map[string]domain.User{user.ID: user}, recordFails: 1}
	banks := &scriptedBanks{response: []byte(`{"id":"01BANK","codiStatus":"PENDING"}`)}
	view, _, err := NewRetryBankRegistration(repository, banks, nil).Retry(context.Background(), user.ID)
	if err != nil || view.CodiStatus != definitions.CodiPending {
		t.Fatalf("err=%v view=%+v", err, view)
	}
	stored, _ := repository.Find(user.ID)
	if stored.BankAccountID != "01BANK" {
		t.Fatalf("id was not stored on the second attempt: %+v", stored)
	}
}

func TestRegisterDoesNotClaimUnregisteredAfterAnIDArrives(t *testing.T) {
	user := retryUser()
	repository := &memoryUsers{users: map[string]domain.User{user.ID: user}, recordFails: 2}
	banks := &scriptedBanks{response: []byte(`{"id":"01BANK","codiStatus":"PENDING"}`)}
	view, _, err := NewRetryBankRegistration(repository, banks, nil).Retry(context.Background(), user.ID)
	if err != nil || view.CodiStatus != definitions.CodiPending || view.CodiStatus == definitions.CodiNotRegistered {
		t.Fatalf("err=%v view=%+v", err, view)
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
