package presentation

import (
	"contractors-platform/backend/internal/modules/payments/application"
	"contractors-platform/backend/internal/modules/payments/domain"
	"contractors-platform/backend/internal/platform/access"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
)

// PosterQR genera un QR CoDi fijo de monto abierto (amount=0, expiration=0) para cartel impreso.
func PosterQR(create *application.CreatePosterQR) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		mediaType, _, err := mime.ParseMediaType(request.Header.Get("Content-Type"))
		if err != nil || mediaType != "application/json" {
			writeJSON(writer, http.StatusUnsupportedMediaType, map[string]string{"message": domain.ContentTypeMessage()})
			return
		}
		request.Body = http.MaxBytesReader(writer, request.Body, 1<<20)
		decoder := json.NewDecoder(request.Body)
		decoder.DisallowUnknownFields()
		var input application.PosterQRRequest
		if err := decoder.Decode(&input); err != nil {
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				writeJSON(writer, http.StatusRequestEntityTooLarge, map[string]string{"message": domain.TooLargeMessage()})
			} else {
				writeJSON(writer, http.StatusBadRequest, map[string]string{"message": domain.JSONMessage()})
			}
			return
		}
		if err := decoder.Decode(new(any)); err != io.EOF {
			writeJSON(writer, http.StatusBadRequest, map[string]string{"message": domain.OneObjectMessage()})
			return
		}
		if principal, ok := access.PrincipalFrom(request.Context()); ok {
			if principal.ContractorID == "" || principal.ContractorID != input.VendorID {
				writeJSON(writer, http.StatusNotFound, map[string]string{"message": domain.VendorMissingMessage()})
				return
			}
		}
		view, validation, err := create.Create(request.Context(), input)
		if len(validation) > 0 {
			writeJSON(writer, http.StatusUnprocessableEntity, map[string]any{"message": domain.ReviewMessage(), "errors": validation})
			return
		}
		if errors.Is(err, domain.ErrVendorNotFound) {
			writeJSON(writer, http.StatusNotFound, map[string]string{"message": domain.VendorMissingMessage()})
			return
		}
		if errors.Is(err, domain.ErrCollector) {
			writeJSON(writer, http.StatusBadGateway, map[string]string{"message": domain.PeyMessage()})
			return
		}
		if err != nil {
			writeJSON(writer, http.StatusInternalServerError, map[string]string{"message": domain.SaveMessage()})
			return
		}
		writeJSON(writer, http.StatusCreated, view)
	}
}
