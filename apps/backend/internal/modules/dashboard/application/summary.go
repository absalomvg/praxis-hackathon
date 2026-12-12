package application

import (
	"contractors-platform/backend/internal/modules/dashboard/domain"
	"time"
)

const reminderPage = 100

// Summary returns the KPI cards for the business. from and to are optional calendar days.
func (service *Service) Summary(contractorID, from, to string) (domain.Summary, error) {
	today := service.Today()
	period, err := domain.ResolvePeriod(from, to, today)
	if err != nil {
		return domain.Summary{}, err
	}
	plan, found, err := service.sources.Plans.Plan(contractorID)
	if err != nil {
		return domain.Summary{}, err
	}
	if !found {
		return domain.Summary{}, domain.ErrContractorNotFound
	}
	charges, err := service.sources.Charges.Charges(contractorID)
	if err != nil {
		return domain.Summary{}, err
	}
	customers, err := service.sources.Customers.ActiveCustomers(contractorID)
	if err != nil {
		return domain.Summary{}, err
	}
	sent, err := remindersInPeriod(func(cursor domain.ActivityCursor, limit int) ([]domain.ActivityEvent, error) {
		return service.sources.Charges.Activity(contractorID, cursor, limit)
	}, period)
	if err != nil {
		return domain.Summary{}, err
	}
	return domain.Summarize(domain.SummaryInput{
		ContractorID:    contractorID,
		Period:          period,
		Today:           today,
		GeneratedAt:     service.sources.Now().In(mexicoCity()).Format(time.RFC3339),
		Charges:         charges,
		ActiveCustomers: len(customers),
		Plan:            plan,
		RemindersSent:   sent,
	}), nil
}

// remindersInPeriod counts reminder_sent events whose calendar day falls in the period.
// The log is newest first, so the walk stops once it passes the start of the period.
func remindersInPeriod(fetch func(domain.ActivityCursor, int) ([]domain.ActivityEvent, error), period domain.Period) (int, error) {
	var cursor domain.ActivityCursor
	sent := 0
	for {
		page, err := fetch(cursor, reminderPage)
		if err != nil {
			return 0, err
		}
		if len(page) == 0 {
			return sent, nil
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
			if event.Type == domain.ActivityReminderSent && day <= period.To {
				sent++
			}
		}
		if stop || len(page) < reminderPage {
			return sent, nil
		}
		last := page[len(page)-1]
		cursor = domain.ActivityCursor{OccurredAt: last.OccurredAt, ID: last.ID}
	}
}

func mexicoCity() *time.Location {
	location, err := time.LoadLocation(domain.Timezone)
	if err != nil {
		return time.FixedZone(domain.Timezone, -6*60*60)
	}
	return location
}
