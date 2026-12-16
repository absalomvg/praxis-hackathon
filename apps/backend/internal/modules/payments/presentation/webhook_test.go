package presentation

import (
	"bytes"
	"context"
	"contractors-platform/backend/internal/modules/payments/definitions"
	"contractors-platform/backend/internal/modules/payments/domain"
	"contractors-platform/backend/internal/modules/payments/infrastructure"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// webhookNow es el reloj de las pruebas: coincide con el webhook-timestamp firmado.
func webhookNow() time.Time { return time.Unix(1790724818, 0) }

func pendingQR(t *testing.T, repo *infrastructure.MemoryRepository) domain.Payment {
	t.Helper()
	saved, err := repo.Create(qrCharge("pay-200", "01HXYZQR200"))
	if err != nil {
		t.Fatalf("save: %v", err)
	}
	return saved
}

// qrCharge es un cobro pendiente con un intento CoDi QR ya aceptado por Pey.
func qrCharge(id, peyID string) domain.Payment {
	attempt := domain.NewAttempt(id, definitions.MethodCodiQR, "bank-1", webhookNow())
	return domain.Payment{
		ID: id, VendorID: "vendor-1", ClientName: "Luis López", Concept: "Revisión eléctrica",
		AmountCents: 50000, Status: definitions.ChargePending, Version: definitions.FirstVersion,
		Attempt: domain.AttachResult(attempt, domain.Result{PeyID: peyID, QR: "QRDATA"}),
	}
}

func postWebhook(handler http.HandlerFunc, payload []byte, headers map[string]string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodPost, "/api/webhooks/pey", bytes.NewReader(payload))
	for key, value := range headers {
		request.Header.Set(key, value)
	}
	recorder := httptest.NewRecorder()
	handler(recorder, request)
	return recorder
}

func signWebhook(secret, id, ts string, body []byte) string {
	key := decodeWebhookSecret(secret)
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(id + "." + ts + "."))
	mac.Write(body)
	return "v1," + base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func TestPeyWebhookVerifiesSignatureSettlesAndDeduplicates(t *testing.T) {
	repo := infrastructure.NewMemoryRepository()
	saved, err := repo.Create(qrCharge("pay-100", "01HXYZQR123"))
	if err != nil {
		t.Fatalf("save: %v", err)
	}

	secret := "whsec_" + base64.StdEncoding.EncodeToString([]byte("test-pey-secret-key"))
	handler := PeyWebhook(repo, domain.WebhookPolicy{Secret: secret, Required: true}, webhookNow)
	payload := []byte(`{"type":"codi.qr.payment_received","codiQrId":"01HXYZQR123","amount":500}`)

	// Invalid signature must be rejected.
	badReq := httptest.NewRequest(http.MethodPost, "/api/webhooks/pey", bytes.NewReader(payload))
	badReq.Header.Set("webhook-id", "wh_1")
	badReq.Header.Set("webhook-timestamp", "1790724818")
	badReq.Header.Set("webhook-signature", "v1,invalid")
	badRec := httptest.NewRecorder()
	handler(badRec, badReq)
	if badRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for bad signature, got %d", badRec.Code)
	}

	// Valid signature settles the payment.
	goodReq := httptest.NewRequest(http.MethodPost, "/api/webhooks/pey", bytes.NewReader(payload))
	goodReq.Header.Set("webhook-id", "wh_1")
	goodReq.Header.Set("webhook-timestamp", "1790724818")
	goodReq.Header.Set("webhook-signature", signWebhook(secret, "wh_1", "1790724818", payload))
	goodRec := httptest.NewRecorder()
	handler(goodRec, goodReq)
	if goodRec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", goodRec.Code, goodRec.Body.String())
	}

	items, err := repo.ListByVendor(saved.VendorID)
	if err != nil || len(items) != 1 || items[0].Status != definitions.ChargePaid || items[0].PaidAt == "" || items[0].PaidMethod != definitions.PaidCodi || items[0].PaidCents != items[0].AmountCents {
		t.Fatalf("expected settled payment, got %+v err=%v", items, err)
	}
	events, err := repo.EventsByPayment(saved.ID)
	if err != nil || !hasEvent(events, definitions.EventPaymentReceived) {
		t.Fatalf("dashboard event: %+v err=%v", events, err)
	}

	// Replaying the same webhook-id must be idempotent.
	dupReq := httptest.NewRequest(http.MethodPost, "/api/webhooks/pey", bytes.NewReader(payload))
	dupReq.Header.Set("webhook-id", "wh_1")
	dupReq.Header.Set("webhook-timestamp", "1790724818")
	dupReq.Header.Set("webhook-signature", signWebhook(secret, "wh_1", "1790724818", payload))
	dupRec := httptest.NewRecorder()
	handler(dupRec, dupReq)
	if dupRec.Code != http.StatusOK || !bytes.Contains(dupRec.Body.Bytes(), []byte(`"duplicate"`)) {
		t.Fatalf("expected duplicate response, got %d: %s", dupRec.Code, dupRec.Body.String())
	}
}

func TestPeyWebhookRejectsStaleTimestamps(t *testing.T) {
	repo := infrastructure.NewMemoryRepository()
	saved := pendingQR(t, repo)
	secret := "whsec_" + base64.StdEncoding.EncodeToString([]byte("test-pey-secret-key"))
	handler := PeyWebhook(repo, domain.WebhookPolicy{Secret: secret, Required: true}, webhookNow)
	payload := []byte(`{"type":"codi.qr.payment_received","codiQrId":"01HXYZQR200"}`)

	for _, ts := range []string{"1790724217", "1790725419", "not-a-number"} { // 601 s antes, 601 s después, inválido
		response := postWebhook(handler, payload, map[string]string{
			"webhook-id": "wh_" + ts, "webhook-timestamp": ts, "webhook-signature": signWebhook(secret, "wh_"+ts, ts, payload),
		})
		if response.Code != http.StatusUnauthorized {
			t.Fatalf("ts=%s: expected 401, got %d %s", ts, response.Code, response.Body)
		}
	}
	if items, _ := repo.ListByVendor(saved.VendorID); items[0].Status != definitions.ChargePending {
		t.Fatalf("stale webhooks must not settle: %+v", items[0])
	}

	edge := "1790725118" // exactamente 300 s después
	response := postWebhook(handler, payload, map[string]string{
		"webhook-id": "wh_edge", "webhook-timestamp": edge, "webhook-signature": signWebhook(secret, "wh_edge", edge, payload),
	})
	if response.Code != http.StatusOK || !bytes.Contains(response.Body.Bytes(), []byte(`"settled"`)) {
		t.Fatalf("timestamp at the tolerance edge must be accepted: %d %s", response.Code, response.Body)
	}
}

func TestPeyWebhookWithoutSecretIsRejectedWhenPeyIsEnabled(t *testing.T) {
	repo := infrastructure.NewMemoryRepository()
	saved := pendingQR(t, repo)
	handler := PeyWebhook(repo, domain.WebhookPolicy{Required: true}, webhookNow)
	response := postWebhook(handler, []byte(`{"type":"codi.qr.payment_received","codiQrId":"01HXYZQR200"}`), nil)
	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d %s", response.Code, response.Body)
	}
	if items, _ := repo.ListByVendor(saved.VendorID); items[0].Status != definitions.ChargePending {
		t.Fatalf("unsigned webhook settled a payment: %+v", items[0])
	}
}

func TestPeyWebhookAcceptsUnsignedOnlyInLocalModeWithoutPey(t *testing.T) {
	repo := infrastructure.NewMemoryRepository()
	saved := pendingQR(t, repo)
	handler := PeyWebhook(repo, domain.WebhookPolicy{}, webhookNow)
	response := postWebhook(handler, []byte(`{"type":"codi.qr.payment_received","codiQrId":"01HXYZQR200"}`), nil)
	if response.Code != http.StatusOK {
		t.Fatalf("expected 200 in local mode, got %d %s", response.Code, response.Body)
	}
	if items, _ := repo.ListByVendor(saved.VendorID); items[0].Status != definitions.ChargePaid {
		t.Fatalf("local unsigned webhook should settle: %+v", items[0])
	}
	if bytes.Contains(response.Body.Bytes(), []byte("Luis López")) {
		t.Fatalf("webhook response must not leak client PII: %s", response.Body.String())
	}
}

func TestPeyWebhookHandlesBankAccountUpdatedWithoutLeakingCLABE(t *testing.T) {
	repo := infrastructure.NewMemoryRepository()
	secret := "whsec_" + base64.StdEncoding.EncodeToString([]byte("test-pey-secret-key"))
	var gotBankID, gotStatus string
	handler := PeyWebhook(repo, domain.WebhookPolicy{Secret: secret, Required: true}, webhookNow, func(_ context.Context, bankAccountID, codiStatus string) (bool, error) {
		gotBankID = bankAccountID
		gotStatus = codiStatus
		return true, nil
	})
	payload := []byte(`{"type":"bank.account.updated","bankAccountId":"01JBAVWE4NS5TGXHWGMX3KH23Q","codiStatus":"ACTIVE","clabe":"012180001234567899"}`)
	headers := map[string]string{
		"webhook-id":        "wh_bank_1",
		"webhook-timestamp": "1790724818",
		"webhook-signature": signWebhook(secret, "wh_bank_1", "1790724818", payload),
	}

	res := postWebhook(handler, payload, headers)
	if res.Code != http.StatusOK || !bytes.Contains(res.Body.Bytes(), []byte(`"updated"`)) {
		t.Fatalf("expected 200 updated, got %d %s", res.Code, res.Body.String())
	}
	if gotBankID != "01JBAVWE4NS5TGXHWGMX3KH23Q" || gotStatus != "ACTIVE" {
		t.Fatalf("unexpected callback args: id=%q status=%q", gotBankID, gotStatus)
	}
	if bytes.Contains(res.Body.Bytes(), []byte("012180001234567899")) {
		t.Fatalf("webhook response must never echo CLABE: %s", res.Body.String())
	}

	// Duplicate webhook-id must be deduplicated.
	dup := postWebhook(handler, payload, headers)
	if dup.Code != http.StatusOK || !bytes.Contains(dup.Body.Bytes(), []byte(`"duplicate"`)) {
		t.Fatalf("expected duplicate on replay, got %d %s", dup.Code, dup.Body.String())
	}
}

func TestSignedPushWebhookSettlesAndRecordsPaymentReceived(t *testing.T) {
	repo := infrastructure.NewMemoryRepository()
	attempt := domain.NewAttempt("pay-push", definitions.MethodCodiPush, "bank-1", webhookNow())
	saved, err := repo.Create(domain.Payment{
		ID: "pay-push", VendorID: "vendor-1", ClientName: "Luis López", Concept: "Revisión",
		AmountCents: 45000, Status: definitions.ChargePending, Version: definitions.FirstVersion,
		Attempt: domain.AttachResult(attempt, domain.Result{PeyID: "01PUSH"}),
	})
	if err != nil {
		t.Fatal(err)
	}
	secret := "whsec_" + base64.StdEncoding.EncodeToString([]byte("test-pey-secret-key"))
	handler := PeyWebhook(repo, domain.WebhookPolicy{Secret: secret, Required: true}, webhookNow)
	payload := []byte(`{"type":"codi.pn.payment_received","transactionId":"01PUSH","amount":450}`)
	response := postWebhook(handler, payload, map[string]string{
		"webhook-id": "wh_push", "webhook-timestamp": "1790724818",
		"webhook-signature": signWebhook(secret, "wh_push", "1790724818", payload),
	})
	if response.Code != http.StatusOK || !bytes.Contains(response.Body.Bytes(), []byte(`"settled"`)) {
		t.Fatalf("push: %d %s", response.Code, response.Body)
	}
	items, err := repo.ListByVendor(saved.VendorID)
	events, eventErr := repo.EventsByPayment(saved.ID)
	if err != nil || eventErr != nil || len(items) != 1 || items[0].Status != definitions.ChargePaid || items[0].PaidCents != 45000 ||
		!hasEvent(events, definitions.EventPaymentReceived) {
		t.Fatalf("settled push: items=%+v events=%+v err=%v %v", items, events, err, eventErr)
	}
}

func hasEvent(events []domain.Event, kind string) bool {
	for _, event := range events {
		if event.Type == kind {
			return true
		}
	}
	return false
}

func TestPosterWebhookCreatesOnePaidChargeAndIgnoresAMissingAmount(t *testing.T) {
	repo := infrastructure.NewMemoryRepository()
	if err := repo.SavePoster(domain.Poster{
		VendorID: "vendor-1", PeyID: "01POSTER", Concept: "Mostrador", QRString: "QR", BankAccountID: "bank-1",
	}); err != nil {
		t.Fatal(err)
	}
	secret := "whsec_" + base64.StdEncoding.EncodeToString([]byte("test-pey-secret-key"))
	handler := PeyWebhook(repo, domain.WebhookPolicy{Secret: secret, Required: true}, webhookNow)

	missing := []byte(`{"type":"codi.qr.payment_received","codiQrId":"01POSTER"}`)
	response := postWebhook(handler, missing, map[string]string{
		"webhook-id": "wh_poster_empty", "webhook-timestamp": "1790724818",
		"webhook-signature": signWebhook(secret, "wh_poster_empty", "1790724818", missing),
	})
	if response.Code != http.StatusOK || !bytes.Contains(response.Body.Bytes(), []byte(`"unmatched"`)) {
		t.Fatalf("missing amount: %d %s", response.Code, response.Body)
	}
	if items, _ := repo.ListByVendor("vendor-1"); len(items) != 0 {
		t.Fatalf("missing amount created a charge: %+v", items)
	}

	payload := []byte(`{"type":"codi.qr.payment_received","codiQrId":"01POSTER","amount":12.5}`)
	headers := map[string]string{
		"webhook-id": "wh_poster", "webhook-timestamp": "1790724818",
		"webhook-signature": signWebhook(secret, "wh_poster", "1790724818", payload),
	}
	response = postWebhook(handler, payload, headers)
	if response.Code != http.StatusOK || !bytes.Contains(response.Body.Bytes(), []byte(`"settled"`)) {
		t.Fatalf("poster: %d %s", response.Code, response.Body)
	}
	items, err := repo.ListByVendor("vendor-1")
	if err != nil || len(items) != 1 || items[0].Status != definitions.ChargePaid || items[0].AmountCents != 1250 ||
		items[0].PaidCents != 1250 || items[0].ClientName != "Cliente general" || items[0].Concept != "Mostrador" {
		t.Fatalf("poster charge: %+v err=%v", items, err)
	}
	events, err := repo.EventsByPayment(items[0].ID)
	if err != nil || len(events) != 2 {
		t.Fatalf("poster events: %+v err=%v", events, err)
	}
	response = postWebhook(handler, payload, headers)
	if response.Code != http.StatusOK || !bytes.Contains(response.Body.Bytes(), []byte(`"duplicate"`)) {
		t.Fatalf("replay: %d %s", response.Code, response.Body)
	}
	if again, _ := repo.ListByVendor("vendor-1"); len(again) != 1 {
		t.Fatalf("replay created another charge: %+v", again)
	}
}

func TestWebhookToleratesNonStringMetadataNumericIDsAndNestedData(t *testing.T) {
	secret := "whsec_" + base64.StdEncoding.EncodeToString([]byte("test-pey-secret-key"))

	cases := []struct {
		name    string
		peyID   string
		payID   string
		payload string
	}{
		{
			name:    "metadata as json string and numeric status",
			peyID:   "01QR_META_STR",
			payID:   "pay-meta-str",
			payload: `{"type":"codi.qr.payment_received","codiQrId":"01QR_META_STR","status":1,"amount":10.5,"metadata":"{\"paymentId\":\"pay-meta-str\"}"}`,
		},
		{
			name:    "metadata with mixed non-string values",
			peyID:   "01QR_META_MIX",
			payID:   "pay-meta-mix",
			payload: `{"type":"codi.qr.payment_received","codiQrId":"01QR_META_MIX","amount":1,"metadata":{"paymentId":"pay-meta-mix","attempt":2,"verified":true,"nested":{"a":1}}}`,
		},
		{
			name:    "nested data object",
			peyID:   "01QR_NESTED",
			payID:   "pay-nested",
			payload: `{"type":"codi.qr.payment_received","data":{"codiQrId":"01QR_NESTED","amount":5,"metadata":{"paymentId":"pay-nested"}}}`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := infrastructure.NewMemoryRepository()
			attempt := domain.NewAttempt(tc.payID, definitions.MethodCodiQR, "bank-1", webhookNow())
			if _, err := repo.Create(domain.Payment{
				ID: tc.payID, VendorID: "vendor-1", ClientName: "Luis López", Concept: "Prueba",
				AmountCents: 100, Status: definitions.ChargePending, Version: definitions.FirstVersion,
				Attempt: domain.AttachResult(attempt, domain.Result{PeyID: tc.peyID, QR: "QR"}),
			}); err != nil {
				t.Fatal(err)
			}
			handler := PeyWebhook(repo, domain.WebhookPolicy{Secret: secret, Required: true}, webhookNow)
			body := []byte(tc.payload)
			res := postWebhook(handler, body, map[string]string{
				"webhook-id":        "wh_" + tc.payID,
				"webhook-timestamp": "1790724818",
				"webhook-signature": signWebhook(secret, "wh_"+tc.payID, "1790724818", body),
			})
			if res.Code != http.StatusOK || !bytes.Contains(res.Body.Bytes(), []byte(`"settled"`)) {
				t.Fatalf("expected 200 settled, got %d %s", res.Code, res.Body.String())
			}
			items, err := repo.ListByVendor("vendor-1")
			if err != nil || len(items) != 1 || items[0].Status != definitions.ChargePaid {
				t.Fatalf("expected paid charge, got %+v err=%v", items, err)
			}
		})
	}
}
