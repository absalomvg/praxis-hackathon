package infrastructure

import (
	"contractors-platform/backend/internal/modules/payments/domain"
	"crypto/rand"
	"encoding/hex"
	"errors"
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
