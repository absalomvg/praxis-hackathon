package domain

import "testing"

func TestDayOfUsesMexicoCity(t *testing.T) {
	if got := DayOf("2026-11-15T02:00:00Z"); got != "2026-11-14" {
		t.Fatalf("still the 14th in Mexico City, got %s", got)
	}
	if got := DayOf("2026-11-15T06:00:00Z"); got != "2026-11-15" {
		t.Fatalf("midnight in Mexico City, got %s", got)
	}
}

func TestResolvePeriodDefaultsAndRejects(t *testing.T) {
	period, err := ResolvePeriod("", "", "2026-11-14")
	if err != nil || period.From != "2026-11-01" || period.To != "2026-11-14" {
		t.Fatalf("default month: %+v %v", period, err)
	}
	if _, err := ResolvePeriod("2026-11-20", "2026-11-01", "2026-11-14"); err != ErrPeriodInverted {
		t.Fatalf("inverted: %v", err)
	}
	if _, err := ResolvePeriod("2025-01-01", "2026-01-02", "2026-11-14"); err != ErrPeriodTooLong {
		t.Fatalf("too long: %v", err)
	}
}

func TestSummarizePeriodAndSnapshot(t *testing.T) {
	period := Period{From: "2026-11-01", To: "2026-11-14"}
	summary := Summarize(SummaryInput{
		ContractorID: "biz",
		Period:       period,
		Today:        "2026-11-14",
		GeneratedAt:  "2026-11-14T06:00:00-06:00",
		Charges: []Charge{
			paid("c1", "cu1", "Luis", PaymentMethodCoDi, 40000, "2026-11-01T18:00:00Z", "2026-11-02T18:00:00Z", 0, "2026-11-20"),
			paid("c2", "cu1", "Luis", PaymentMethodCash, 10000, "2026-11-10T18:00:00Z", "2026-11-12T18:00:00Z", 2, "2026-11-20"),
			paid("c3", "cu2", "Ana", PaymentMethodCoDi, 20000, "2026-10-01T18:00:00Z", "2026-10-20T18:00:00Z", 0, "2026-10-20"),
			pending("c4", "cu2", "Ana", 8000, "2026-11-05"),
			pending("c5", "cu2", "Ana", 5000, "2026-11-20"),
			pending("c6", "", "", 1000, "2026-11-01"),
			pendingAt("c7", "cu1", "Luis", 3000, "2026-11-03T18:00:00Z", "2026-11-30"),
			{ID: "c8", CustomerID: "cu1", Status: ChargeStatusCancelled, AmountCents: 700, CreatedAt: "2026-11-04T18:00:00Z"},
		},
		ActiveCustomers: 5,
		Plan:            PlanInfo{Name: PlanFree, Limit: FreePlanCustomerLimit},
		RemindersSent:   3,
	})

	if summary.CollectedCents != 50000 || summary.CollectedCount != 2 || summary.ChangePercent == nil || *summary.ChangePercent != 150 {
		t.Fatalf("collected: %d x%d change %v", summary.CollectedCents, summary.CollectedCount, summary.ChangePercent)
	}
	if summary.CollectionIssued != 4 || summary.CollectionPaid != 2 || summary.CollectionRatio == nil || *summary.CollectionRatio != 0.5 {
		t.Fatalf("collection: issued %d paid %d ratio %v", summary.CollectionIssued, summary.CollectionPaid, summary.CollectionRatio)
	}
	if summary.AverageDaysToPay == nil || *summary.AverageDaysToPay != 1.5 {
		t.Fatalf("average days: %v", summary.AverageDaysToPay)
	}
	if summary.PaidWithoutReminderRatio == nil || *summary.PaidWithoutReminderRatio != 0.5 || summary.RemindersSent != 3 {
		t.Fatalf("reminders: sent %d ratio %v", summary.RemindersSent, summary.PaidWithoutReminderRatio)
	}
	if summary.SavingsCents != 2018 {
		t.Fatalf("savings: %d", summary.SavingsCents)
	}
	if len(summary.PaymentMethods) != 5 || summary.PaymentMethods[0].AmountCents != 40000 || summary.PaymentMethods[0].Count != 1 ||
		summary.PaymentMethods[1].Count != 0 || summary.PaymentMethods[2].AmountCents != 10000 {
		t.Fatalf("methods: %+v", summary.PaymentMethods)
	}
	if summary.OutstandingCents != 17000 || summary.OutstandingCount != 4 || summary.OutstandingCustomers != 2 {
		t.Fatalf("outstanding: %d x%d customers %d", summary.OutstandingCents, summary.OutstandingCount, summary.OutstandingCustomers)
	}
	if summary.OverdueCents != 9000 || summary.OverdueCount != 2 || summary.OverdueCustomers != 1 ||
		summary.OldestDaysOverdue == nil || *summary.OldestDaysOverdue != 13 {
		t.Fatalf("overdue: %d x%d customers %d days %v", summary.OverdueCents, summary.OverdueCount, summary.OverdueCustomers, summary.OldestDaysOverdue)
	}
	if len(summary.TopDebtors) != 2 || summary.TopDebtors[0].CustomerID != "cu2" || summary.TopDebtors[0].AmountCents != 13000 ||
		summary.TopDebtors[0].OverdueCount != 1 || summary.TopDebtors[0].OldestDueDate != "2026-11-05" ||
		summary.TopDebtors[1].CustomerID != "cu1" || summary.TopDebtors[1].AmountCents != 3000 {
		t.Fatalf("debtors: %+v", summary.TopDebtors)
	}
	if summary.Plan != PlanFree || summary.PlanLimit != 5 || summary.ActiveCustomers != 5 {
		t.Fatalf("plan: %s limit %d active %d", summary.Plan, summary.PlanLimit, summary.ActiveCustomers)
	}
}

func TestSummarizeEmptyPeriodHasNullRates(t *testing.T) {
	summary := Summarize(SummaryInput{
		Period: Period{From: "2026-11-01", To: "2026-11-14"}, Today: "2026-11-14",
		Plan: PlanInfo{Name: PlanPro},
	})
	if summary.ChangePercent != nil || summary.CollectionRatio != nil || summary.AverageDaysToPay != nil || summary.PaidWithoutReminderRatio != nil {
		t.Fatalf("expected null rates, got change %v collection %v days %v reminders %v",
			summary.ChangePercent, summary.CollectionRatio, summary.AverageDaysToPay, summary.PaidWithoutReminderRatio)
	}
	if summary.PlanLimit != 0 || len(summary.TopDebtors) != 0 || len(summary.PaymentMethods) != 5 {
		t.Fatalf("pro unlimited: limit %d debtors %d methods %d", summary.PlanLimit, len(summary.TopDebtors), len(summary.PaymentMethods))
	}
}

func paid(id, customer, name string, method PaymentMethod, amount int64, created, paidAt string, reminders int, due string) Charge {
	return Charge{
		ID: id, CustomerID: customer, CustomerName: name, Status: ChargeStatusPaid, PaymentMethod: method,
		AmountCents: amount, CreatedAt: created, PaidAt: paidAt, ReminderCount: reminders, DueDate: due,
	}
}

func pending(id, customer, name string, amount int64, due string) Charge {
	return Charge{ID: id, CustomerID: customer, CustomerName: name, Status: ChargeStatusPending, AmountCents: amount, DueDate: due, CreatedAt: "2026-10-01T18:00:00Z"}
}

func pendingAt(id, customer, name string, amount int64, created, due string) Charge {
	charge := pending(id, customer, name, amount, due)
	charge.CreatedAt = created
	return charge
}
