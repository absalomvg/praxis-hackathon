package infrastructure

import (
	"contractors-platform/backend/internal/modules/payments/definitions"
	"contractors-platform/backend/internal/modules/payments/domain"
	"contractors-platform/backend/internal/platform/database"
	"path/filepath"
	"testing"
	"time"
)

func TestEveryChangeWritesItsEventAndPagesNewestFirst(t *testing.T) {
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
			for i, id := range []string{"pay-a", "pay-b", "pay-c"} {
				charge := pendingCharge(id, "vendor-1", definitions.MethodCodiQR, "pey-"+id)
				charge.CreatedAt = fixtureNow.Add(time.Duration(i) * time.Minute).Format(time.RFC3339Nano)
				if _, err := repository.Create(charge); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := repository.Create(pendingCharge("pay-other", "vendor-2", definitions.MethodCodiQR, "pey-other")); err != nil {
				t.Fatal(err)
			}
			paidAt := fixtureNow.Add(10 * time.Minute).Format(time.RFC3339Nano)
			for i := 0; i < 2; i++ { // settling twice writes one event
				if _, _, err := repository.SettleByReference("pey-pay-a", "", paidAt); err != nil {
					t.Fatal(err)
				}
			}

			history, err := repository.EventsByPayment("pay-a")
			if err != nil || len(history) != 2 ||
				history[0].Type != definitions.EventPaymentReceived || history[0].Method != definitions.PaidCodi || history[0].At != paidAt ||
				history[1].Type != definitions.EventChargeCreated || history[1].Method != definitions.MethodCodiQR || history[1].AmountCents != 15000 {
				t.Fatalf("history: %v %+v", err, history)
			}

			first, err := repository.EventsByVendor("vendor-1", domain.EventCursor{}, 2)
			if err != nil || len(first) != 2 || first[0].PaymentID != "pay-a" || first[0].Type != definitions.EventPaymentReceived || first[1].PaymentID != "pay-c" {
				t.Fatalf("page 1: %v %+v", err, first)
			}
			last := first[len(first)-1]
			second, err := repository.EventsByVendor("vendor-1", domain.EventCursor{At: last.At, ID: last.ID}, 10)
			if err != nil || len(second) != 2 || second[0].PaymentID != "pay-b" || second[1].PaymentID != "pay-a" || second[1].Type != definitions.EventChargeCreated {
				t.Fatalf("page 2: %v %+v", err, second)
			}
			for _, event := range append(first, second...) {
				if event.VendorID != "vendor-1" || event.ID == "" {
					t.Fatalf("foreign or unnamed event: %+v", event)
				}
			}
		})
	}
}
