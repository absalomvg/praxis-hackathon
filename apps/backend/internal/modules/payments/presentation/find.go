package presentation

import (
	"contractors-platform/backend/internal/modules/payments/application"
	"contractors-platform/backend/internal/modules/payments/domain"
	"contractors-platform/backend/internal/platform/access"
	"net/http"
)

// Find devuelve un cobro del contratista autenticado. Los cobros de otro vendedor responden 404.
func Find(read *application.ReadPayment) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		principal, ok := access.PrincipalFrom(request.Context())
		if !ok || principal.ContractorID == "" {
			writeJSON(writer, http.StatusNotFound, map[string]string{"message": domain.PaymentMissingMessage()})
			return
		}
		view, found, err := read.Find(principal.ContractorID, request.PathValue("paymentId"))
		if err != nil {
			writeJSON(writer, http.StatusInternalServerError, map[string]string{"message": domain.SaveMessage()})
			return
		}
		if !found {
			writeJSON(writer, http.StatusNotFound, map[string]string{"message": domain.PaymentMissingMessage()})
			return
		}
		writeJSON(writer, http.StatusOK, view)
	}
}
