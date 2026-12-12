package application

import (
	"context"
	"contractors-platform/backend/internal/modules/payments/domain"
	"errors"
	"log"
	"time"
)

// requestAttempt pide a Pey un intento para el cobro (enlace, QR o cobro directo) y devuelve
// el intento listo para guardarse. No guarda nada: si Pey falla no queda rastro.
func requestAttempt(
	ctx context.Context,
	collector domain.Collector,
	links domain.Links,
	payment domain.Payment,
	method, bankAccountID string,
	now time.Time,
) (domain.Attempt, error) {
	attempt := domain.NewAttempt(payment.ID, method, bankAccountID, now)
	path, body, ok := domain.Encode(payment, attempt, links)
	if !ok {
		return domain.Attempt{}, errors.New("el cobro no se pudo armar")
	}
	response, err := collector.Collect(ctx, path, body)
	if err != nil {
		log.Printf("payments: pey %s: %v", payment.ID, err)
		return domain.Attempt{}, domain.ErrCollector
	}
	result, ok := domain.Decode(method, response)
	if !ok {
		log.Printf("payments: pey %s: respuesta sin cobro usable", payment.ID)
		return domain.Attempt{}, domain.ErrCollector
	}
	return domain.AttachResult(attempt, result), nil
}
