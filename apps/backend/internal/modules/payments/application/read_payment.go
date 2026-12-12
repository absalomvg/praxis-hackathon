package application

import (
	"contractors-platform/backend/internal/modules/payments/domain"
	"strings"
	"time"
)

// ReadPayment lee cobros guardados sin llamar a Pey.
type ReadPayment struct {
	repository domain.Repository
	now        func() time.Time
}

// NewReadPayment prepara la lectura con el almacén de cobros y el reloj.
func NewReadPayment(repository domain.Repository, now func() time.Time) *ReadPayment {
	if now == nil {
		now = time.Now
	}
	return &ReadPayment{repository: repository, now: now}
}

// Find devuelve el cobro solo si pertenece a ese vendedor; si no, responde como no encontrado.
func (act *ReadPayment) Find(vendorID, paymentID string) (domain.View, bool, error) {
	if act.repository == nil || strings.TrimSpace(paymentID) == "" {
		return domain.View{}, false, nil
	}
	payment, found, err := act.repository.Find(paymentID)
	if err != nil || !found || !domain.OwnedBy(payment, vendorID) {
		return domain.View{}, false, err
	}
	return domain.Present(payment, act.now()), true, nil
}

// ListByVendor devuelve los cobros del vendedor, más recientes primero.
func (act *ReadPayment) ListByVendor(vendorID string) ([]domain.View, error) {
	if act.repository == nil || strings.TrimSpace(vendorID) == "" {
		return []domain.View{}, nil
	}
	payments, err := act.repository.ListByVendor(vendorID)
	if err != nil {
		return nil, err
	}
	now := act.now()
	views := make([]domain.View, 0, len(payments))
	for _, payment := range payments {
		views = append(views, domain.Present(payment, now))
	}
	return views, nil
}
