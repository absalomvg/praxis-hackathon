package domain

import (
	"contractors-platform/backend/internal/modules/payments/definitions"
	"time"
)

// View es el JSON de GET/POST /api/payments (contrato PaymentIntent).
type View struct {
	ID             string       `json:"id"`
	VendorID       string       `json:"onboardingId"`
	ClientID       string       `json:"clientId,omitempty"`
	ClientName     string       `json:"clientName"`
	ClientPhone    string       `json:"clientPhone,omitempty"`
	ClientEmail    string       `json:"clientEmail,omitempty"`
	Concept        string       `json:"concept"`
	AmountCents    int64        `json:"amountCents"`
	DueDate        string       `json:"dueDate,omitempty"`
	Method         string       `json:"method"`
	Status         string       `json:"status"`
	Version        int          `json:"version"`
	PaymentMethod  string       `json:"paymentMethod,omitempty"`
	PaymentLinkURL string       `json:"paymentLinkUrl,omitempty"`
	CodiQRID       string       `json:"codiQrId,omitempty"`
	CodiQRString   string       `json:"codiQrString,omitempty"`
	CodiQRImage    string       `json:"codiQrImage,omitempty"`
	Attempt        *AttemptView `json:"attempt,omitempty"`
	ReminderCount  int          `json:"reminderCount"`
	LastReminderAt string       `json:"lastReminderAt,omitempty"`
	CreatedAt      string       `json:"createdAt"`
	UpdatedAt      string       `json:"updatedAt,omitempty"`
	SettledAt      string       `json:"settledAt,omitempty"`
	CancelledAt    string       `json:"cancelledAt,omitempty"`
}

// AttemptView es el intento vigente en Pey. Sin id de Pey ni cuenta bancaria.
type AttemptView struct {
	Method    string `json:"method"`
	Status    string `json:"status"`
	ExpiresAt string `json:"expiresAt,omitempty"`
	CreatedAt string `json:"createdAt"`
}

// Present proyecta el cobro guardado al momento now. El bank id no sale en el JSON, y el
// enlace o QR solo se muestra mientras el intento está activo y vigente.
func Present(payment Payment, now time.Time) View {
	view := View{
		ID:             payment.ID,
		VendorID:       payment.VendorID,
		ClientID:       payment.ClientID,
		ClientName:     payment.ClientName,
		ClientPhone:    payment.ClientPhone,
		ClientEmail:    payment.ClientEmail,
		Concept:        payment.Concept,
		AmountCents:    payment.AmountCents,
		DueDate:        payment.DueDate,
		Method:         payment.Attempt.Method,
		Status:         StatusLabel(payment.Status),
		Version:        payment.Version,
		PaymentMethod:  payment.PaidMethod,
		ReminderCount:  payment.ReminderCount,
		LastReminderAt: payment.LastReminderAt,
		CreatedAt:      payment.CreatedAt,
		UpdatedAt:      payment.UpdatedAt,
		SettledAt:      payment.PaidAt,
		CancelledAt:    payment.CancelledAt,
	}
	if payment.Attempt.Method == "" {
		return view
	}
	status := AttemptStatusAt(payment.Attempt, now)
	view.Attempt = &AttemptView{
		Method:    payment.Attempt.Method,
		Status:    status,
		ExpiresAt: payment.Attempt.ExpiresAt,
		CreatedAt: payment.Attempt.CreatedAt,
	}
	if status == definitions.AttemptActive && payment.Status == definitions.ChargePending {
		view.PaymentLinkURL = payment.Attempt.LinkURL
		view.CodiQRString = payment.Attempt.QRString
		view.CodiQRImage = payment.Attempt.QRImage
		if payment.Attempt.Method == definitions.MethodCodiQR {
			view.CodiQRID = payment.Attempt.PeyID
		}
	}
	return view
}

// StatusLabel es la etiqueta de /api/payments para el estado guardado del cobro.
func StatusLabel(status string) string {
	switch status {
	case definitions.ChargePaid:
		return definitions.LabelPaid
	case definitions.ChargeCancelled:
		return definitions.LabelCancelled
	default:
		return definitions.LabelPending
	}
}
