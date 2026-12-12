package application

import "contractors-platform/backend/internal/modules/payments/domain"

// Ledger es la lectura de cobros y su bitácora para otros módulos (el dashboard). Todo se
// limita al vendedor dueño: lo ajeno responde como inexistente.
type Ledger struct{ repository domain.Repository }

// NewLedger prepara la lectura con el almacén de cobros.
func NewLedger(repository domain.Repository) *Ledger { return &Ledger{repository: repository} }

// Charges devuelve todos los cobros del vendedor con su intento vigente, más recientes primero.
func (ledger *Ledger) Charges(vendorID string) ([]domain.Payment, error) {
	return ledger.repository.ListByVendor(vendorID)
}

// Charge devuelve un cobro del vendedor.
func (ledger *Ledger) Charge(vendorID, chargeID string) (domain.Payment, bool, error) {
	payment, err := loadOwned(ledger.repository, vendorID, chargeID)
	if err == domain.ErrPaymentNotFound {
		return domain.Payment{}, false, nil
	}
	return payment, err == nil, err
}

// Activity devuelve una página de la bitácora del vendedor, más recientes primero.
func (ledger *Ledger) Activity(vendorID string, after domain.EventCursor, limit int) ([]domain.Event, error) {
	return ledger.repository.EventsByVendor(vendorID, after, limit)
}

// History devuelve la bitácora de un cobro del vendedor, más recientes primero.
func (ledger *Ledger) History(vendorID, chargeID string) ([]domain.Event, bool, error) {
	if _, err := loadOwned(ledger.repository, vendorID, chargeID); err != nil {
		if err == domain.ErrPaymentNotFound {
			return nil, false, nil
		}
		return nil, false, err
	}
	events, err := ledger.repository.EventsByPayment(chargeID)
	return events, err == nil, err
}
