package infrastructure

import (
	"contractors-platform/backend/internal/modules/payments/definitions"
	"contractors-platform/backend/internal/modules/payments/domain"
	"contractors-platform/backend/internal/platform/database"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func TestApplyGuardsVersionsAndReplacesAttempts(t *testing.T) {
	db, err := database.OpenSQLite(filepath.Join(t.TempDir(), "payments.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	sqlite, err := NewSQLiteRepository(db)
	if err != nil {
		t.Fatal(err)
	}
	later := fixtureNow.Add(10 * time.Minute)
	for name, repository := range map[string]domain.Repository{"memory": NewMemoryRepository(), "sqlite": sqlite} {
		t.Run(name, func(t *testing.T) {
			created, err := repository.Create(pendingCharge("pay-1", "vendor-1", definitions.MethodCodiQR, "pey-1"))
			if err != nil {
				t.Fatal(err)
			}

			amount := int64(20000)
			edit, _, err := domain.ApplyEdit(created, domain.Edit{Version: 1, AmountCents: &amount}, later)
			if err != nil {
				t.Fatal(err)
			}
			edited, err := repository.Apply(edit)
			if err != nil || edited.Version != 2 || edited.AmountCents != amount || edited.Attempt.Status != definitions.AttemptSuperseded || edited.Attempt.PeyID != "pey-1" {
				t.Fatalf("edit: %v %+v", err, edited)
			}
			if _, err := repository.Apply(edit); !errors.Is(err, domain.ErrVersionConflict) {
				t.Fatalf("replaying a stale change must conflict: %v", err)
			}

			fresh := domain.AttachResult(domain.NewAttempt("pay-1", definitions.MethodCodiQR, "bank-vendor-1", later), domain.Result{PeyID: "pey-2", QR: "QR2"})
			next, err := domain.NextAttempt(edited, fresh, later)
			if err != nil {
				t.Fatal(err)
			}
			replaced, err := repository.Apply(next)
			if err != nil || replaced.Version != 3 || replaced.Attempt.PeyID != "pey-2" || replaced.Attempt.Status != definitions.AttemptActive || replaced.Attempt.ID == "" {
				t.Fatalf("new attempt: %v %+v", err, replaced)
			}

			settled, found, err := repository.SettleByReference("pey-2", "", later.Format(time.RFC3339Nano))
			if err != nil || !found || settled.Status != definitions.ChargePaid || settled.AmountCents != amount || settled.Version != 4 {
				t.Fatalf("settling the new attempt: %v %+v", err, settled)
			}

			history, err := repository.EventsByPayment("pay-1")
			if err != nil || len(history) != 4 {
				t.Fatalf("history: %v %+v", err, history)
			}
			kinds := map[string]int{}
			for _, event := range history {
				kinds[event.Type]++
			}
			if kinds[definitions.EventChargeCreated] != 1 || kinds[definitions.EventChargeUpdated] != 2 || kinds[definitions.EventPaymentReceived] != 1 {
				t.Fatalf("event kinds: %v", kinds)
			}

			missing := edit
			missing.Payment.ID, missing.Event.PaymentID = "nope", "nope"
			if _, err := repository.Apply(missing); !errors.Is(err, domain.ErrPaymentNotFound) {
				t.Fatalf("unknown charge: %v", err)
			}
		})
	}
}
