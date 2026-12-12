package presentation

import "net/http"

// UpdateCharge serves PATCH /charges/{chargeId}. Notes and tags are not supported yet.
func (handler *Handler) UpdateCharge(writer http.ResponseWriter, request *http.Request) {
	var body UpdateChargeRequest
	if !readBody(writer, request, &body) {
		return
	}
	if body.Note != nil || body.Tags != nil {
		fields := map[string]string{}
		if body.Note != nil {
			fields["note"] = messageNotSupportedYet
		}
		if body.Tags != nil {
			fields["tags"] = messageNotSupportedYet
		}
		writeJSON(writer, http.StatusUnprocessableEntity, ErrorResponse{Message: messageInvalidCharge, Errors: fields})
		return
	}
	charge, fieldErrors, err := handler.service.UpdateCharge(
		request.PathValue(PathParamContractorID), request.PathValue(PathParamChargeID),
		int(body.Version), body.Concept, body.DueDate, body.AmountCents)
	handler.writeCharge(writer, chargeResult{charge: charge, fieldErrors: fieldErrors, err: err})
}

// RecordManualPayment serves POST /charges/{chargeId}/manual-payment. The note is not stored yet.
func (handler *Handler) RecordManualPayment(writer http.ResponseWriter, request *http.Request) {
	var body ManualPaymentRequest
	if !readBody(writer, request, &body) {
		return
	}
	paidAt := ""
	if body.PaidAt != nil {
		paidAt = *body.PaidAt
	}
	charge, fieldErrors, err := handler.service.RecordManualPayment(
		request.PathValue(PathParamContractorID), request.PathValue(PathParamChargeID), int(body.Version), body.Method, paidAt)
	handler.writeCharge(writer, chargeResult{charge: charge, fieldErrors: fieldErrors, err: err})
}

// CancelCharge serves POST /charges/{chargeId}/cancel. The reason is not stored yet.
func (handler *Handler) CancelCharge(writer http.ResponseWriter, request *http.Request) {
	var body CancelChargeRequest
	if !readBody(writer, request, &body) {
		return
	}
	charge, err := handler.service.CancelCharge(request.PathValue(PathParamContractorID), request.PathValue(PathParamChargeID), int(body.Version))
	handler.writeCharge(writer, chargeResult{charge: charge, err: err})
}
