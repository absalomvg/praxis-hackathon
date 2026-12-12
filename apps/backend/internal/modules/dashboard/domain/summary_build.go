package domain

import (
	"errors"
	"math"
	"sort"
	"time"
)

// Period is an inclusive range of calendar days in Timezone.
type Period struct {
	From string
	To   string
}

// ErrPeriodInverted means from is after to.
var ErrPeriodInverted = errors.New("period inverted")

// ErrPeriodTooLong means the range is longer than MaxPeriodDays.
var ErrPeriodTooLong = errors.New("period too long")

// ResolvePeriod applies the summary defaults: the current month through today.
// An empty from or to is filled in. Both empty uses today.
func ResolvePeriod(from, to, today string) (Period, error) {
	if to == "" {
		to = today
	}
	if from == "" {
		from = monthStart(to)
	}
	if from > to {
		return Period{}, ErrPeriodInverted
	}
	if inclusiveDays(from, to) > MaxPeriodDays {
		return Period{}, ErrPeriodTooLong
	}
	return Period{From: from, To: to}, nil
}

// SummaryInput is everything the summary computes from. The dashboard does not store it.
type SummaryInput struct {
	ContractorID    string
	Period          Period
	Today           string
	GeneratedAt     string
	Charges         []Charge
	ActiveCustomers int
	Plan            PlanInfo
	RemindersSent   int
}

// MethodTotal is one row of the payment-method breakdown.
type MethodTotal struct {
	Method      PaymentMethod
	AmountCents int64
	Count       int
}

// Debtor is one row of the top-debtors list.
type Debtor struct {
	CustomerID    string
	Name          string
	AmountCents   int64
	OverdueCount  int
	OldestDueDate string
}

// Summary is the KPI read model. Nil pointers are JSON null.
type Summary struct {
	ContractorID             string
	Period                   Period
	GeneratedAt              string
	CollectedCents           int64
	CollectedCount           int
	ChangePercent            *float64
	OutstandingCents         int64
	OutstandingCount         int
	OutstandingCustomers     int
	OverdueCents             int64
	OverdueCount             int
	OverdueCustomers         int
	OldestDaysOverdue        *int
	CollectionRatio          *float64
	CollectionPaid           int
	CollectionIssued         int
	AverageDaysToPay         *float64
	RemindersSent            int
	PaidWithoutReminderRatio *float64
	SavingsCents             int64
	PaymentMethods           []MethodTotal
	ActiveCustomers          int
	Plan                     Plan
	PlanLimit                int
	TopDebtors               []Debtor
}

// methodOrder is the paymentMethods list: one entry per method, zeros included.
var methodOrder = []PaymentMethod{
	PaymentMethodCoDi, PaymentMethodCard, PaymentMethodCash, PaymentMethodTransfer, PaymentMethodOther,
}

// Summarize computes the KPI cards. Period figures use input.Period. Snapshot figures use input.Today.
func Summarize(input SummaryInput) Summary {
	previous := previousPeriod(input.Period)
	var collected, previousCollected int64
	var collectedCount int
	var issued, issuedPaid int
	var daysToPay int
	var paidWithoutReminder int
	methods := map[PaymentMethod]MethodTotal{}
	var savings int64

	var outstanding, overdue money
	outstandingCustomers := map[string]struct{}{}
	overdueCustomers := map[string]struct{}{}
	var oldestDue string
	debtors := map[string]*Debtor{}

	for _, charge := range input.Charges {
		paidDay := DayOf(charge.PaidAt)
		issuedDay := DayOf(charge.CreatedAt)
		if charge.Status == ChargeStatusPaid && within(paidDay, input.Period) {
			collected += charge.AmountCents
			collectedCount++
			if charge.ReminderCount == 0 {
				paidWithoutReminder++
			}
			daysToPay += daySpan(issuedDay, paidDay)
			if total, known := methods[charge.PaymentMethod]; known || isSummaryMethod(charge.PaymentMethod) {
				total.Method = charge.PaymentMethod
				total.AmountCents += charge.AmountCents
				total.Count++
				methods[charge.PaymentMethod] = total
			}
			if charge.PaymentMethod == PaymentMethodCoDi {
				savings += cardFeeCents(charge.AmountCents)
			}
		}
		if charge.Status == ChargeStatusPaid && within(paidDay, previous) {
			previousCollected += charge.AmountCents
		}
		if within(issuedDay, input.Period) {
			issued++
			if charge.Status == ChargeStatusPaid {
				issuedPaid++
			}
		}
		if charge.Status != ChargeStatusPending {
			continue
		}
		outstanding.Amount += charge.AmountCents
		outstanding.Count++
		if charge.CustomerID != "" {
			outstandingCustomers[charge.CustomerID] = struct{}{}
			row := debtors[charge.CustomerID]
			if row == nil {
				row = &Debtor{CustomerID: charge.CustomerID, Name: charge.CustomerName}
				debtors[charge.CustomerID] = row
			}
			row.AmountCents += charge.AmountCents
			if charge.DueDate != "" && (row.OldestDueDate == "" || charge.DueDate < row.OldestDueDate) {
				row.OldestDueDate = charge.DueDate
			}
		}
		if !Overdue(charge, input.Today) {
			continue
		}
		overdue.Amount += charge.AmountCents
		overdue.Count++
		if charge.DueDate != "" && (oldestDue == "" || charge.DueDate < oldestDue) {
			oldestDue = charge.DueDate
		}
		if charge.CustomerID != "" {
			overdueCustomers[charge.CustomerID] = struct{}{}
			if row := debtors[charge.CustomerID]; row != nil {
				row.OverdueCount++
			}
		}
	}

	breakdown := make([]MethodTotal, 0, len(methodOrder))
	for _, method := range methodOrder {
		total := methods[method]
		total.Method = method
		breakdown = append(breakdown, total)
	}

	summary := Summary{
		ContractorID:         input.ContractorID,
		Period:               input.Period,
		GeneratedAt:          input.GeneratedAt,
		CollectedCents:       collected,
		CollectedCount:       collectedCount,
		ChangePercent:        changePercent(collected, previousCollected),
		OutstandingCents:     outstanding.Amount,
		OutstandingCount:     outstanding.Count,
		OutstandingCustomers: len(outstandingCustomers),
		OverdueCents:         overdue.Amount,
		OverdueCount:         overdue.Count,
		OverdueCustomers:     len(overdueCustomers),
		CollectionPaid:       issuedPaid,
		CollectionIssued:     issued,
		RemindersSent:        input.RemindersSent,
		SavingsCents:         savings,
		PaymentMethods:       breakdown,
		ActiveCustomers:      input.ActiveCustomers,
		Plan:                 input.Plan.Name,
		PlanLimit:            input.Plan.Limit,
		TopDebtors:           topDebtors(debtors),
	}
	if issued > 0 {
		ratio := float64(issuedPaid) / float64(issued)
		summary.CollectionRatio = &ratio
	}
	if collectedCount > 0 {
		average := round1(float64(daysToPay) / float64(collectedCount))
		summary.AverageDaysToPay = &average
		ratio := float64(paidWithoutReminder) / float64(collectedCount)
		summary.PaidWithoutReminderRatio = &ratio
	}
	if oldestDue != "" {
		days := daySpan(oldestDue, input.Today)
		summary.OldestDaysOverdue = &days
	}
	return summary
}

type money struct {
	Amount int64
	Count  int
}

func topDebtors(rows map[string]*Debtor) []Debtor {
	list := make([]Debtor, 0, len(rows))
	for _, row := range rows {
		list = append(list, *row)
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].AmountCents != list[j].AmountCents {
			return list[i].AmountCents > list[j].AmountCents
		}
		return dueKey(list[i].OldestDueDate) < dueKey(list[j].OldestDueDate)
	})
	if len(list) > MaxTopDebtors {
		list = list[:MaxTopDebtors]
	}
	return list
}

func dueKey(day string) string {
	if day == "" {
		return "9999-99-99"
	}
	return day
}

func isSummaryMethod(method PaymentMethod) bool {
	for _, candidate := range methodOrder {
		if method == candidate {
			return true
		}
	}
	return false
}

func changePercent(current, previous int64) *float64 {
	if previous == 0 {
		return nil
	}
	value := round1((float64(current-previous) / float64(previous)) * 100)
	return &value
}

func cardFeeCents(amountCents int64) int64 {
	raw := (float64(amountCents)*CardFeeRate + float64(CardFixedFeeCents)) * (1 + CardFeeVATRate)
	return int64(math.Round(raw))
}

func round1(value float64) float64 {
	return math.Round(value*10) / 10
}

func within(day string, period Period) bool {
	return day != "" && day >= period.From && day <= period.To
}

func previousPeriod(period Period) Period {
	days := inclusiveDays(period.From, period.To)
	to := shiftDay(period.From, -1)
	return Period{From: shiftDay(to, -(days - 1)), To: to}
}

func inclusiveDays(from, to string) int {
	start, _ := time.Parse(DateLayout, from)
	end, _ := time.Parse(DateLayout, to)
	return int(end.Sub(start).Hours()/24) + 1
}

func shiftDay(day string, days int) string {
	parsed, _ := time.Parse(DateLayout, day)
	return parsed.AddDate(0, 0, days).Format(DateLayout)
}

func monthStart(day string) string {
	parsed, err := time.Parse(DateLayout, day)
	if err != nil {
		return day
	}
	return time.Date(parsed.Year(), parsed.Month(), 1, 0, 0, 0, 0, time.UTC).Format(DateLayout)
}

func daySpan(from, to string) int {
	if from == "" || to == "" || to < from {
		return 0
	}
	start, _ := time.Parse(DateLayout, from)
	end, _ := time.Parse(DateLayout, to)
	return int(end.Sub(start).Hours() / 24)
}
