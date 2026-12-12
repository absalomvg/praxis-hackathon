package domain

import (
	"contractors-platform/backend/internal/modules/payments/definitions"
	"time"
)

// Attempt es una solicitud de cobro en Pey (un enlace, un QR o un cobro directo) para un cobro.
// Un cobro puede tener varios; solo el más reciente está activo.
type Attempt struct {
	ID            string
	PaymentID     string
	Method        string
	BankAccountID string
	PeyID         string
	LinkURL       string
	QRString      string
	QRImage       string
	Status        string
	// ExpiresAt es el fin de vigencia en Pey; vacío si Pey no lo fija (enlaces de pago).
	ExpiresAt string
	CreatedAt string
}

// NewAttempt prepara un intento activo con su vigencia según el método.
func NewAttempt(paymentID, method, bankAccountID string, now time.Time) Attempt {
	attempt := Attempt{
		PaymentID:     paymentID,
		Method:        method,
		BankAccountID: bankAccountID,
		Status:        definitions.AttemptActive,
		CreatedAt:     formatInstant(now),
	}
	if seconds := lifetimeSeconds(method); seconds > 0 {
		attempt.ExpiresAt = formatInstant(now.Add(time.Duration(seconds) * time.Second))
	}
	return attempt
}

// AttachResult copia lo que Pey devolvió al intento.
func AttachResult(attempt Attempt, result Result) Attempt {
	attempt.PeyID = result.PeyID
	attempt.LinkURL = result.LinkURL
	attempt.QRString = result.QR
	attempt.QRImage = result.Image
	return attempt
}

// AttemptStatusAt es el estado visible del intento: un intento activo con vigencia vencida está "expired".
func AttemptStatusAt(attempt Attempt, now time.Time) string {
	if attempt.Status == definitions.AttemptActive && expired(attempt, now) {
		return definitions.AttemptExpired
	}
	return attempt.Status
}

// InProgress indica si el cliente todavía puede estar pagando este intento: un CoDi (QR o
// directo) activo y dentro de su vigencia. Los enlaces no tienen vigencia conocida y no bloquean.
func InProgress(attempt Attempt, now time.Time) bool {
	return attempt.Status == definitions.AttemptActive && attempt.ExpiresAt != "" && !expired(attempt, now)
}

// PaidMethodFor traduce el método del intento pagado por webhook al método del cobro.
func PaidMethodFor(attemptMethod string) string {
	if attemptMethod == definitions.MethodPaymentLink {
		return definitions.PaidCard
	}
	return definitions.PaidCodi
}

// AllowAttempt revisa que el intento tenga lo que Pey devolvió para su método.
func AllowAttempt(attempt Attempt) bool {
	if attempt.PaymentID == "" || attempt.BankAccountID == "" || attempt.PeyID == "" {
		return false
	}
	switch attempt.Status {
	case definitions.AttemptActive, definitions.AttemptSuperseded, definitions.AttemptPaid:
	default:
		return false
	}
	switch attempt.Method {
	case definitions.MethodPaymentLink:
		return attempt.LinkURL != ""
	case definitions.MethodCodiQR:
		return attempt.QRString != ""
	case definitions.MethodCodiPush:
		return true
	default:
		return false
	}
}

func lifetimeSeconds(method string) int {
	switch method {
	case definitions.MethodCodiQR:
		return definitions.QRExpirationSeconds
	case definitions.MethodCodiPush:
		return definitions.PushExpirationSeconds
	default:
		return 0
	}
}

func expired(attempt Attempt, now time.Time) bool {
	if attempt.ExpiresAt == "" {
		return false
	}
	expiresAt, err := time.Parse(time.RFC3339Nano, attempt.ExpiresAt)
	return err == nil && !now.Before(expiresAt)
}

func formatInstant(value time.Time) string {
	return value.UTC().Format(time.RFC3339Nano)
}
