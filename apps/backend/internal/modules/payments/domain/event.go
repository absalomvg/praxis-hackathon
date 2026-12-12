package domain

import "contractors-platform/backend/internal/modules/payments/definitions"

// Event es una entrada de la bitácora de un cobro: qué pasó, cuándo y con qué monto.
// Es la fuente única de la actividad y del historial; nunca se edita.
type Event struct {
	ID          string
	PaymentID   string
	VendorID    string
	Type        string
	AmountCents int64
	// Method: método del intento al crear; método de pago al pagarse.
	Method string
	// Fields: campos que cambió una edición (solo en charge_updated).
	Fields []string
	At     string
}

// EventCursor marca dónde continúa una página de eventos (orden: más recientes primero).
type EventCursor struct {
	At string
	ID string
}

// CreatedEvent registra un cobro nuevo con el método de su primer intento.
func CreatedEvent(payment Payment) Event {
	return Event{
		PaymentID: payment.ID, VendorID: payment.VendorID, Type: definitions.EventChargeCreated,
		AmountCents: payment.AmountCents, Method: payment.Attempt.Method, At: payment.CreatedAt,
	}
}

// PaidEvent registra el dinero cobrado en este movimiento, no el monto original del cobro.
func PaidEvent(payment Payment, amountCents int64) Event {
	if amountCents <= 0 {
		amountCents = payment.AmountCents
	}
	return Event{
		PaymentID: payment.ID, VendorID: payment.VendorID, Type: definitions.EventPaymentReceived,
		AmountCents: amountCents, Method: payment.PaidMethod, At: payment.PaidAt,
	}
}
