package domain

// ActivityItem is one line of the activity feed or of a charge's timeline.
type ActivityItem struct {
	ID            string
	Type          ActivityType
	OccurredAt    string
	CustomerID    string
	CustomerName  string
	ChargeID      string
	Concept       string
	AmountCents   int64
	PaymentMethod PaymentMethod
}

// ActivityItems joins each event with its charge (for customer and concept). Events whose
// charge is unknown are skipped. The amount is the one recorded with the event.
func ActivityItems(events []ActivityEvent, charges map[string]Charge) []ActivityItem {
	items := make([]ActivityItem, 0, len(events))
	for _, event := range events {
		charge, found := charges[event.ChargeID]
		if !found {
			continue
		}
		items = append(items, ActivityItem{
			ID: event.ID, Type: event.Type, OccurredAt: event.OccurredAt,
			CustomerID: charge.CustomerID, CustomerName: charge.CustomerName,
			ChargeID: charge.ID, Concept: charge.Concept, AmountCents: event.AmountCents,
			PaymentMethod: event.PaymentMethod,
		})
	}
	return items
}

// ChargesByID indexes charges for ActivityItems.
func ChargesByID(charges []Charge) map[string]Charge {
	indexed := make(map[string]Charge, len(charges))
	for _, charge := range charges {
		indexed[charge.ID] = charge
	}
	return indexed
}
