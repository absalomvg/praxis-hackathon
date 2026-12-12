package application

import "contractors-platform/backend/internal/modules/dashboard/domain"

// Trend returns the chart for the same period rules as Summary.
func (service *Service) Trend(contractorID, from, to, granularity string) (domain.Trend, error) {
	period, err := domain.ResolvePeriod(from, to, service.Today())
	if err != nil {
		return domain.Trend{}, err
	}
	bucket, err := domain.ResolveGranularity(granularity, period)
	if err != nil {
		return domain.Trend{}, err
	}
	if _, found, err := service.sources.Plans.Plan(contractorID); err != nil {
		return domain.Trend{}, err
	} else if !found {
		return domain.Trend{}, domain.ErrContractorNotFound
	}
	charges, err := service.sources.Charges.Charges(contractorID)
	if err != nil {
		return domain.Trend{}, err
	}
	events, err := paymentEventsInPeriod(func(cursor domain.ActivityCursor, limit int) ([]domain.ActivityEvent, error) {
		return service.sources.Charges.Activity(contractorID, cursor, limit)
	}, period)
	if err != nil {
		return domain.Trend{}, err
	}
	return domain.BuildTrend(contractorID, period, bucket, charges, events), nil
}

// paymentEventsInPeriod keeps payment rows whose calendar day falls in the period.
// The log is newest first, so the walk stops once it passes the start of the period.
func paymentEventsInPeriod(fetch func(domain.ActivityCursor, int) ([]domain.ActivityEvent, error), period domain.Period) ([]domain.ActivityEvent, error) {
	var cursor domain.ActivityCursor
	collected := make([]domain.ActivityEvent, 0)
	for {
		page, err := fetch(cursor, reminderPage)
		if err != nil {
			return nil, err
		}
		if len(page) == 0 {
			return collected, nil
		}
		stop := false
		for _, event := range page {
			day := domain.DayOf(event.OccurredAt)
			if day == "" {
				continue
			}
			if day < period.From {
				stop = true
				break
			}
			if event.Type == domain.ActivityPaymentReceived && day <= period.To {
				collected = append(collected, event)
			}
		}
		if stop || len(page) < reminderPage {
			return collected, nil
		}
		last := page[len(page)-1]
		cursor = domain.ActivityCursor{OccurredAt: last.OccurredAt, ID: last.ID}
	}
}
