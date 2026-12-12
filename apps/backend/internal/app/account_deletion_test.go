package app

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"contractors-platform/backend/internal/modules/accounts"
	"contractors-platform/backend/internal/modules/accounts/definitions"
	accdomain "contractors-platform/backend/internal/modules/accounts/domain"
	accinfra "contractors-platform/backend/internal/modules/accounts/infrastructure"
	clientsinfra "contractors-platform/backend/internal/modules/clients/infrastructure"
	groupsinfra "contractors-platform/backend/internal/modules/groups/infrastructure"
	"contractors-platform/backend/internal/modules/onboarding/infrastructure"
	paydefs "contractors-platform/backend/internal/modules/payments/definitions"
	paymentsdomain "contractors-platform/backend/internal/modules/payments/domain"
	paymentsinfra "contractors-platform/backend/internal/modules/payments/infrastructure"
)

func TestDeleteAccountErasesOnlyThatContractor(t *testing.T) {
	onbRepo := infrastructure.NewMemoryRepository()
	accRepo := accinfra.NewMemoryRepository()
	clientsRepo := clientsinfra.NewMemoryRepository()
	groupsRepo := groupsinfra.NewMemoryRepository()
	paymentsRepo := paymentsinfra.NewMemoryRepository()
	mailer := &spyMailer{}
	handler, err := NewWith(Dependencies{
		Onboardings: onbRepo,
		Accounts:    accRepo,
		Clients:     clientsRepo,
		Groups:      groupsRepo,
		Payments:    paymentsRepo,
		Banks:       infrastructure.NewUnavailablePey(),
		Hasher:      accounts.NewPBKDF2Hasher(1_000),
		Mailer:      mailer,
		Policy:      accdomain.StrictPolicy(),
		Clock:       time.Now,
	})
	if err != nil {
		t.Fatal(err)
	}

	harness := &testHarness{handler: handler, mailer: mailer}
	cookie := signUpAndVerify(t, harness, "borrar@praxis.mx", "5512345678", "123456")
	created := submit(handler, validInput(), cookie)
	if created.Code != http.StatusCreated {
		t.Fatalf("onboarding: %d %s", created.Code, created.Body)
	}
	var vendor struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(created.Body.Bytes(), &vendor)
	clientsPath := "/api/contractors/" + vendor.ID + "/clients"
	listed := doJSON(handler, http.MethodGet, clientsPath, nil, cookie)
	var clients []struct {
		ClientID string `json:"clientId"`
	}
	_ = json.Unmarshal(listed.Body.Bytes(), &clients)
	if listed.Code != http.StatusOK || len(clients) != 1 {
		t.Fatalf("clients: %d %s", listed.Code, listed.Body)
	}
	grouped := doJSON(handler, http.MethodPost, "/api/contractors/"+vendor.ID+"/groups", map[string]any{
		"name": "Mensuales", "description": "", "defaultConcept": "Iguala",
		"unitAmountCents": 10000, "memberIds": []string{clients[0].ClientID},
	}, cookie)
	if grouped.Code != http.StatusCreated {
		t.Fatalf("group: %d %s", grouped.Code, grouped.Body)
	}
	archived := doJSON(handler, http.MethodPost, clientsPath+"/"+clients[0].ClientID+"/archive", nil, cookie)
	if archived.Code != http.StatusOK {
		t.Fatalf("archive: %d %s", archived.Code, archived.Body)
	}
	storeCharge(t, paymentsRepo, "pay-gone", vendor.ID)
	if already, err := paymentsRepo.RecordWebhook("hook-gone"); err != nil || already {
		t.Fatalf("webhook: already=%v err=%v", already, err)
	}

	otherCookie := signUpAndVerify(t, harness, "queda@praxis.mx", "5512345679", "123456")
	otherInput := validInput()
	otherInput["clabe"] = "012180001183597198"
	otherInput["name"] = "Beto"
	otherCreated := submit(handler, otherInput, otherCookie)
	if otherCreated.Code != http.StatusCreated {
		t.Fatalf("other onboarding: %d %s", otherCreated.Code, otherCreated.Body)
	}
	var other struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(otherCreated.Body.Bytes(), &other)
	storeCharge(t, paymentsRepo, "pay-kept", other.ID)

	if anon := doJSON(handler, http.MethodDelete, "/api/auth/account", nil, nil); anon.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous delete: %d %s", anon.Code, anon.Body)
	}
	deleted := doJSON(handler, http.MethodDelete, "/api/auth/account", nil, cookie)
	if deleted.Code != http.StatusNoContent || deleted.Body.Len() != 0 {
		t.Fatalf("delete: %d %s", deleted.Code, deleted.Body)
	}
	cleared := false
	for _, item := range deleted.Result().Cookies() {
		if item.Name == definitions.SessionCookieName && item.MaxAge < 0 {
			cleared = true
		}
	}
	if !cleared {
		t.Fatal("session cookie was not cleared")
	}
	if again := doJSON(handler, http.MethodDelete, "/api/auth/account", nil, cookie); again.Code != http.StatusUnauthorized {
		t.Fatalf("deleted session: %d %s", again.Code, again.Body)
	}
	if session := doJSON(handler, http.MethodGet, "/api/auth/session", nil, cookie); session.Code != http.StatusUnauthorized {
		t.Fatalf("session after delete: %d", session.Code)
	}
	if login := doJSON(handler, http.MethodPost, "/api/auth/login", map[string]string{
		"identifier": "borrar@praxis.mx", "pin": "123456",
	}, nil); login.Code != http.StatusUnauthorized {
		t.Fatalf("login after delete: %d %s", login.Code, login.Body)
	}

	if _, found := onbRepo.Find(vendor.ID); found {
		t.Fatal("onboarding record survived")
	}
	if rows, err := clientsRepo.List(vendor.ID); err != nil || len(rows) != 0 {
		t.Fatalf("clients survived: %v %+v", err, rows)
	}
	if groups, err := groupsRepo.ListGroups(vendor.ID); err != nil || len(groups) != 0 {
		t.Fatalf("groups survived: %v %+v", err, groups)
	}
	if charges, err := paymentsRepo.ListByVendor(vendor.ID); err != nil || len(charges) != 0 {
		t.Fatalf("charges survived: %v %+v", err, charges)
	}
	if events, err := paymentsRepo.EventsByVendor(vendor.ID, paymentsdomain.EventCursor{}, 20); err != nil || len(events) != 0 {
		t.Fatalf("events survived: %v %+v", err, events)
	}
	if _, found, err := accRepo.FindByEmail("borrar@praxis.mx"); err != nil || found {
		t.Fatalf("account survived: found=%v err=%v", found, err)
	}
	if already, err := paymentsRepo.RecordWebhook("hook-gone"); err != nil || !already {
		t.Fatalf("webhook idempotency: already=%v err=%v", already, err)
	}

	if _, found := onbRepo.Find(other.ID); !found {
		t.Fatal("the other contractor was deleted")
	}
	if charges, err := paymentsRepo.ListByVendor(other.ID); err != nil || len(charges) != 1 {
		t.Fatalf("other charges: %v %+v", err, charges)
	}
	if profile := doJSON(handler, http.MethodGet, "/api/onboarding/"+other.ID, nil, otherCookie); profile.Code != http.StatusOK {
		t.Fatalf("other profile: %d %s", profile.Code, profile.Body)
	}

	reuse := doJSON(handler, http.MethodPost, "/api/auth/signup", map[string]string{
		"email": "borrar@praxis.mx", "phone": "5512345678", "pin": "123456",
	}, nil)
	if reuse.Code != http.StatusCreated {
		t.Fatalf("email and phone should be reusable: %d %s", reuse.Code, reuse.Body)
	}
}

func TestDeleteAccountWithoutContractorAndRejectsDemo(t *testing.T) {
	h := newHarness(accdomain.StrictPolicy(), nil)
	signup := doJSON(h.handler, http.MethodPost, "/api/auth/signup", map[string]string{
		"email": "nuevo@praxis.mx", "phone": "5512000000", "pin": "123456",
	}, nil)
	if signup.Code != http.StatusCreated {
		t.Fatalf("signup: %d %s", signup.Code, signup.Body)
	}
	cookie := sessionCookieFrom(signup)
	deleted := doJSON(h.handler, http.MethodDelete, "/api/auth/account", nil, cookie)
	if deleted.Code != http.StatusNoContent {
		t.Fatalf("unverified delete: %d %s", deleted.Code, deleted.Body)
	}
	if _, found, err := h.accRepo.FindByEmail("nuevo@praxis.mx"); err != nil || found {
		t.Fatalf("unverified account survived: found=%v err=%v", found, err)
	}

	demo := newHarness(accdomain.DemoPolicy(), nil)
	demoLogin := doJSON(demo.handler, http.MethodPost, "/api/auth/demo", nil, nil)
	if demoLogin.Code != http.StatusOK {
		t.Fatalf("demo login: %d %s", demoLogin.Code, demoLogin.Body)
	}
	demoCookie := sessionCookieFrom(demoLogin)
	refused := doJSON(demo.handler, http.MethodDelete, "/api/auth/account", nil, demoCookie)
	if refused.Code != http.StatusForbidden || !containsCode(refused.Body.String(), definitions.ErrorCodeDemoProtected) {
		t.Fatalf("demo delete: %d %s", refused.Code, refused.Body)
	}
	if session := doJSON(demo.handler, http.MethodGet, "/api/auth/session", nil, demoCookie); session.Code != http.StatusOK {
		t.Fatalf("demo session after refused delete: %d %s", session.Code, session.Body)
	}
}

func containsCode(body, code string) bool {
	var payload struct {
		Code string `json:"code"`
	}
	_ = json.Unmarshal([]byte(body), &payload)
	return payload.Code == code
}

func storeCharge(t *testing.T, repo *paymentsinfra.MemoryRepository, id, vendorID string) {
	t.Helper()
	now := time.Date(2026, 11, 14, 12, 0, 0, 0, time.UTC)
	attempt := paymentsdomain.NewAttempt(id, paydefs.MethodCodiQR, "bank-"+vendorID, now)
	attempt = paymentsdomain.AttachResult(attempt, paymentsdomain.Result{PeyID: "pey-" + id, QR: "QR-" + id, Image: "img"})
	_, err := repo.Create(paymentsdomain.Payment{
		ID: id, VendorID: vendorID, ClientName: "Luis", ClientPhone: "5551234567",
		Concept: "Mensualidad", AmountCents: 15000, DueDate: "2026-12-01",
		Status: paydefs.ChargePending, Version: paydefs.FirstVersion, Attempt: attempt,
	})
	if err != nil {
		t.Fatal(err)
	}
}
