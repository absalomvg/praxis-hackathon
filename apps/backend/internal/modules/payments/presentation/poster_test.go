package presentation

import (
	"bytes"
	"context"
	"contractors-platform/backend/internal/modules/payments/application"
	"contractors-platform/backend/internal/modules/payments/definitions"
	"contractors-platform/backend/internal/modules/payments/domain"
	"contractors-platform/backend/internal/modules/payments/infrastructure"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

type stubPosterVendors struct {
	account domain.Account
	found   bool
}

func (s stubPosterVendors) Account(string) (domain.Account, bool, error) {
	return s.account, s.found, nil
}

type stubPosterCollector struct {
	path string
	body []byte
	resp []byte
}

func (s *stubPosterCollector) Collect(_ context.Context, path string, body []byte) ([]byte, error) {
	s.path = path
	s.body = append([]byte(nil), body...)
	return s.resp, nil
}

func TestPosterQRCreatesOpenAmountNonExpiringCodiQR(t *testing.T) {
	collector := &stubPosterCollector{
		resp: []byte(`{"id":"01POSTERQR","qrString":"{\"TYP\":19}","qrImage":"data:image/png;base64,AAA"}`),
	}
	repository := infrastructure.NewMemoryRepository()
	handler := PosterQR(application.NewCreatePosterQR(
		stubPosterVendors{account: domain.Account{BankAccountID: "01BANK", CodiStatus: definitions.CodiActive}, found: true},
		collector,
		repository,
	))

	req := httptest.NewRequest(http.MethodPost, "/api/payments/poster-qr", bytes.NewBufferString(`{"vendorId":"v1","concept":"Servicios García"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d %s", rec.Code, rec.Body.String())
	}
	if collector.path != "/codi/qr" {
		t.Fatalf("expected /codi/qr, got %q", collector.path)
	}
	var sent map[string]any
	if err := json.Unmarshal(collector.body, &sent); err != nil {
		t.Fatal(err)
	}
	if sent["amount"] != float64(0) || sent["expiration"] != float64(0) || sent["bankAccountId"] != "01BANK" {
		t.Fatalf("unexpected Pey payload: %s", collector.body)
	}
	poster, found, err := repository.FindPoster("01POSTERQR")
	if err != nil || !found || poster.VendorID != "v1" || poster.QRString == "" || poster.BankAccountID != "01BANK" {
		t.Fatalf("poster stored: found=%v err=%v %+v", found, err, poster)
	}
}

func TestPosterQRRejectsInactiveBankAccount(t *testing.T) {
	collector := &stubPosterCollector{}
	handler := PosterQR(application.NewCreatePosterQR(
		stubPosterVendors{account: domain.Account{BankAccountID: "01BANK", CodiStatus: "PENDING"}, found: true},
		collector,
		infrastructure.NewMemoryRepository(),
	))

	req := httptest.NewRequest(http.MethodPost, "/api/payments/poster-qr", bytes.NewBufferString(`{"vendorId":"v1"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 for pending bank, got %d %s", rec.Code, rec.Body.String())
	}
}
