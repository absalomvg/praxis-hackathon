package application

import "contractors-platform/backend/internal/modules/payments/domain"

// Remind registra un recordatorio del cobro y devuelve el mensaje y el enlace de WhatsApp para
// que el negocio lo envíe. El backend no envía nada.
func (act *ChargeActions) Remind(vendorID, paymentID string) (domain.Payment, domain.Reminder, map[string]string, error) {
	payment, err := act.owned(vendorID, paymentID)
	if err != nil {
		return domain.Payment{}, domain.Reminder{}, nil, err
	}
	change, reminder, fieldErrors, err := domain.Remind(payment, act.now())
	if err != nil || len(fieldErrors) > 0 {
		return domain.Payment{}, domain.Reminder{}, fieldErrors, err
	}
	saved, err := act.repository.Apply(change)
	if err != nil {
		return domain.Payment{}, domain.Reminder{}, nil, err
	}
	return saved, reminder, nil, nil
}
