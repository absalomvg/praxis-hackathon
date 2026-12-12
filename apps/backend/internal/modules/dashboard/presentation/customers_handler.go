package presentation

import (
	"contractors-platform/backend/internal/modules/dashboard/domain"
	"net/http"
)

// Customers serves GET /customers: who owes what, with standing tabs.
func (handler *Handler) Customers(writer http.ResponseWriter, request *http.Request) {
	reader := newQueryReader(request.URL.Query())
	query := domain.CustomerQuery{
		Standing: domain.Standing(reader.oneOf(QueryParamStanding,
			string(domain.StandingOverdue), string(domain.StandingPending), string(domain.StandingUpToDate))),
		Search: reader.search(),
		Sort: domain.CustomerSort(reader.oneOf(QueryParamSort,
			string(domain.CustomerSortOverdue), string(domain.CustomerSortName), string(domain.CustomerSortLastPayment))),
		Limit:  reader.limit(DefaultCustomersLimit),
		Offset: reader.offset(),
	}
	if !reader.ok() {
		writeJSON(writer, http.StatusBadRequest, ErrorResponse{Message: messageInvalidQuery, Errors: reader.errors})
		return
	}
	page, err := handler.service.Customers(request.PathValue(PathParamContractorID), query)
	if err != nil {
		writeFailure(writer, err)
		return
	}
	rows := make([]CustomerRowResponse, 0, len(page.Rows))
	for _, row := range page.Rows {
		rows = append(rows, toCustomerRow(row))
	}
	writeJSON(writer, http.StatusOK, CustomersResponse{
		Customers: rows,
		Counts: StandingCounts{
			All: page.Counts.All, Overdue: page.Counts.Overdue, Pending: page.Counts.Pending, UpToDate: page.Counts.UpToDate,
		},
		NextCursor: nextCursor(page.NextOffset, page.HasNext),
	})
}

// Customer serves GET /customers/{customerId}: balance, totals and the charge history.
func (handler *Handler) Customer(writer http.ResponseWriter, request *http.Request) {
	reader := newQueryReader(request.URL.Query())
	limit, offset := reader.limit(DefaultHistoryLimit), reader.offset()
	if !reader.ok() {
		writeJSON(writer, http.StatusBadRequest, ErrorResponse{Message: messageInvalidQuery, Errors: reader.errors})
		return
	}
	detail, err := handler.service.Customer(request.PathValue(PathParamContractorID), request.PathValue(PathParamCustomerID), offset, limit)
	if err != nil {
		writeFailure(writer, err)
		return
	}
	today := handler.service.Today()
	charges := make([]ChargeResponse, 0, len(detail.Charges))
	for _, charge := range detail.Charges {
		charges = append(charges, toChargeResponse(charge, today))
	}
	writeJSON(writer, http.StatusOK, CustomerDetailResponse{
		Customer: toCustomerRow(detail.Row),
		Phone:    detail.Row.Customer.Phone,
		Email:    optional(detail.Row.Customer.Email),
		Totals: CustomerTotals{
			PaidCents: detail.Totals.PaidCents, PaidCount: detail.Totals.PaidCount, AverageDaysToPay: detail.Totals.AverageDaysToPay,
		},
		Charges:    charges,
		NextCursor: nextCursor(detail.NextOffset, detail.HasNext),
	})
}

func toCustomerRow(row domain.CustomerRow) CustomerRowResponse {
	response := CustomerRowResponse{
		CustomerID:    row.Customer.ID,
		Name:          row.Customer.Name,
		Standing:      row.Standing,
		Balance:       CustomerBalance{OutstandingCents: row.OutstandingCents, OverdueCents: row.OverdueCents},
		NextDueDate:   optional(row.NextDueDate),
		OldestDueDate: optional(row.OldestDueDate),
	}
	if row.LastPayment != nil {
		response.LastPayment = &LastPayment{AmountCents: row.LastPayment.AmountCents, PaidAt: row.LastPayment.PaidAt, Method: row.LastPayment.Method}
	}
	return response
}
