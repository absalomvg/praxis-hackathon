package application

import (
	"contractors-platform/backend/internal/modules/payments/infrastructure"
	"testing"
	"time"
)

func TestReadPaymentIsScopedToItsVendor(t *testing.T) {
	ledger := infrastructure.NewMemoryRepository()
	if _, err := ledger.Create(pendingQR("pay-1", "vendor-1", "client-1", "pey-1", fixedNow())); err != nil {
		t.Fatal(err)
	}
	read := NewReadPayment(ledger, fixedNow)

	view, found, err := read.Find("vendor-1", "pay-1")
	if err != nil || !found || view.ID != "pay-1" || view.ClientID != "client-1" {
		t.Fatalf("own: found=%v err=%v %+v", found, err, view)
	}
	for _, c := range []struct{ vendor, payment string }{{"vendor-2", "pay-1"}, {"vendor-1", "missing"}, {"", "pay-1"}, {"vendor-1", ""}} {
		if _, found, err := read.Find(c.vendor, c.payment); err != nil || found {
			t.Fatalf("%+v: found=%v err=%v", c, found, err)
		}
	}
	if _, found, err := NewReadPayment(nil, fixedNow).Find("vendor-1", "pay-1"); err != nil || found {
		t.Fatalf("nil ledger: found=%v err=%v", found, err)
	}
}

func TestReadPaymentListsNewestFirstWithTheirAttempt(t *testing.T) {
	ledger := infrastructure.NewMemoryRepository()
	for _, id := range []string{"pay-1", "pay-2"} {
		if _, err := ledger.Create(pendingQR(id, "vendor-1", "client-1", "pey-"+id, fixedNow())); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := ledger.Create(pendingQR("pay-3", "vendor-2", "client-2", "pey-3", fixedNow())); err != nil {
		t.Fatal(err)
	}
	views, err := NewReadPayment(ledger, fixedNow).ListByVendor("vendor-1")
	if err != nil || len(views) != 2 || views[0].ID != "pay-2" || views[1].ID != "pay-1" {
		t.Fatalf("list: %v %+v", err, views)
	}
	if views[0].Attempt == nil || views[0].Attempt.Status != "active" || views[0].CodiQRString != "QR" || views[0].Status != "PENDING_PAYMENT" {
		t.Fatalf("view: %+v", views[0])
	}
	later := func() time.Time { return fixedNow().Add(10 * time.Minute) }
	expired, _ := NewReadPayment(ledger, later).ListByVendor("vendor-1")
	if expired[0].Attempt.Status != "expired" || expired[0].CodiQRString != "" || expired[0].Status != "PENDING_PAYMENT" {
		t.Fatalf("an expired QR keeps the charge pending and hides the QR: %+v", expired[0])
	}
}
