package infrastructure

import (
	"contractors-platform/backend/internal/modules/payments/domain"
	"contractors-platform/backend/internal/platform/database"
	"path/filepath"
	"testing"
)

func TestDeleteByVendorRemovesOnlyThatVendorsCharges(t *testing.T) {
	db, err := database.OpenSQLite(filepath.Join(t.TempDir(), "payments.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	sqlite, err := NewSQLiteRepository(db)
	if err != nil {
		t.Fatal(err)
	}
	for name, repository := range map[string]domain.Repository{"memory": NewMemoryRepository(), "sqlite": sqlite} {
		t.Run(name, func(t *testing.T) {
			for _, id := range []string{"pay-a", "pay-b"} {
				if _, err := repository.Create(pendingCharge(id, "vendor-1", "CODI_QR", "pey-"+id)); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := repository.Create(pendingCharge("pay-other", "vendor-2", "CODI_QR", "pey-other")); err != nil {
				t.Fatal(err)
			}
			if err := repository.SavePoster(domain.Poster{
				VendorID: "vendor-1", PeyID: "poster-1", Concept: "Mostrador", QRString: "QR1", BankAccountID: "bank-1",
			}); err != nil {
				t.Fatal(err)
			}
			if err := repository.SavePoster(domain.Poster{
				VendorID: "vendor-2", PeyID: "poster-2", Concept: "Caja", QRString: "QR2", BankAccountID: "bank-2",
			}); err != nil {
				t.Fatal(err)
			}
			if already, err := repository.RecordWebhook("hook-1"); err != nil || already {
				t.Fatalf("record webhook: already=%v err=%v", already, err)
			}
			if err := repository.DeleteByVendor(""); err != nil {
				t.Fatal(err)
			}
			if charges, err := repository.ListByVendor("vendor-1"); err != nil || len(charges) != 2 {
				t.Fatalf("empty id deleted charges: %v %+v", err, charges)
			}
			if err := repository.DeleteByVendor("vendor-1"); err != nil {
				t.Fatal(err)
			}
			if charges, err := repository.ListByVendor("vendor-1"); err != nil || len(charges) != 0 {
				t.Fatalf("vendor-1 charges: %v %+v", err, charges)
			}
			if events, err := repository.EventsByVendor("vendor-1", domain.EventCursor{}, 20); err != nil || len(events) != 0 {
				t.Fatalf("vendor-1 events: %v %+v", err, events)
			}
			if history, err := repository.EventsByPayment("pay-a"); err != nil || len(history) != 0 {
				t.Fatalf("pay-a history: %v %+v", err, history)
			}
			if _, found, err := repository.Find("pay-a"); err != nil || found {
				t.Fatalf("pay-a still found: found=%v err=%v", found, err)
			}
			if _, found, err := repository.FindPoster("poster-1"); err != nil || found {
				t.Fatalf("vendor-1 poster still found: found=%v err=%v", found, err)
			}
			if poster, found, err := repository.FindPoster("poster-2"); err != nil || !found || poster.VendorID != "vendor-2" {
				t.Fatalf("vendor-2 poster: found=%v err=%v %+v", found, err, poster)
			}
			if charges, err := repository.ListByVendor("vendor-2"); err != nil || len(charges) != 1 || charges[0].ID != "pay-other" {
				t.Fatalf("vendor-2 charges: %v %+v", err, charges)
			}
			if events, err := repository.EventsByVendor("vendor-2", domain.EventCursor{}, 20); err != nil || len(events) != 1 {
				t.Fatalf("vendor-2 events: %v %+v", err, events)
			}
			if already, err := repository.RecordWebhook("hook-1"); err != nil || !already {
				t.Fatalf("webhook idempotency must survive account deletion: already=%v err=%v", already, err)
			}
			if err := repository.DeleteByVendor("missing"); err != nil {
				t.Fatal(err)
			}
		})
	}
}
