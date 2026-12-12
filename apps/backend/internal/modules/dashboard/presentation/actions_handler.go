package presentation

import "net/http"

// UpdateCharge serves PATCH /charges/{chargeId}. Note and tags are editable in every status.
func (handler *Handler) UpdateCharge(writer http.ResponseWriter, request *http.Request) {
	var body UpdateChargeRequest
	if !readBody(writer, request, &body) {
		return
	}
	charge, fieldErrors, err := handler.service.UpdateCharge(
		request.PathValue(PathParamContractorID), request.PathValue(PathParamChargeID),
		int(body.Version), body.Concept, body.DueDate, body.AmountCents, body.Note, body.Tags)
	handler.writeCharge(writer, chargeResult{charge: charge, fieldErrors: fieldErrors, err: err})
}

// RecordManualPayment serves POST /charges/{chargeId}/manual-payment.
// amountCents omitted pays the remainder. A smaller amount leaves the charge pending.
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
		request.PathValue(PathParamContractorID), request.PathValue(PathParamChargeID), int(body.Version), body.Method, paidAt, body.AmountCents, body.Note)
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
