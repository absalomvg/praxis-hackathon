package application

import (
	"contractors-platform/backend/internal/modules/payments/definitions"
	"contractors-platform/backend/internal/modules/payments/domain"
	"contractors-platform/backend/internal/modules/payments/infrastructure"
	"errors"
	"testing"
	"time"
)

func TestCancelThenLatePeyPaymentStillSettles(t *testing.T) {
	repository := infrastructure.NewMemoryRepository()
	if _, err := repository.Create(pendingQR("pay-1", "vendor-1", "client-1", "pey-1", fixedNow())); err != nil {
		t.Fatal(err)
	}
	actions := NewChargeActions(repository, func() time.Time { return fixedNow().Add(time.Minute) })
	if _, err := actions.Cancel("vendor-2", "pay-1", domain.VersionRequest{Version: 1}); !errors.Is(err, domain.ErrPaymentNotFound) {
		t.Fatalf("another vendor: %v", err)
	}
	cancelled, err := actions.Cancel("vendor-1", "pay-1", domain.VersionRequest{Version: 1})
	if err != nil || cancelled.Status != definitions.ChargeCancelled || cancelled.CancelledAt == "" || cancelled.Version != 2 {
		t.Fatalf("cancel: %v %+v", err, cancelled)
	}
	if _, err := actions.Cancel("vendor-1", "pay-1", domain.VersionRequest{Version: 1}); !errors.Is(err, domain.ErrVersionConflict) {
		t.Fatalf("stale cancel: %v", err)
	}

	late := fixedNow().Add(2 * time.Minute).Format(time.RFC3339Nano)
	settled, found, err := repository.SettleByReference("pey-1", "", late)
	if err != nil || !found || settled.Status != definitions.ChargePaid || settled.PaidMethod != definitions.PaidCodi || settled.CancelledAt == "" {
		t.Fatalf("late payment must settle a cancelled charge: %v %+v", err, settled)
	}
	history, _ := repository.EventsByPayment("pay-1")
	if len(history) != 3 || history[0].Type != definitions.EventPaymentReceived || history[1].Type != definitions.EventChargeCancelled {
		t.Fatalf("history: %+v", history)
	}
}

func TestManualPaymentAndEditThroughTheUseCases(t *testing.T) {
	repository := infrastructure.NewMemoryRepository()
	if _, err := repository.Create(pendingQR("pay-1", "vendor-1", "client-1", "pey-1", fixedNow())); err != nil {
		t.Fatal(err)
	}
	later := func() time.Time { return fixedNow().Add(10 * time.Minute) }
	actions := NewChargeActions(repository, later)
	concept := "Instalación eléctrica"
	edited, fieldErrors, err := actions.Edit("vendor-1", "pay-1", domain.Edit{Version: 1, Concept: &concept})
	if err != nil || len(fieldErrors) > 0 || edited.Concept != concept || edited.Version != 2 {
		t.Fatalf("edit: %v %v %+v", err, fieldErrors, edited)
	}
	paid, fieldErrors, err := actions.PayManually("vendor-1", "pay-1", domain.ManualPayment{Version: 2, Method: definitions.PaidCash})
	if err != nil || len(fieldErrors) > 0 || paid.Status != definitions.ChargePaid || paid.PaidMethod != definitions.PaidCash || paid.Attempt.Status != definitions.AttemptSuperseded {
		t.Fatalf("manual: %v %v %+v", err, fieldErrors, paid)
	}
	if _, _, err := actions.PayManually("vendor-1", "pay-1", domain.ManualPayment{Version: 3, Method: definitions.PaidCash}); !errors.Is(err, domain.ErrNotPayable) {
		t.Fatalf("pay twice: %v", err)
	}
}
