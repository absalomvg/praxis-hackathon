package application

import "contractors-platform/backend/internal/modules/dashboard/domain"

// ActivityPage is one page of the feed, newest first.
type ActivityPage struct {
	Items []domain.ActivityItem
	Next  *domain.ActivityCursor
}

// Activity returns the business's recent activity from the payments event log.
func (service *Service) Activity(contractorID string, after domain.ActivityCursor, limit int) (ActivityPage, error) {
	events, err := service.sources.Charges.Activity(contractorID, after, limit+1)
	if err != nil {
		return ActivityPage{}, err
	}
	if len(events) == 0 {
		return ActivityPage{}, nil
	}
	page := ActivityPage{}
	if len(events) > limit {
		events = events[:limit]
		last := events[len(events)-1]
		page.Next = &domain.ActivityCursor{OccurredAt: last.OccurredAt, ID: last.ID}
	}
	charges, err := service.sources.Charges.Charges(contractorID)
	if err != nil {
		return ActivityPage{}, err
	}
	page.Items = domain.ActivityItems(events, domain.ChargesByID(charges))
	return page, nil
}
