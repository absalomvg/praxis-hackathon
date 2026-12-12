package domain

import (
	"encoding/base64"
	"strings"
)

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

// EncodeActivityCursor makes the opaque nextCursor of the activity feed (keyset: newest first).
func EncodeActivityCursor(cursor ActivityCursor) string {
	return base64.RawURLEncoding.EncodeToString([]byte("k:" + cursor.OccurredAt + "|" + cursor.ID))
}

// DecodeActivityCursor reads a cursor made by EncodeActivityCursor; "" is the first page.
func DecodeActivityCursor(raw string) (ActivityCursor, error) {
	if raw == "" {
		return ActivityCursor{}, nil
	}
	decoded, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil || !strings.HasPrefix(string(decoded), "k:") {
		return ActivityCursor{}, ErrInvalidCursor
	}
	at, id, found := strings.Cut(strings.TrimPrefix(string(decoded), "k:"), "|")
	if !found || at == "" || id == "" {
		return ActivityCursor{}, ErrInvalidCursor
	}
	return ActivityCursor{OccurredAt: at, ID: id}, nil
}
