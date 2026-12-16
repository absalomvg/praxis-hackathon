package infrastructure

import (
	"contractors-platform/backend/internal/modules/payments/definitions"
	"contractors-platform/backend/internal/modules/payments/domain"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"sort"
	"strings"
	"time"
)

var errRejected = errors.New("el cobro no cumple el contrato")

func newID() (string, error) {
	var bytes [16]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes[:]), nil
}

// prepareCreate valida el cobro y su primer intento con las reglas del dominio y completa
// lo que el almacén asigna (id del intento y fechas). Lo usan ambos repositorios.
func prepareCreate(payment domain.Payment) (domain.Payment, error) {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if payment.CreatedAt == "" {
		payment.CreatedAt = now
	}
	if payment.UpdatedAt == "" {
		payment.UpdatedAt = payment.CreatedAt
	}
	if payment.Attempt.ID == "" {
		id, err := newID()
		if err != nil {
			return domain.Payment{}, err
		}
		payment.Attempt.ID = id
	}
	payment.Attempt.PaymentID = payment.ID
	if payment.Attempt.CreatedAt == "" {
		payment.Attempt.CreatedAt = payment.CreatedAt
	}
	if payment.ID == "" || len(domain.Allow(payment)) > 0 || !domain.AllowAttempt(payment.Attempt) {
		return domain.Payment{}, errRejected
	}
	return payment, nil
}

// prepareEvent asigna el id del evento y revisa que tenga lo mínimo. Lo usan ambos repositorios.
func prepareEvent(event domain.Event) (domain.Event, error) {
	if event.PaymentID == "" || event.VendorID == "" || event.Type == "" || event.At == "" {
		return domain.Event{}, errRejected
	}
	if event.ID == "" {
		id, err := newID()
		if err != nil {
			return domain.Event{}, err
		}
		event.ID = id
	}
	return event, nil
}

// newestFirst ordena eventos como lo hace SQLite: at descendente y, en empate, id descendente.
func newestFirst(events []domain.Event) {
	sort.SliceStable(events, func(i, j int) bool {
		if events[i].At != events[j].At {
			return events[i].At > events[j].At
		}
		return events[i].ID > events[j].ID
	})
}

// afterCursor indica si el evento va después del cursor en orden de más recientes primero.
func afterCursor(event domain.Event, cursor domain.EventCursor) bool {
	if cursor.At == "" {
		return true
	}
	return event.At < cursor.At || (event.At == cursor.At && event.ID < cursor.ID)
}

// paidFromPoster arma un cobro de mostrador ya pagado. El QR del cartel cumple el intento CoDi.
func paidFromPoster(poster domain.Poster, amountCents int64, paidAt string) (domain.Payment, error) {
	if paidAt == "" {
		paidAt = time.Now().UTC().Format(time.RFC3339Nano)
	}
	id, err := newID()
	if err != nil {
		return domain.Payment{}, err
	}
	payment := domain.Payment{
		ID: id, VendorID: poster.VendorID, ClientName: "Cliente general",
		Concept: poster.Concept, AmountCents: amountCents, PaidCents: amountCents,
		Status: definitions.ChargePaid, Version: definitions.FirstVersion,
		PaidMethod: definitions.PaidCodi, PaidAt: paidAt, CreatedAt: paidAt, UpdatedAt: paidAt,
		Attempt: domain.Attempt{
			Method: definitions.MethodCodiQR, BankAccountID: poster.BankAccountID,
			PeyID: poster.PeyID, QRString: poster.QRString, Status: definitions.AttemptPaid, CreatedAt: paidAt,
		},
	}
	return prepareCreate(payment)
}

func joinFields(fields []string) string { return strings.Join(fields, ",") }

func splitFields(raw string) []string {
	if raw == "" {
		return nil
	}
	return strings.Split(raw, ",")
}

// prepareChange valida un cambio con las reglas del dominio y completa el intento nuevo, si lo hay.
func prepareChange(change domain.Change) (domain.Change, error) {
	if change.Payment.ID == "" || change.ExpectedVersion < 1 || change.Payment.Version <= change.ExpectedVersion ||
		len(domain.Allow(change.Payment)) > 0 || change.Event.PaymentID != change.Payment.ID {
		return domain.Change{}, errRejected
	}
	if change.NewAttempt {
		if change.Payment.Attempt.ID == "" {
			id, err := newID()
			if err != nil {
				return domain.Change{}, err
			}
			change.Payment.Attempt.ID = id
		}
		change.Payment.Attempt.PaymentID = change.Payment.ID
		if !domain.AllowAttempt(change.Payment.Attempt) {
			return domain.Change{}, errRejected
		}
	}
	event, err := prepareEvent(change.Event)
	if err != nil {
		return domain.Change{}, err
	}
	change.Event = event
	return change, nil
}
