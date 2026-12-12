package domain

import (
	"contractors-platform/backend/internal/modules/payments/definitions"
	"errors"
	"net/url"
	"strings"
	"testing"
	"time"
)

// activeQR es un cobro pendiente cuyo QR se emitió en testNow (vence a los 360 s).
func activeQR() Payment {
	payment := readyPayment(definitions.MethodCodiQR)
	payment.Attempt = AttachResult(payment.Attempt, Result{PeyID: "pey-qr", QR: "QRDATA"})
	payment.Attempt.ID = "att-1"
	return payment
}

func afterExpiry() time.Time { return testNow.Add(7 * time.Minute) }

func TestCancelOnlyPendingAndChecksVersion(t *testing.T) {
	payment := activeQR()
	if _, err := Cancel(payment, 99, testNow); !errors.Is(err, ErrVersionConflict) {
		t.Fatalf("stale version: %v", err)
	}
	change, err := Cancel(payment, 1, testNow)
	if err != nil || change.Payment.Status != definitions.ChargeCancelled || change.Payment.Version != 2 ||
		change.Payment.CancelledAt == "" || change.ExpectedVersion != 1 || change.Event.Type != definitions.EventChargeCancelled {
		t.Fatalf("cancel: %v %+v", err, change)
	}
	if _, err := Cancel(change.Payment, 2, testNow); !errors.Is(err, ErrNotCancellable) {
		t.Fatalf("cancel twice: %v", err)
	}
}

func TestPayManuallyRules(t *testing.T) {
	payment := activeQR()
	if _, _, err := PayManually(payment, ManualPayment{Version: 1, Method: definitions.PaidCash}, testNow.Add(time.Minute)); !errors.Is(err, ErrPaymentInProgress) {
		t.Fatalf("active CoDi must block a manual payment: %v", err)
	}
	if _, fieldErrors, _ := PayManually(payment, ManualPayment{Version: 1, Method: "codi"}, afterExpiry()); fieldErrors[definitions.FieldMethod] == "" {
		t.Fatalf("codi is not a manual method: %v", fieldErrors)
	}
	future := afterExpiry().Add(time.Hour).Format(time.RFC3339)
	if _, fieldErrors, _ := PayManually(payment, ManualPayment{Version: 1, Method: definitions.PaidCash, PaidAt: future}, afterExpiry()); fieldErrors[definitions.FieldPaidAt] == "" {
		t.Fatalf("future paidAt accepted: %v", fieldErrors)
	}
	earlier := testNow.Add(-24 * time.Hour).Format(time.RFC3339)
	change, fieldErrors, err := PayManually(payment, ManualPayment{Version: 1, Method: definitions.PaidTransfer, PaidAt: earlier}, afterExpiry())
	if err != nil || len(fieldErrors) > 0 || change.Payment.Status != definitions.ChargePaid || change.Payment.PaidMethod != definitions.PaidTransfer ||
		!strings.HasPrefix(change.Payment.PaidAt, "2026-11-13T12:00:00") || change.Payment.Attempt.Status != definitions.AttemptSuperseded ||
		change.Event.Type != definitions.EventPaymentReceived || change.Event.Method != definitions.PaidTransfer {
		t.Fatalf("manual: %v %v %+v", err, fieldErrors, change)
	}
	if _, _, err := PayManually(change.Payment, ManualPayment{Version: 2, Method: definitions.PaidCash}, afterExpiry()); !errors.Is(err, ErrNotPayable) {
		t.Fatalf("pay twice: %v", err)
	}
}

func TestPartialManualPaymentKeepsTheChargePending(t *testing.T) {
	payment := readyPayment(definitions.MethodPaymentLink)
	payment.AmountCents = 10_000
	half := int64(4_000)
	note := "Abono en efectivo"
	change, fieldErrors, err := PayManually(payment, ManualPayment{Version: 1, Method: definitions.PaidCash, AmountCents: &half, Note: &note}, testNow)
	if err != nil || len(fieldErrors) > 0 || change.Payment.Status != definitions.ChargePending || change.Payment.PaidCents != half ||
		change.Payment.PaidAt != "" || change.Payment.Note != note || change.Event.AmountCents != half {
		t.Fatalf("partial: %v %v %+v", err, fieldErrors, change)
	}
	rest, fieldErrors, err := PayManually(change.Payment, ManualPayment{Version: 2, Method: definitions.PaidTransfer}, testNow.Add(time.Hour))
	if err != nil || len(fieldErrors) > 0 || rest.Payment.Status != definitions.ChargePaid || rest.Payment.PaidCents != payment.AmountCents ||
		rest.Event.AmountCents != payment.AmountCents-half || rest.Payment.Note != note {
		t.Fatalf("remainder: %v %v %+v", err, fieldErrors, rest)
	}
	over := int64(9_000)
	if _, fieldErrors, err := PayManually(change.Payment, ManualPayment{Version: 2, Method: definitions.PaidCash, AmountCents: &over}, testNow); err != nil || fieldErrors[definitions.FieldAmount] == "" {
		t.Fatalf("over remainder: %v %v", err, fieldErrors)
	}
}

func TestNoteAndTagsStayEditableAfterPayment(t *testing.T) {
	payment := readyPayment(definitions.MethodPaymentLink)
	paid, _, err := PayManually(payment, ManualPayment{Version: 1, Method: definitions.PaidCash}, testNow)
	if err != nil {
		t.Fatal(err)
	}
	note := "Recibí el efectivo"
	tags := []string{" Obra ", "obra", "Mensualidad"}
	change, fieldErrors, err := ApplyEdit(paid.Payment, Edit{Version: 2, Note: &note, Tags: &tags}, testNow)
	if err != nil || len(fieldErrors) > 0 || change.Payment.Note != note || len(change.Payment.Tags) != 2 || change.Payment.Tags[0] != "obra" {
		t.Fatalf("note on paid charge: %v %v %+v", err, fieldErrors, change.Payment)
	}
	concept := "Otro"
	if _, _, err := ApplyEdit(paid.Payment, Edit{Version: 2, Concept: &concept}, testNow); !errors.Is(err, ErrNotEditable) {
		t.Fatalf("concept on a paid charge: %v", err)
	}
}

func TestApplyEditRules(t *testing.T) {
	payment := activeQR()
	concept, amount := "Mensualidad diciembre", int64(20000)
	change, fieldErrors, err := ApplyEdit(payment, Edit{Version: 1, Concept: &concept}, testNow.Add(time.Minute))
	if err != nil || len(fieldErrors) > 0 || change.Payment.Concept != concept || change.Payment.Attempt.Status != definitions.AttemptActive ||
		len(change.Event.Fields) != 1 || change.Event.Fields[0] != definitions.FieldConcept {
		t.Fatalf("concept edit with an active QR: %v %v %+v", err, fieldErrors, change)
	}
	if _, _, err := ApplyEdit(payment, Edit{Version: 1, AmountCents: &amount}, testNow.Add(time.Minute)); !errors.Is(err, ErrPaymentInProgress) {
		t.Fatalf("amount edit during an active CoDi: %v", err)
	}
	change, _, err = ApplyEdit(payment, Edit{Version: 1, AmountCents: &amount}, afterExpiry())
	if err != nil || change.Payment.AmountCents != amount || change.Payment.Attempt.Status != definitions.AttemptSuperseded || change.Event.AmountCents != amount {
		t.Fatalf("amount edit after expiry: %v %+v", err, change)
	}
	cleared := ""
	if change, _, err := ApplyEdit(payment, Edit{Version: 1, DueDate: &cleared}, testNow); err != nil || change.Payment.DueDate != "" {
		t.Fatalf("clearing the due date: %v %+v", err, change)
	}
	zero := int64(0)
	if _, fieldErrors, _ := ApplyEdit(payment, Edit{Version: 1, AmountCents: &zero}, afterExpiry()); fieldErrors[definitions.FieldAmount] == "" {
		t.Fatalf("zero amount accepted: %v", fieldErrors)
	}
	if _, fieldErrors, _ := ApplyEdit(payment, Edit{Version: 1}, testNow); fieldErrors[definitions.FieldVersion] != definitions.MessageNothingToEdit {
		t.Fatalf("empty edit: %v", fieldErrors)
	}
	payment.Status = definitions.ChargePaid
	if _, _, err := ApplyEdit(payment, Edit{Version: 1, Concept: &concept}, testNow); !errors.Is(err, ErrNotEditable) {
		t.Fatalf("editing a paid charge: %v", err)
	}
}

func TestRemindBuildsTheWhatsAppMessageAndHonorsTheCooldown(t *testing.T) {
	payment := readyPayment(definitions.MethodPaymentLink)
	payment.Attempt = AttachResult(payment.Attempt, Result{PeyID: "pey-link", LinkURL: "https://pay.example/abc"})
	payment.AmountCents = 123456
	change, reminder, fieldErrors, err := Remind(payment, testNow)
	if err != nil || len(fieldErrors) > 0 {
		t.Fatalf("remind: %v %v", err, fieldErrors)
	}
	if !strings.Contains(reminder.Message, "Luis") || !strings.Contains(reminder.Message, "$1,234.56") || !strings.Contains(reminder.Message, "https://pay.example/abc") {
		t.Fatalf("message: %q", reminder.Message)
	}
	parsed, _ := url.Parse(reminder.WhatsAppURL)
	if !strings.HasPrefix(reminder.WhatsAppURL, "https://wa.me/525551234567?text=") || parsed.Query().Get("text") != reminder.Message {
		t.Fatalf("whatsapp url: %s", reminder.WhatsAppURL)
	}
	if change.Payment.ReminderCount != 1 || change.Payment.LastReminderAt == "" || change.Event.Type != definitions.EventReminderSent {
		t.Fatalf("change: %+v", change)
	}
	var tooSoon ReminderTooSoon
	if _, _, _, err := Remind(change.Payment, testNow.Add(23*time.Hour)); !errors.As(err, &tooSoon) || tooSoon.RetryAfter != time.Hour {
		t.Fatalf("cooldown: %v %+v", err, tooSoon)
	}
	if _, _, _, err := Remind(change.Payment, testNow.Add(24*time.Hour)); err != nil {
		t.Fatalf("after cooldown: %v", err)
	}
	noPhone := payment
	noPhone.ClientPhone = ""
	if _, _, fieldErrors, _ := Remind(noPhone, testNow); fieldErrors[definitions.FieldClientPhone] == "" {
		t.Fatalf("no phone: %v", fieldErrors)
	}
	qr := activeQR()
	if _, reminder, _, _ := Remind(qr, testNow); strings.Contains(reminder.Message, "http") {
		t.Fatalf("a QR reminder has no link: %q", reminder.Message)
	}
	qr.Status = definitions.ChargePaid
	if _, _, _, err := Remind(qr, testNow); !errors.Is(err, ErrNotRemindable) {
		t.Fatalf("remind a paid charge: %v", err)
	}
}

func TestNextAttemptWaitsForTheCurrentCoDiToExpire(t *testing.T) {
	payment := activeQR()
	fresh := AttachResult(NewAttempt(payment.ID, definitions.MethodCodiQR, "bank-vendor-1", afterExpiry()), Result{PeyID: "pey-qr-2", QR: "QR2"})
	if _, err := NextAttempt(payment, fresh, testNow.Add(time.Minute)); !errors.Is(err, ErrPaymentInProgress) {
		t.Fatalf("active QR: %v", err)
	}
	change, err := NextAttempt(payment, fresh, afterExpiry())
	if err != nil || !change.NewAttempt || change.Payment.Attempt.PeyID != "pey-qr-2" || change.Payment.Version != 2 || change.Payment.AmountCents != payment.AmountCents {
		t.Fatalf("next attempt: %v %+v", err, change)
	}
}

func TestFormatMXNAndCodes(t *testing.T) {
	for cents, want := range map[int64]string{0: "$0.00", 5: "$0.05", 100000: "$1,000.00", 123456789: "$1,234,567.89"} {
		if got := FormatMXN(cents); got != want {
			t.Fatalf("%d: %s", cents, got)
		}
	}
	if CodeOf(ErrVersionConflict) != definitions.CodeVersionConflict || CodeOf(ReminderTooSoon{}) != definitions.CodeReminderTooSoon || CodeOf(errors.New("x")) != "" {
		t.Fatal("codes")
	}
}
