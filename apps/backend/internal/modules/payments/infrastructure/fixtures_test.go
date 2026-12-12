package infrastructure

import (
	"contractors-platform/backend/internal/modules/payments/definitions"
	"contractors-platform/backend/internal/modules/payments/domain"
	"time"
)

var fixtureNow = time.Date(2026, 11, 14, 12, 0, 0, 0, time.UTC)

// pendingCharge es un cobro pendiente con un intento ya aceptado por Pey para ese método.
func pendingCharge(id, vendorID, method, peyID string) domain.Payment {
	attempt := domain.NewAttempt(id, method, "bank-"+vendorID, fixtureNow)
	result := domain.Result{PeyID: peyID}
	switch method {
	case definitions.MethodPaymentLink:
		result.LinkURL = "https://pay.example/" + peyID
	case definitions.MethodCodiQR:
		result.QR, result.Image = "QR-"+peyID, "img"
	}
	return domain.Payment{
		ID: id, VendorID: vendorID, ClientID: "client-1", ClientName: "Luis",
		ClientPhone: "5551234567", ClientEmail: "luis@example.com", Concept: "Mensualidad",
		AmountCents: 15000, DueDate: "2026-12-01", Status: definitions.ChargePending,
		Version: definitions.FirstVersion, Attempt: domain.AttachResult(attempt, result),
	}
}
