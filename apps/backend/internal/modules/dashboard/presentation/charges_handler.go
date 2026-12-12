package presentation

import (
	"contractors-platform/backend/internal/modules/dashboard/domain"
	"errors"
	"net/http"
)

// Charges serves GET /charges: filters, sort, page, and totals over every match.
func (handler *Handler) Charges(writer http.ResponseWriter, request *http.Request) {
	reader := newQueryReader(request.URL.Query())
	query := domain.ChargeQuery{
		Status: domain.ChargeStatus(reader.oneOf(QueryParamStatus,
			string(domain.ChargeStatusPending), string(domain.ChargeStatusPaid), string(domain.ChargeStatusCancelled))),
		Overdue:    reader.boolean(QueryParamOverdue),
		CustomerID: reader.text(QueryParamCustomerID),
		Tag:        reader.text(QueryParamTag),
		Search:     reader.search(),
		Sort: domain.ChargeSort(reader.oneOf(QueryParamSort,
			string(domain.ChargeSortDueDate), string(domain.ChargeSortCreated), string(domain.ChargeSortAmount))),
		Limit:  reader.limit(DefaultChargesLimit),
		Offset: reader.offset(),
	}
	query.From, query.To = reader.dateRange()
	if !reader.ok() {
		writeJSON(writer, http.StatusBadRequest, ErrorResponse{Message: messageInvalidQuery, Errors: reader.errors})
		return
	}
	contractorID := request.PathValue(PathParamContractorID)
	page, err := handler.service.Charges(contractorID, query)
	if err != nil {
		writeFailure(writer, err)
		return
	}
	today := handler.service.Today()
	charges := make([]ChargeResponse, 0, len(page.Charges))
	for _, charge := range page.Charges {
		charges = append(charges, toChargeResponse(charge, today))
	}
	writeJSON(writer, http.StatusOK, ChargesResponse{
		Charges:    charges,
		Totals:     ChargesTotals{Count: page.Count, AmountCents: page.AmountCents},
		NextCursor: nextCursor(page.NextOffset, page.HasNext),
	})
}

// Charge serves GET /charges/{chargeId}: the charge and its timeline, newest first.
func (handler *Handler) Charge(writer http.ResponseWriter, request *http.Request) {
	charge, timeline, err := handler.service.ChargeDetail(request.PathValue(PathParamContractorID), request.PathValue(PathParamChargeID))
	if err != nil {
		writeFailure(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, ChargeDetailResponse{
		Charge:   toChargeResponse(charge, handler.service.Today()),
		Timeline: toActivityResponses(timeline),
	})
}

func toChargeResponse(charge domain.Charge, today string) ChargeResponse {
	response := ChargeResponse{
		ChargeID: charge.ID, Version: int64(charge.Version), CustomerID: charge.CustomerID, CustomerName: charge.CustomerName,
		Concept: charge.Concept, AmountCents: charge.AmountCents, PaidCents: charge.PaidCents, DueDate: optional(charge.DueDate), Status: charge.Status,
		Overdue: domain.Overdue(charge, today), CreatedAt: charge.CreatedAt, UpdatedAt: charge.UpdatedAt,
		PaidAt: optional(charge.PaidAt), CancelledAt: optional(charge.CancelledAt), ReminderCount: charge.ReminderCount,
		Note: optional(charge.Note), Tags: charge.Tags, EditableFields: charge.EditableFields,
	}
	if response.Tags == nil {
		response.Tags = []string{}
	}
	if response.EditableFields == nil {
		response.EditableFields = []domain.ChargeField{}
	}
	if charge.PaymentMethod != "" {
		method := charge.PaymentMethod
		response.PaymentMethod = &method
	}
	return response
}

func toActivityResponses(items []domain.ActivityItem) []ActivityItemResponse {
	responses := make([]ActivityItemResponse, 0, len(items))
	for _, item := range items {
		response := ActivityItemResponse{
			ID: item.ID, Type: item.Type, OccurredAt: item.OccurredAt, CustomerID: item.CustomerID,
			CustomerName: item.CustomerName, ChargeID: item.ChargeID, Concept: item.Concept, AmountCents: item.AmountCents,
		}
		if item.PaymentMethod != "" {
			method := item.PaymentMethod
			response.PaymentMethod = &method
		}
		responses = append(responses, response)
	}
	return responses
}

// writeFailure maps domain errors of reads and commands to the dashboard contract.
func writeFailure(writer http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrContractorNotFound):
		writeJSON(writer, http.StatusNotFound, ErrorResponse{Message: messageContractorNotFound})
	case errors.Is(err, domain.ErrCustomerNotFound):
		writeJSON(writer, http.StatusNotFound, ErrorResponse{Message: messageCustomerNotFound})
	case errors.Is(err, domain.ErrChargeNotFound):
		writeJSON(writer, http.StatusNotFound, ErrorResponse{Message: messageChargeNotFound})
	case errors.Is(err, domain.ErrVersionConflict):
		writeJSON(writer, http.StatusConflict, ErrorResponse{Message: messageVersionConflict, Code: ErrorCodeVersionConflict})
	case errors.Is(err, domain.ErrFieldNotEditable):
		writeJSON(writer, http.StatusConflict, ErrorResponse{Message: messageFieldNotEditable, Code: ErrorCodeFieldNotEditable})
	case errors.Is(err, domain.ErrChargeNotPayable):
		writeJSON(writer, http.StatusConflict, ErrorResponse{Message: messageChargeNotPayable, Code: ErrorCodeChargeNotPayable})
	case errors.Is(err, domain.ErrChargeNotCancelable):
		writeJSON(writer, http.StatusConflict, ErrorResponse{Message: messageChargeNotCancellable, Code: ErrorCodeChargeNotCancellable})
	case errors.Is(err, domain.ErrPaymentInProgress):
		writeJSON(writer, http.StatusConflict, ErrorResponse{Message: messagePaymentInProgress, Code: ErrorCodePaymentInProgress})
	default:
		writeJSON(writer, http.StatusInternalServerError, ErrorResponse{Message: messageDashboardFailure})
	}
}

type chargeResult struct {
	charge      domain.Charge
	fieldErrors map[string]string
	err         error
}

// writeCharge answers an action: 422 with field errors, the mapped error, or the updated charge.
func (handler *Handler) writeCharge(writer http.ResponseWriter, result chargeResult) {
	switch {
	case len(result.fieldErrors) > 0:
		writeJSON(writer, http.StatusUnprocessableEntity, ErrorResponse{Message: messageInvalidCharge, Errors: result.fieldErrors})
	case result.err != nil:
		writeFailure(writer, result.err)
	default:
		writeJSON(writer, http.StatusOK, toChargeResponse(result.charge, handler.service.Today()))
	}
}
