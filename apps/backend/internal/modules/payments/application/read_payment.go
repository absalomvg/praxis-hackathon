package application

import "contractors-platform/backend/internal/modules/payments/domain"

// ReadPayment lee un cobro guardado sin llamar a Pey.
type ReadPayment struct{ ledger domain.PaymentLedger }

// NewReadPayment prepara la lectura con el libro de cobros.
func NewReadPayment(ledger domain.PaymentLedger) *ReadPayment {
	return &ReadPayment{ledger: ledger}
}

// Find devuelve el cobro solo si pertenece a ese vendedor; si no, responde como no encontrado.
func (act *ReadPayment) Find(vendorID, paymentID string) (domain.View, bool, error) {
	if act.ledger == nil || paymentID == "" {
		return domain.View{}, false, nil
	}
	payment, found, err := act.ledger.Find(paymentID)
	if err != nil || !found || !domain.OwnedBy(payment, vendorID) {
		return domain.View{}, false, err
	}
	return domain.Present(payment), true, nil
}
