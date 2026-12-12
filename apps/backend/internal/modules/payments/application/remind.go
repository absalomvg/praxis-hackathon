package application

import "contractors-platform/backend/internal/modules/payments/domain"

// Remind registra un recordatorio del cobro y devuelve el mensaje y el enlace de WhatsApp para
// que el negocio lo envíe. El backend no envía nada.
func (act *ChargeActions) Remind(vendorID, paymentID string) (domain.View, domain.Reminder, map[string]string, error) {
	payment, err := act.owned(vendorID, paymentID)
	if err != nil {
		return domain.View{}, domain.Reminder{}, nil, err
	}
	now := act.now()
	change, reminder, fieldErrors, err := domain.Remind(payment, now)
	if err != nil || len(fieldErrors) > 0 {
		return domain.View{}, domain.Reminder{}, fieldErrors, err
	}
	view, err := act.save(change, now)
	if err != nil {
		return domain.View{}, domain.Reminder{}, nil, err
	}
	return view, reminder, nil, nil
}
