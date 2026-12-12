package domain

import (
	"testing"
	"time"
)

func sampleCharges() []Charge {
	return []Charge{
		{ID: "a", CustomerID: "c1", CustomerName: "José Pérez", Concept: "Instalación", AmountCents: 1000, DueDate: "2026-11-10", Status: ChargeStatusPending, CreatedAt: "2026-11-01T00:00:00Z"},
		{ID: "b", CustomerID: "c2", CustomerName: "Ana", Concept: "Revisión", AmountCents: 5000, DueDate: "2026-11-20", Status: ChargeStatusPending, CreatedAt: "2026-11-02T00:00:00Z"},
		{ID: "c", CustomerID: "c1", CustomerName: "José Pérez", Concept: "Mantenimiento", AmountCents: 3000, Status: ChargeStatusPending, CreatedAt: "2026-11-03T00:00:00Z"},
		{ID: "d", CustomerID: "c2", CustomerName: "Ana", Concept: "Anticipo", AmountCents: 2000, DueDate: "2026-11-05", Status: ChargeStatusPaid, CreatedAt: "2026-11-04T00:00:00Z"},
		{ID: "e", CustomerName: "Mostrador", Concept: "Venta", AmountCents: 700, DueDate: "2026-11-01", Status: ChargeStatusCancelled, CreatedAt: "2026-11-05T00:00:00Z"},
	}
}

func ids(charges []Charge) string {
	out := ""
	for _, charge := range charges {
		out += charge.ID
	}
	return out
}

func TestOverdueNeedsPendingAndAPastDueDate(t *testing.T) {
	today := "2026-11-15"
	for id, want := range map[string]bool{"a": true, "b": false, "c": false, "d": false, "e": false} {
		for _, charge := range sampleCharges() {
			if charge.ID == id && Overdue(charge, today) != want {
				t.Fatalf("%s: want %v", id, want)
			}
		}
	}
}

func TestQueryChargesFiltersSortsAndTotals(t *testing.T) {
	today := "2026-11-15"
	yes := true
	for name, test := range map[string]struct {
		query ChargeQuery
		want  string
		total int64
	}{
		"default sort: due date asc, no due date last": {ChargeQuery{Limit: 50}, "edabc", 11700},
		"created":            {ChargeQuery{Sort: ChargeSortCreated, Limit: 50}, "edcba", 11700},
		"amount":             {ChargeQuery{Sort: ChargeSortAmount, Limit: 50}, "bcdae", 11700},
		"pending":            {ChargeQuery{Status: ChargeStatusPending, Limit: 50}, "abc", 9000},
		"overdue":            {ChargeQuery{Overdue: &yes, Limit: 50}, "a", 1000},
		"customer":           {ChargeQuery{CustomerID: "c1", Limit: 50}, "ac", 4000},
		"accent-insensitive": {ChargeQuery{Search: "jose", Limit: 50}, "ac", 4000},
		"concept search":     {ChargeQuery{Search: "REVIS", Limit: 50}, "b", 5000},
		"due date range":     {ChargeQuery{From: "2026-11-05", To: "2026-11-10", Limit: 50}, "da", 3000},
		"tags are post-MVP":  {ChargeQuery{Tag: "obra", Limit: 50}, "", 0},
	} {
		page := QueryCharges(sampleCharges(), test.query, today)
		if ids(page.Charges) != test.want || page.AmountCents != test.total || page.Count != len(test.want) {
			t.Fatalf("%s: got %s total=%d count=%d", name, ids(page.Charges), page.AmountCents, page.Count)
		}
	}
}

func TestPagingWithOpaqueCursors(t *testing.T) {
	first := QueryCharges(sampleCharges(), ChargeQuery{Limit: 2}, "2026-11-15")
	if ids(first.Charges) != "ed" || !first.HasNext || first.Count != 5 {
		t.Fatalf("page 1: %+v", first)
	}
	offset, err := DecodeCursor(EncodeCursor(first.NextOffset))
	if err != nil || offset != 2 {
		t.Fatalf("cursor round trip: %d %v", offset, err)
	}
	last := QueryCharges(sampleCharges(), ChargeQuery{Limit: 2, Offset: 4}, "2026-11-15")
	if ids(last.Charges) != "c" || last.HasNext {
		t.Fatalf("last page: %+v", last)
	}
	for _, bad := range []string{"%%%", "eA", EncodeCursor(-1)} {
		if _, err := DecodeCursor(bad); err == nil {
			t.Fatalf("accepted cursor %q", bad)
		}
	}
}

func TestTodayUsesMexicoCity(t *testing.T) {
	// 03:00 UTC on Nov 15 is still Nov 14 in Mexico City (UTC-6).
	if got := Today(time.Date(2026, 11, 15, 3, 0, 0, 0, time.UTC)); got != "2026-11-14" {
		t.Fatalf("today: %s", got)
	}
}
