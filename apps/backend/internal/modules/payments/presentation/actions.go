package presentation

import (
	"contractors-platform/backend/internal/modules/payments/application"
	"contractors-platform/backend/internal/modules/payments/domain"
	"contractors-platform/backend/internal/platform/access"
	"encoding/json"
	"errors"
	"io"
	"math"
	"mime"
	"net/http"
	"strconv"
)

// Remind registra un recordatorio del cobro y devuelve el mensaje y el enlace de WhatsApp.
func Remind(actions *application.ChargeActions) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		vendorID, ok := sessionVendor(writer, request)
		if !ok {
			return
		}
		payment, reminder, fieldErrors, err := actions.Remind(vendorID, request.PathValue("paymentId"))
		if WriteActionError(writer, fieldErrors, err) {
			return
		}
		writeJSON(writer, http.StatusOK, map[string]any{"payment": actions.Present(payment), "reminder": reminder})
	}
}

// NewAttempt pide a Pey otro QR, enlace o cobro directo para un cobro pendiente.
func NewAttempt(attempts *application.RequestAttempt) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		vendorID, ok := sessionVendor(writer, request)
		if !ok {
			return
		}
		var body domain.AttemptRequest
		if !DecodeJSON(writer, request, &body) {
			return
		}
		view, fieldErrors, err := attempts.Request(request.Context(), vendorID, request.PathValue("paymentId"), body)
		if WriteActionError(writer, fieldErrors, err) {
			return
		}
		writeJSON(writer, http.StatusCreated, view)
	}
}

// WriteActionError traduce el resultado de una acción sobre un cobro a HTTP. Devuelve true si
// escribió una respuesta de error. Es la única traducción: el dashboard la reutiliza.
func WriteActionError(writer http.ResponseWriter, fieldErrors map[string]string, err error) bool {
	if len(fieldErrors) > 0 {
		writeJSON(writer, http.StatusUnprocessableEntity, map[string]any{"message": domain.ReviewMessage(), "errors": fieldErrors})
		return true
	}
	if err == nil {
		return false
	}
	var tooSoon domain.ReminderTooSoon
	switch {
	case errors.As(err, &tooSoon):
		writer.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(tooSoon.RetryAfter.Seconds()))))
		writeCoded(writer, http.StatusTooManyRequests, domain.ReminderTooSoonMessage(), domain.CodeOf(err))
	case errors.Is(err, domain.ErrPaymentNotFound):
		writeJSON(writer, http.StatusNotFound, map[string]string{"message": domain.PaymentMissingMessage()})
	case errors.Is(err, domain.ErrVendorNotFound):
		writeJSON(writer, http.StatusNotFound, map[string]string{"message": domain.VendorMissingMessage()})
	case errors.Is(err, domain.ErrCollector):
		writeJSON(writer, http.StatusBadGateway, map[string]string{"message": domain.PeyMessage()})
	case domain.CodeOf(err) != "":
		writeCoded(writer, http.StatusConflict, domain.MessageOf(err), domain.CodeOf(err))
	default:
		writeJSON(writer, http.StatusInternalServerError, map[string]string{"message": domain.SaveMessage()})
	}
	return true
}

// DecodeJSON lee un único objeto JSON sin campos desconocidos (415, 413 o 400 si no).
func DecodeJSON(writer http.ResponseWriter, request *http.Request, target any) bool {
	mediaType, _, err := mime.ParseMediaType(request.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		writeJSON(writer, http.StatusUnsupportedMediaType, map[string]string{"message": domain.ContentTypeMessage()})
		return false
	}
	request.Body = http.MaxBytesReader(writer, request.Body, 1<<20)
	decoder := json.NewDecoder(request.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeJSON(writer, http.StatusRequestEntityTooLarge, map[string]string{"message": domain.TooLargeMessage()})
		} else {
			writeJSON(writer, http.StatusBadRequest, map[string]string{"message": domain.JSONMessage()})
		}
		return false
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"message": domain.OneObjectMessage()})
		return false
	}
	return true
}

func writeCoded(writer http.ResponseWriter, status int, message, code string) {
	writeJSON(writer, status, map[string]string{"message": message, "code": code})
}

func sessionVendor(writer http.ResponseWriter, request *http.Request) (string, bool) {
	principal, ok := access.PrincipalFrom(request.Context())
	if !ok || principal.ContractorID == "" {
		writeJSON(writer, http.StatusNotFound, map[string]string{"message": domain.PaymentMissingMessage()})
		return "", false
	}
	return principal.ContractorID, true
}
