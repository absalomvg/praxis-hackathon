package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"contractors-platform/backend/internal/modules/accounts"
	accdomain "contractors-platform/backend/internal/modules/accounts/domain"
	accinfra "contractors-platform/backend/internal/modules/accounts/infrastructure"
	"contractors-platform/backend/internal/modules/onboarding/infrastructure"
)

// chargeHarness levanta la API con un Pey falso (cuenta ACTIVE, QR numerados) y reloj de prueba.
type chargeHarness struct {
	handler http.Handler
	clock   *testClock
	cookie  *http.Cookie
	vendor  string
	qrs     *atomic.Int32
}

func newChargeHarness(t *testing.T) *chargeHarness {
	t.Helper()
	qrs := &atomic.Int32{}
	pey := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "application/json")
		switch {
		case request.Method == http.MethodPost && request.URL.Path == "/bank-account":
			_, _ = writer.Write([]byte(`{"id":"01BANK","codiStatus":"ACTIVE"}`))
		case request.Method == http.MethodPost && request.URL.Path == "/codi/qr":
			n := qrs.Add(1)
			_, _ = writer.Write([]byte(`{"id":"01QR` + string(rune('0'+n)) + `","qrString":"QR` + string(rune('0'+n)) + `"}`))
		default:
			writer.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(pey.Close)
	client := infrastructure.NewPeyClient(pey.URL, "secret")
	clock := newTestClock()
	handler, err := NewWith(Dependencies{
		Onboardings: infrastructure.NewMemoryRepository(),
		Accounts:    accinfra.NewMemoryRepository(),
		Banks:       client,
		Collector:   client,
		Hasher:      accounts.NewPBKDF2Hasher(1_000),
		Mailer:      accounts.NewLogMailer(),
		Policy:      accdomain.DemoPolicy(),
		Clock:       clock.Now,
	})
	if err != nil {
		t.Fatal(err)
	}
	signup := doJSON(handler, http.MethodPost, "/api/auth/signup", map[string]string{"email": "cobros@praxis.mx", "phone": "5512345678", "pin": "123456"}, nil)
	if signup.Code != http.StatusCreated {
		t.Fatalf("signup: %d %s", signup.Code, signup.Body)
	}
	cookie := sessionCookieFrom(signup)
	onboarding := doJSON(handler, http.MethodPost, "/api/onboarding", map[string]any{
		"name": "Ana", "profession": "Electricista", "clabe": "002010077777777771",
		"client": map[string]string{"name": "Luis", "phone": "5551234567", "email": "luis@example.com"},
	}, cookie)
	var created struct {
		ID        string `json:"id"`
		BankReady bool   `json:"bankReady"`
	}
	_ = json.Unmarshal(onboarding.Body.Bytes(), &created)
	if onboarding.Code != http.StatusCreated || !created.BankReady {
		t.Fatalf("onboarding: %d %s", onboarding.Code, onboarding.Body)
	}
	return &chargeHarness{handler: handler, clock: clock, cookie: cookie, vendor: created.ID, qrs: qrs}
}

type chargeView struct {
	ID            string `json:"id"`
	Status        string `json:"status"`
	Version       int    `json:"version"`
	ReminderCount int    `json:"reminderCount"`
	CodiQRString  string `json:"codiQrString"`
	Attempt       struct {
		Status    string `json:"status"`
		ExpiresAt string `json:"expiresAt"`
	} `json:"attempt"`
}

func (h *chargeHarness) createQR(t *testing.T) chargeView {
	t.Helper()
	response := doJSON(h.handler, http.MethodPost, "/api/payments", map[string]any{
		"onboardingId": h.vendor, "clientName": "Luis", "concept": "Instalación", "amountCents": 45000, "method": "CODI_QR",
	}, h.cookie)
	if response.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", response.Code, response.Body)
	}
	var view chargeView
	_ = json.Unmarshal(response.Body.Bytes(), &view)
	return view
}

func TestChargeKeepsItsDebtAcrossAttempts(t *testing.T) {
	h := newChargeHarness(t)
	charge := h.createQR(t)
	if charge.Status != "PENDING_PAYMENT" || charge.Version != 1 || charge.CodiQRString != "QR1" || charge.Attempt.Status != "active" || charge.Attempt.ExpiresAt == "" {
		t.Fatalf("created: %+v", charge)
	}
	attempts := "/api/payments/" + charge.ID + "/attempts"

	busy := doJSON(h.handler, http.MethodPost, attempts, map[string]string{"method": "CODI_QR"}, h.cookie)
	if busy.Code != http.StatusConflict || !strings.Contains(busy.Body.String(), `"payment_in_progress"`) || h.qrs.Load() != 1 {
		t.Fatalf("a live QR must block a new one: %d %s calls=%d", busy.Code, busy.Body, h.qrs.Load())
	}

	h.clock.Advance(7 * time.Minute)
	read := doJSON(h.handler, http.MethodGet, "/api/payments/"+charge.ID, nil, h.cookie)
	var expired chargeView
	_ = json.Unmarshal(read.Body.Bytes(), &expired)
	if expired.Status != "PENDING_PAYMENT" || expired.Attempt.Status != "expired" || expired.CodiQRString != "" {
		t.Fatalf("an expired QR keeps the debt pending: %+v", expired)
	}

	renewed := doJSON(h.handler, http.MethodPost, attempts, map[string]string{"method": "CODI_QR"}, h.cookie)
	var next chargeView
	_ = json.Unmarshal(renewed.Body.Bytes(), &next)
	if renewed.Code != http.StatusCreated || next.ID != charge.ID || next.CodiQRString != "QR2" || next.Version != 2 || next.Attempt.Status != "active" {
		t.Fatalf("new attempt: %d %s", renewed.Code, renewed.Body)
	}

	other := doJSON(h.handler, http.MethodPost, "/api/auth/signup", map[string]string{"email": "otro@praxis.mx", "phone": "5512345679", "pin": "123456"}, nil)
	if foreign := doJSON(h.handler, http.MethodPost, attempts, map[string]string{"method": "CODI_QR"}, sessionCookieFrom(other)); foreign.Code != http.StatusNotFound {
		t.Fatalf("another account: %d %s", foreign.Code, foreign.Body)
	}
	if bad := doJSON(h.handler, http.MethodPost, attempts, map[string]string{"method": "CASH"}, h.cookie); bad.Code != http.StatusUnprocessableEntity {
		t.Fatalf("unknown method: %d %s", bad.Code, bad.Body)
	}
}

func TestRemindRecordsAndWaits24Hours(t *testing.T) {
	h := newChargeHarness(t)
	charge := h.createQR(t)
	remind := "/api/payments/" + charge.ID + "/remind"

	first := doJSON(h.handler, http.MethodPost, remind, nil, h.cookie)
	var body struct {
		Payment  chargeView `json:"payment"`
		Reminder struct {
			Message     string `json:"message"`
			WhatsAppURL string `json:"whatsappUrl"`
		} `json:"reminder"`
	}
	_ = json.Unmarshal(first.Body.Bytes(), &body)
	if first.Code != http.StatusOK || body.Payment.ReminderCount != 1 || !strings.Contains(body.Reminder.Message, "$450.00") ||
		!strings.HasPrefix(body.Reminder.WhatsAppURL, "https://wa.me/525551234567?text=") {
		t.Fatalf("remind: %d %s", first.Code, first.Body)
	}

	h.clock.Advance(time.Hour)
	again := doJSON(h.handler, http.MethodPost, remind, nil, h.cookie)
	if again.Code != http.StatusTooManyRequests || again.Header().Get("Retry-After") != "82800" || !strings.Contains(again.Body.String(), `"reminder_too_soon"`) {
		t.Fatalf("cooldown: %d %s retry=%s", again.Code, again.Body, again.Header().Get("Retry-After"))
	}
	h.clock.Advance(23 * time.Hour)
	if later := doJSON(h.handler, http.MethodPost, remind, nil, h.cookie); later.Code != http.StatusOK {
		t.Fatalf("after 24 h: %d %s", later.Code, later.Body)
	}
	if missing := doJSON(h.handler, http.MethodPost, "/api/payments/nope/remind", nil, h.cookie); missing.Code != http.StatusNotFound {
		t.Fatalf("unknown charge: %d", missing.Code)
	}
}

func TestDashboardChargesReadTheRealCharges(t *testing.T) {
	h := newChargeHarness(t)
	first := h.createQR(t)
	h.clock.Advance(time.Minute)
	second := h.createQR(t)
	base := "/api/contractors/" + h.vendor + "/dashboard/charges"

	listed := doJSON(h.handler, http.MethodGet, base+"?sort=created", nil, h.cookie)
	var page struct {
		Charges []struct {
			ChargeID       string   `json:"chargeId"`
			Status         string   `json:"status"`
			Version        int      `json:"version"`
			CustomerName   string   `json:"customerName"`
			DueDate        *string  `json:"dueDate"`
			EditableFields []string `json:"editableFields"`
			Tags           []string `json:"tags"`
		} `json:"charges"`
		Totals struct {
			Count       int   `json:"count"`
			AmountCents int64 `json:"amountCents"`
		} `json:"totals"`
		NextCursor *string `json:"nextCursor"`
	}
	_ = json.Unmarshal(listed.Body.Bytes(), &page)
	if listed.Code != http.StatusOK || len(page.Charges) != 2 || page.Charges[0].ChargeID != second.ID ||
		page.Totals.Count != 2 || page.Totals.AmountCents != 90000 || page.NextCursor != nil {
		t.Fatalf("charges: %d %s", listed.Code, listed.Body)
	}
	row := page.Charges[0]
	if row.Status != "pending" || row.Version != 1 || row.CustomerName != "Luis" || row.DueDate != nil ||
		strings.Join(row.EditableFields, ",") != "concept,dueDate,amountCents,note,tags" || row.Tags == nil {
		t.Fatalf("row: %+v", row)
	}

	paged := doJSON(h.handler, http.MethodGet, base+"?sort=created&limit=1", nil, h.cookie)
	_ = json.Unmarshal(paged.Body.Bytes(), &page)
	if len(page.Charges) != 1 || page.NextCursor == nil {
		t.Fatalf("limit=1: %s", paged.Body)
	}
	next := doJSON(h.handler, http.MethodGet, base+"?sort=created&limit=1&cursor="+*page.NextCursor, nil, h.cookie)
	_ = json.Unmarshal(next.Body.Bytes(), &page)
	if len(page.Charges) != 1 || page.Charges[0].ChargeID != first.ID || page.NextCursor != nil {
		t.Fatalf("page 2: %s", next.Body)
	}

	for _, query := range []string{"?status=lost", "?limit=500", "?cursor=nope", "?from=2026-13-01", "?from=2026-11-20&to=2026-11-01", "?search=a"} {
		if bad := doJSON(h.handler, http.MethodGet, base+query, nil, h.cookie); bad.Code != http.StatusBadRequest {
			t.Fatalf("%s: %d %s", query, bad.Code, bad.Body)
		}
	}

	detail := doJSON(h.handler, http.MethodGet, base+"/"+first.ID, nil, h.cookie)
	var charge struct {
		Charge struct {
			ChargeID string `json:"chargeId"`
		} `json:"charge"`
		Timeline []struct {
			Type          string  `json:"type"`
			CustomerName  string  `json:"customerName"`
			Concept       string  `json:"concept"`
			PaymentMethod *string `json:"paymentMethod"`
		} `json:"timeline"`
	}
	_ = json.Unmarshal(detail.Body.Bytes(), &charge)
	if detail.Code != http.StatusOK || charge.Charge.ChargeID != first.ID || len(charge.Timeline) != 1 ||
		charge.Timeline[0].Type != "charge_created" || charge.Timeline[0].Concept != "Instalación" || charge.Timeline[0].PaymentMethod != nil {
		t.Fatalf("detail: %d %s", detail.Code, detail.Body)
	}
	if missing := doJSON(h.handler, http.MethodGet, base+"/nope", nil, h.cookie); missing.Code != http.StatusNotFound {
		t.Fatalf("unknown charge: %d", missing.Code)
	}
	other := doJSON(h.handler, http.MethodPost, "/api/auth/signup", map[string]string{"email": "otro@praxis.mx", "phone": "5512345679", "pin": "123456"}, nil)
	if foreign := doJSON(h.handler, http.MethodGet, base, nil, sessionCookieFrom(other)); foreign.Code != http.StatusNotFound {
		t.Fatalf("another account: %d", foreign.Code)
	}
}

func TestDashboardCustomersShowWhoOwesWhat(t *testing.T) {
	h := newChargeHarness(t)
	paid := h.createQR(t)
	h.createQR(t)
	webhook := doJSON(h.handler, http.MethodPost, "/api/webhooks/pey", map[string]string{"type": "codi.qr.payment_received", "codiQrId": "01QR1"}, nil)
	if webhook.Code != http.StatusOK || !strings.Contains(webhook.Body.String(), `"settled"`) {
		t.Fatalf("webhook: %d %s", webhook.Code, webhook.Body)
	}
	base := "/api/contractors/" + h.vendor + "/dashboard/customers"
	listed := doJSON(h.handler, http.MethodGet, base, nil, h.cookie)
	var page struct {
		Customers []struct {
			CustomerID string `json:"customerId"`
			Name       string `json:"name"`
			Standing   string `json:"standing"`
			Balance    struct {
				OutstandingCents int64 `json:"outstandingCents"`
				OverdueCents     int64 `json:"overdueCents"`
			} `json:"balance"`
			LastPayment *struct {
				AmountCents int64  `json:"amountCents"`
				Method      string `json:"method"`
			} `json:"lastPayment"`
		} `json:"customers"`
		Counts struct {
			All     int `json:"all"`
			Pending int `json:"pending"`
		} `json:"counts"`
	}
	_ = json.Unmarshal(listed.Body.Bytes(), &page)
	if listed.Code != http.StatusOK || len(page.Customers) != 1 || page.Counts.All != 1 || page.Counts.Pending != 1 {
		t.Fatalf("customers: %d %s", listed.Code, listed.Body)
	}
	luis := page.Customers[0]
	if luis.Name != "Luis" || luis.Standing != "pending" || luis.Balance.OutstandingCents != 45000 || luis.Balance.OverdueCents != 0 ||
		luis.LastPayment == nil || luis.LastPayment.AmountCents != 45000 || luis.LastPayment.Method != "codi" {
		t.Fatalf("luis: %+v", luis)
	}

	detail := doJSON(h.handler, http.MethodGet, base+"/"+luis.CustomerID+"?limit=1", nil, h.cookie)
	var customer struct {
		Phone  string `json:"phone"`
		Totals struct {
			PaidCents int64 `json:"paidCents"`
			PaidCount int   `json:"paidCount"`
		} `json:"totals"`
		Charges []struct {
			ChargeID string `json:"chargeId"`
		} `json:"charges"`
		NextCursor *string `json:"nextCursor"`
	}
	_ = json.Unmarshal(detail.Body.Bytes(), &customer)
	if detail.Code != http.StatusOK || customer.Phone == "" || customer.Totals.PaidCents != 45000 || customer.Totals.PaidCount != 1 ||
		len(customer.Charges) != 1 || customer.NextCursor == nil {
		t.Fatalf("detail: %d %s", detail.Code, detail.Body)
	}
	older := doJSON(h.handler, http.MethodGet, base+"/"+luis.CustomerID+"?limit=1&cursor="+*customer.NextCursor, nil, h.cookie)
	_ = json.Unmarshal(older.Body.Bytes(), &customer)
	if len(customer.Charges) != 1 || customer.Charges[0].ChargeID != paid.ID || customer.NextCursor != nil {
		t.Fatalf("history page 2 must be the oldest charge: %s", older.Body)
	}
	if missing := doJSON(h.handler, http.MethodGet, base+"/nope", nil, h.cookie); missing.Code != http.StatusNotFound {
		t.Fatalf("unknown customer: %d", missing.Code)
	}
	if bad := doJSON(h.handler, http.MethodGet, base+"?standing=late", nil, h.cookie); bad.Code != http.StatusBadRequest {
		t.Fatalf("bad standing: %d", bad.Code)
	}
}

func TestDashboardActivityFeedIsTheEventLog(t *testing.T) {
	h := newChargeHarness(t)
	charge := h.createQR(t)
	h.clock.Advance(time.Minute)
	if response := doJSON(h.handler, http.MethodPost, "/api/payments/"+charge.ID+"/remind", nil, h.cookie); response.Code != http.StatusOK {
		t.Fatalf("remind: %d %s", response.Code, response.Body)
	}
	h.clock.Advance(time.Minute)
	if response := doJSON(h.handler, http.MethodPost, "/api/webhooks/pey", map[string]string{"type": "codi.qr.payment_received", "codiQrId": "01QR1"}, nil); response.Code != http.StatusOK {
		t.Fatalf("webhook: %d %s", response.Code, response.Body)
	}
	h.clock.Advance(time.Minute)
	h.createQR(t)

	base := "/api/contractors/" + h.vendor + "/dashboard/activity"
	type feed struct {
		Items []struct {
			Type          string  `json:"type"`
			ChargeID      string  `json:"chargeId"`
			CustomerName  string  `json:"customerName"`
			Concept       string  `json:"concept"`
			AmountCents   int64   `json:"amountCents"`
			PaymentMethod *string `json:"paymentMethod"`
		} `json:"items"`
		NextCursor *string `json:"nextCursor"`
	}
	var first feed
	response := doJSON(h.handler, http.MethodGet, base+"?limit=2", nil, h.cookie)
	_ = json.Unmarshal(response.Body.Bytes(), &first)
	if response.Code != http.StatusOK || len(first.Items) != 2 || first.NextCursor == nil ||
		first.Items[0].Type != "charge_created" || first.Items[1].Type != "payment_received" ||
		first.Items[1].PaymentMethod == nil || *first.Items[1].PaymentMethod != "codi" || first.Items[1].ChargeID != charge.ID ||
		first.Items[1].CustomerName != "Luis" || first.Items[1].AmountCents != 45000 {
		t.Fatalf("page 1: %d %s", response.Code, response.Body)
	}
	var second feed
	response = doJSON(h.handler, http.MethodGet, base+"?limit=2&cursor="+*first.NextCursor, nil, h.cookie)
	_ = json.Unmarshal(response.Body.Bytes(), &second)
	if len(second.Items) != 2 || second.Items[0].Type != "reminder_sent" || second.Items[1].Type != "charge_created" ||
		second.Items[1].PaymentMethod != nil || second.NextCursor != nil {
		t.Fatalf("page 2: %s", response.Body)
	}
	if bad := doJSON(h.handler, http.MethodGet, base+"?cursor=bad", nil, h.cookie); bad.Code != http.StatusBadRequest {
		t.Fatalf("bad cursor: %d", bad.Code)
	}
}

func TestDashboardChargeActionsGoThroughPayments(t *testing.T) {
	h := newChargeHarness(t)
	charge := h.createQR(t)
	base := "/api/contractors/" + h.vendor + "/dashboard/charges/" + charge.ID
	type row struct {
		Status         string   `json:"status"`
		Version        int      `json:"version"`
		Concept        string   `json:"concept"`
		PaymentMethod  *string  `json:"paymentMethod"`
		EditableFields []string `json:"editableFields"`
	}
	read := func(response *httptest.ResponseRecorder) row {
		var value row
		_ = json.Unmarshal(response.Body.Bytes(), &value)
		return value
	}
	expectCode := func(name string, response *httptest.ResponseRecorder, status int, code string) {
		t.Helper()
		if response.Code != status || (code != "" && !strings.Contains(response.Body.String(), `"code":"`+code+`"`)) {
			t.Fatalf("%s: %d %s", name, response.Code, response.Body)
		}
	}

	edited := doJSON(h.handler, http.MethodPatch, base, map[string]any{"version": 1, "concept": "Instalación eléctrica"}, h.cookie)
	if edited.Code != http.StatusOK || read(edited).Version != 2 || read(edited).Concept != "Instalación eléctrica" {
		t.Fatalf("edit concept: %d %s", edited.Code, edited.Body)
	}
	expectCode("stale version", doJSON(h.handler, http.MethodPatch, base, map[string]any{"version": 1, "concept": "Otro"}, h.cookie), http.StatusConflict, "version_conflict")
	expectCode("amount during live QR", doJSON(h.handler, http.MethodPatch, base, map[string]any{"version": 2, "amountCents": 50000}, h.cookie), http.StatusConflict, "payment_in_progress")
	expectCode("manual during live QR", doJSON(h.handler, http.MethodPost, base+"/manual-payment", map[string]any{"version": 2, "method": "cash"}, h.cookie), http.StatusConflict, "payment_in_progress")
	noted := doJSON(h.handler, http.MethodPatch, base, map[string]any{"version": 2, "note": "hola", "tags": []string{"Obra"}}, h.cookie)
	if noted.Code != http.StatusOK || read(noted).Version != 3 {
		t.Fatalf("note: %d %s", noted.Code, noted.Body)
	}
	expectCode("bad manual method", doJSON(h.handler, http.MethodPost, base+"/manual-payment", map[string]any{"version": 3, "method": "codi"}, h.cookie), http.StatusUnprocessableEntity, "")

	h.clock.Advance(7 * time.Minute)
	paid := doJSON(h.handler, http.MethodPost, base+"/manual-payment", map[string]any{"version": 3, "method": "cash"}, h.cookie)
	if paid.Code != http.StatusOK || read(paid).Status != "paid" || read(paid).PaymentMethod == nil || *read(paid).PaymentMethod != "cash" || !strings.Contains(paid.Body.String(), `"note"`) {
		t.Fatalf("manual payment: %d %s", paid.Code, paid.Body)
	}
	expectCode("cancel a paid charge", doJSON(h.handler, http.MethodPost, base+"/cancel", map[string]any{"version": 4}, h.cookie), http.StatusConflict, "charge_not_cancellable")

	second := h.createQR(t)
	cancelled := doJSON(h.handler, http.MethodPost, "/api/contractors/"+h.vendor+"/dashboard/charges/"+second.ID+"/cancel", map[string]any{"version": 1, "reason": "duplicado"}, h.cookie)
	if cancelled.Code != http.StatusOK || read(cancelled).Status != "cancelled" {
		t.Fatalf("cancel: %d %s", cancelled.Code, cancelled.Body)
	}
	other := doJSON(h.handler, http.MethodPost, "/api/auth/signup", map[string]string{"email": "otro@praxis.mx", "phone": "5512345679", "pin": "123456"}, nil)
	if foreign := doJSON(h.handler, http.MethodPost, base+"/cancel", map[string]any{"version": 3}, sessionCookieFrom(other)); foreign.Code != http.StatusNotFound {
		t.Fatalf("another account: %d", foreign.Code)
	}
	if unknown := doJSON(h.handler, http.MethodPatch, "/api/contractors/"+h.vendor+"/dashboard/charges/nope", map[string]any{"version": 1, "concept": "x"}, h.cookie); unknown.Code != http.StatusNotFound {
		t.Fatalf("unknown charge: %d %s", unknown.Code, unknown.Body)
	}
}
