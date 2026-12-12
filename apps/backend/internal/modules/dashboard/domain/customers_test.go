package domain

import "testing"

func TestCustomerRowsBalancesStandingAndSorts(t *testing.T) {
	today := "2026-11-15"
	customers := []Customer{{ID: "c1", Name: "José"}, {ID: "c2", Name: "Ana"}, {ID: "c3", Name: "Beto"}}
	charges := []Charge{
		{ID: "1", CustomerID: "c1", AmountCents: 1000, DueDate: "2026-11-10", Status: ChargeStatusPending},
		{ID: "2", CustomerID: "c1", AmountCents: 500, DueDate: "2026-11-01", Status: ChargeStatusPending},
		{ID: "3", CustomerID: "c1", AmountCents: 300, DueDate: "2026-11-30", Status: ChargeStatusPending},
		{ID: "4", CustomerID: "c2", AmountCents: 2000, DueDate: "2026-11-20", Status: ChargeStatusPending},
		{ID: "5", CustomerID: "c2", AmountCents: 900, Status: ChargeStatusPaid, PaidAt: "2026-11-02T10:00:00Z", PaymentMethod: PaymentMethodCoDi},
		{ID: "6", CustomerID: "c3", AmountCents: 400, Status: ChargeStatusPaid, PaidAt: "2026-11-05T10:00:00Z", PaymentMethod: PaymentMethodCash},
		{ID: "7", CustomerID: "c3", AmountCents: 100, Status: ChargeStatusCancelled},
		{ID: "8", AmountCents: 99999, DueDate: "2026-11-01", Status: ChargeStatusPending}, // walk-in: no row
	}
	page := QueryCustomers(customers, charges, CustomerQuery{Limit: 50}, today)
	if len(page.Rows) != 3 || page.Rows[0].Customer.ID != "c1" || page.Rows[1].Customer.ID != "c2" || page.Rows[2].Customer.ID != "c3" {
		t.Fatalf("default sort (overdue desc, outstanding desc): %+v", page.Rows)
	}
	jose := page.Rows[0]
	if jose.Standing != StandingOverdue || jose.OutstandingCents != 1800 || jose.OverdueCents != 1500 ||
		jose.OldestDueDate != "2026-11-01" || jose.NextDueDate != "2026-11-30" || jose.LastPayment != nil {
		t.Fatalf("josé: %+v", jose)
	}
	ana := page.Rows[1]
	if ana.Standing != StandingPending || ana.OutstandingCents != 2000 || ana.LastPayment == nil || ana.LastPayment.Method != PaymentMethodCoDi {
		t.Fatalf("ana: %+v", ana)
	}
	if page.Rows[2].Standing != StandingUpToDate || page.Counts != (StandingCount{All: 3, Overdue: 1, Pending: 1, UpToDate: 1}) {
		t.Fatalf("beto / counts: %+v %+v", page.Rows[2], page.Counts)
	}

	byName := QueryCustomers(customers, charges, CustomerQuery{Sort: CustomerSortName, Limit: 50}, today)
	if byName.Rows[0].Customer.Name != "Ana" || byName.Rows[2].Customer.Name != "José" {
		t.Fatalf("name sort: %+v", byName.Rows)
	}
	byPayment := QueryCustomers(customers, charges, CustomerQuery{Sort: CustomerSortLastPayment, Limit: 50}, today)
	if byPayment.Rows[0].Customer.ID != "c3" || byPayment.Rows[1].Customer.ID != "c2" || byPayment.Rows[2].Customer.ID != "c1" {
		t.Fatalf("last payment sort (never paid last): %+v", byPayment.Rows)
	}
	overdueTab := QueryCustomers(customers, charges, CustomerQuery{Standing: StandingOverdue, Search: "jose", Limit: 50}, today)
	if len(overdueTab.Rows) != 1 || overdueTab.Counts.All != 1 {
		t.Fatalf("tab + search: %+v", overdueTab)
	}
}

func TestCustomerTotalsAverageDaysToPay(t *testing.T) {
	totals := NewCustomerTotals([]Charge{
		{Status: ChargeStatusPaid, AmountCents: 100, CreatedAt: "2026-11-01T00:00:00Z", PaidAt: "2026-11-03T00:00:00Z"},
		{Status: ChargeStatusPaid, AmountCents: 200, CreatedAt: "2026-11-01T00:00:00Z", PaidAt: "2026-11-05T00:00:00Z"},
		{Status: ChargeStatusPending, AmountCents: 999},
	})
	if totals.PaidCents != 300 || totals.PaidCount != 2 || totals.AverageDaysToPay == nil || *totals.AverageDaysToPay != 3 {
		t.Fatalf("totals: %+v", totals)
	}
	if empty := NewCustomerTotals(nil); empty.AverageDaysToPay != nil || empty.PaidCount != 0 {
		t.Fatalf("no payments: %+v", empty)
	}
}
