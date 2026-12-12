package presentation

import (
	"contractors-platform/backend/internal/modules/dashboard/domain"
	"errors"
	"net/http"
)

// Trend serves GET /trend: issued charges against collected payment events for the period.
func (handler *Handler) Trend(writer http.ResponseWriter, request *http.Request) {
	reader := newQueryReader(request.URL.Query())
	from, to := reader.dateRange()
	granularity := reader.oneOf(QueryParamGranularity, string(domain.GranularityDay), string(domain.GranularityWeek), string(domain.GranularityMonth))
	if !reader.ok() {
		writeJSON(writer, http.StatusBadRequest, ErrorResponse{Message: messageInvalidQuery, Errors: reader.errors})
		return
	}
	trend, err := handler.service.Trend(request.PathValue(PathParamContractorID), from, to, granularity)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidGranularity) {
			writeJSON(writer, http.StatusBadRequest, ErrorResponse{Message: messageInvalidQuery, Errors: map[string]string{QueryParamGranularity: messageInvalidQuery}})
			return
		}
		writePeriodFailure(writer, err)
		return
	}
	writeJSON(writer, http.StatusOK, toTrendResponse(trend))
}

func toTrendResponse(trend domain.Trend) TrendResponse {
	buckets := make([]TrendBucketResponse, 0, len(trend.Buckets))
	for _, bucket := range trend.Buckets {
		buckets = append(buckets, TrendBucketResponse{
			Start: bucket.Start, End: bucket.End,
			CollectedCents: bucket.CollectedCents, PaidCount: bucket.PaidCount,
			IssuedCents: bucket.IssuedCents, IssuedCount: bucket.IssuedCount,
		})
	}
	return TrendResponse{
		ContractorID: trend.ContractorID,
		Period:       PeriodResponse{From: trend.Period.From, To: trend.Period.To, Timezone: Timezone},
		Currency:     Currency,
		Granularity:  trend.Granularity,
		Buckets:      buckets,
	}
}
