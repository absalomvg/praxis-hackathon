package presentation

import (
	"contractors-platform/backend/internal/modules/dashboard/domain"
	"errors"
	"net/http"
)

// Summary serves GET /summary: KPI cards for the resolved period and the current snapshot.
func (handler *Handler) Summary(writer http.ResponseWriter, request *http.Request) {
	reader := newQueryReader(request.URL.Query())
	from, to := reader.dateRange()
	if !reader.ok() {
		writeJSON(writer, http.StatusBadRequest, ErrorResponse{Message: messageInvalidQuery, Errors: reader.errors})
		return
	}
	summary, err := handler.service.Summary(request.PathValue(PathParamContractorID), from, to)
	if err != nil {
		writePeriodFailure(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, toSummaryResponse(summary))
}

func writePeriodFailure(writer http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrPeriodInverted):
		writeJSON(writer, http.StatusBadRequest, ErrorResponse{Message: messageInvalidQuery, Errors: map[string]string{QueryParamFrom: messageRangeInverted}})
	case errors.Is(err, domain.ErrPeriodTooLong):
		writeJSON(writer, http.StatusBadRequest, ErrorResponse{Message: messageInvalidQuery, Errors: map[string]string{QueryParamTo: messageRangeTooLong}})
	default:
		writeFailure(writer, err)
	}
}

func toSummaryResponse(summary domain.Summary) SummaryResponse {
	methods := make([]PaymentMethodResponse, 0, len(summary.PaymentMethods))
	for _, method := range summary.PaymentMethods {
		methods = append(methods, PaymentMethodResponse{Method: method.Method, AmountCents: method.AmountCents, Count: method.Count})
	}
	debtors := make([]DebtorResponse, 0, len(summary.TopDebtors))
	for _, debtor := range summary.TopDebtors {
		debtors = append(debtors, DebtorResponse{
			CustomerID: debtor.CustomerID, Name: debtor.Name, AmountCents: debtor.AmountCents,
			OverdueCount: debtor.OverdueCount, OldestDueDate: debtor.OldestDueDate,
		})
	}
	var limit *int
	if summary.PlanLimit > 0 {
		value := summary.PlanLimit
		limit = &value
	}
	return SummaryResponse{
		ContractorID: summary.ContractorID,
		Period:       PeriodResponse{From: summary.Period.From, To: summary.Period.To, Timezone: Timezone},
		Currency:     Currency,
		GeneratedAt:  summary.GeneratedAt,
		Collected: CollectedResponse{
			AmountCents: summary.CollectedCents, Count: summary.CollectedCount, ChangePercent: summary.ChangePercent,
		},
		Outstanding: BalanceResponse{
			AmountCents: summary.OutstandingCents, Count: summary.OutstandingCount, CustomerCount: summary.OutstandingCustomers,
		},
		Overdue: OverdueResponse{
			BalanceResponse: BalanceResponse{
				AmountCents: summary.OverdueCents, Count: summary.OverdueCount, CustomerCount: summary.OverdueCustomers,
			},
			OldestDaysOverdue: summary.OldestDaysOverdue,
		},
		CollectionRate: CollectionRateResponse{
			Ratio: summary.CollectionRatio, PaidCount: summary.CollectionPaid, IssuedCount: summary.CollectionIssued,
		},
		AverageDaysToPay: summary.AverageDaysToPay,
		Reminders: RemindersResponse{
			Sent: summary.RemindersSent, PaidWithoutReminderRatio: summary.PaidWithoutReminderRatio,
		},
		CommissionSavings: CommissionSavingsResponse{
			AmountCents: summary.SavingsCents,
			Assumption: CardFeeAssumption{
				FeeRate: domain.CardFeeRate, FixedFeeCents: domain.CardFixedFeeCents, VATRate: domain.CardFeeVATRate,
			},
		},
		PaymentMethods: methods,
		Customers:      CustomersCountResponse{Active: summary.ActiveCustomers, Plan: summary.Plan, Limit: limit},
		TopDebtors:     debtors,
	}
}
