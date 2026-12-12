package presentation

import (
	"bytes"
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
	saved, err := repo.Save(domain.Payment{
		ID: "pay-200", VendorID: "vendor-1", BankAccountID: "bank-1", ClientName: "Luis López",
		Concept: "Revisión eléctrica", AmountCents: 50000, Method: definitions.MethodCodiQR,
		Status: definitions.StatusPending, PeyID: "01HXYZQR200", CodiQRString: "QRDATA",
	})
	if err != nil {
		t.Fatalf("save: %v", err)
	}
	return saved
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
	saved, err := repo.Save(domain.Payment{
		ID:            "pay-100",
		VendorID:      "vendor-1",
		BankAccountID: "bank-1",
		ClientName:    "Luis López",
		Concept:       "Revisión eléctrica",
		AmountCents:   50000,
		Method:        definitions.MethodCodiQR,
		Status:        definitions.StatusPending,
		PeyID:         "01HXYZQR123",
		CodiQRString:  "QRDATA",
	})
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
	if err != nil || len(items) != 1 || items[0].Status != "SETTLED" || items[0].SettledAt == "" {
		t.Fatalf("expected settled payment, got %+v err=%v", items, err)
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
	if items, _ := repo.ListByVendor(saved.VendorID); items[0].Status != definitions.StatusPending {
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
	if items, _ := repo.ListByVendor(saved.VendorID); items[0].Status != definitions.StatusPending {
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
	if items, _ := repo.ListByVendor(saved.VendorID); items[0].Status != "SETTLED" {
		t.Fatalf("local unsigned webhook should settle: %+v", items[0])
	}
}
