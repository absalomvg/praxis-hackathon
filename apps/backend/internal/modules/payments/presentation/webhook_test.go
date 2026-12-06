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
)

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
	handler := PeyWebhook(repo, secret)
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
