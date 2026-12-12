package application

import (
	"contractors-platform/backend/internal/modules/payments/definitions"
	"contractors-platform/backend/internal/modules/payments/domain"
	"time"
)

// pendingQR es un cobro pendiente con un intento CoDi QR ya aceptado por Pey.
func pendingQR(id, vendorID, clientID, peyID string, createdAt time.Time) domain.Payment {
	attempt := domain.NewAttempt(id, definitions.MethodCodiQR, "bank-1", createdAt)
	attempt = domain.AttachResult(attempt, domain.Result{PeyID: peyID, QR: "QR"})
	return domain.Payment{
		ID: id, VendorID: vendorID, ClientID: clientID, ClientName: "Luis", Concept: "Mensualidad",
		AmountCents: 100, Status: definitions.ChargePending, Version: definitions.FirstVersion,
		CreatedAt: createdAt.UTC().Format(time.RFC3339Nano), Attempt: attempt,
	}
}
