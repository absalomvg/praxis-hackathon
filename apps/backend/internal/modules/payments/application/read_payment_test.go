package application

import (
	"contractors-platform/backend/internal/modules/payments/domain"
	"contractors-platform/backend/internal/modules/payments/infrastructure"
	"testing"
)

func TestReadPaymentIsScopedToItsVendor(t *testing.T) {
	ledger := infrastructure.NewMemoryRepository()
	if _, err := ledger.Save(domain.Payment{
		ID: "pay-1", VendorID: "vendor-1", BankAccountID: "bank-1", ClientID: "client-1",
		ClientName: "Luis", Concept: "Mensualidad", AmountCents: 100,
		Method: "CODI_QR", Status: "PENDING_PAYMENT", PeyID: "pey-1", CodiQRString: "QR",
	}); err != nil {
		t.Fatal(err)
	}
	read := NewReadPayment(ledger)

	view, found, err := read.Find("vendor-1", "pay-1")
	if err != nil || !found || view.ID != "pay-1" || view.ClientID != "client-1" {
		t.Fatalf("own: found=%v err=%v %+v", found, err, view)
	}
	for _, c := range []struct{ vendor, payment string }{{"vendor-2", "pay-1"}, {"vendor-1", "missing"}, {"", "pay-1"}, {"vendor-1", ""}} {
		if _, found, err := read.Find(c.vendor, c.payment); err != nil || found {
			t.Fatalf("%+v: found=%v err=%v", c, found, err)
		}
	}
	if _, found, err := NewReadPayment(nil).Find("vendor-1", "pay-1"); err != nil || found {
		t.Fatalf("nil ledger: found=%v err=%v", found, err)
	}
}
