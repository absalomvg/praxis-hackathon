package application

import (
	"contractors-platform/backend/internal/modules/payments/domain"
	"time"
)

// ChargeActions cambia cobros del vendedor: cancelar, pago manual, editar y recordar. Ninguna
// llama a Pey; cada cambio se guarda con su evento y con control de versión.
type ChargeActions struct {
	repository domain.Repository
	now        func() time.Time
}

// NewChargeActions prepara las acciones con el almacén de cobros y el reloj.
func NewChargeActions(repository domain.Repository, now func() time.Time) *ChargeActions {
	if now == nil {
		now = time.Now
	}
	return &ChargeActions{repository: repository, now: now}
}

// Cancel cancela un cobro pendiente del vendedor.
func (act *ChargeActions) Cancel(vendorID, paymentID string, request domain.VersionRequest) (domain.View, error) {
	payment, err := act.owned(vendorID, paymentID)
	if err != nil {
		return domain.View{}, err
	}
	now := act.now()
	change, err := domain.Cancel(payment, request.Version, now)
	if err != nil {
		return domain.View{}, err
	}
	return act.save(change, now)
}

// PayManually registra un pago en efectivo, transferencia u otro.
func (act *ChargeActions) PayManually(vendorID, paymentID string, request domain.ManualPayment) (domain.View, map[string]string, error) {
	payment, err := act.owned(vendorID, paymentID)
	if err != nil {
		return domain.View{}, nil, err
	}
	now := act.now()
	change, fieldErrors, err := domain.PayManually(payment, request, now)
	if err != nil || len(fieldErrors) > 0 {
		return domain.View{}, fieldErrors, err
	}
	view, err := act.save(change, now)
	return view, nil, err
}

// Edit cambia concepto, vencimiento o monto de un cobro pendiente.
func (act *ChargeActions) Edit(vendorID, paymentID string, edit domain.Edit) (domain.View, map[string]string, error) {
	payment, err := act.owned(vendorID, paymentID)
	if err != nil {
		return domain.View{}, nil, err
	}
	now := act.now()
	change, fieldErrors, err := domain.ApplyEdit(payment, edit, now)
	if err != nil || len(fieldErrors) > 0 {
		return domain.View{}, fieldErrors, err
	}
	view, err := act.save(change, now)
	return view, nil, err
}

// owned carga el cobro solo si es de ese vendedor; si no, responde como no encontrado.
func (act *ChargeActions) owned(vendorID, paymentID string) (domain.Payment, error) {
	return loadOwned(act.repository, vendorID, paymentID)
}

func (act *ChargeActions) save(change domain.Change, now time.Time) (domain.View, error) {
	saved, err := act.repository.Apply(change)
	if err != nil {
		return domain.View{}, err
	}
	return domain.Present(saved, now), nil
}

func loadOwned(repository domain.Repository, vendorID, paymentID string) (domain.Payment, error) {
	payment, found, err := repository.Find(paymentID)
	if err != nil {
		return domain.Payment{}, err
	}
	if !found || !domain.OwnedBy(payment, vendorID) {
		return domain.Payment{}, domain.ErrPaymentNotFound
	}
	return payment, nil
}
