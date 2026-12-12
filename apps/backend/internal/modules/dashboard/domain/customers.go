package domain

import (
	"sort"
	"strings"
	"time"
)

// CustomerRow answers "who owes me" for one customer, as of today.
type CustomerRow struct {
	Customer         Customer
	Standing         Standing
	OutstandingCents int64
	OverdueCents     int64
	LastPayment      *Payment
	NextDueDate      string
	OldestDueDate    string
}

// Payment is the latest paid charge of a customer.
type Payment struct {
	AmountCents int64
	PaidAt      string
	Method      PaymentMethod
}

// CustomerQuery filters, orders and pages the customers table.
type CustomerQuery struct {
	Standing Standing
	Search   string
	Sort     CustomerSort
	Limit    int
	Offset   int
}

// StandingCount feeds the tabs: it honors search but not standing or paging.
type StandingCount struct {
	All, Overdue, Pending, UpToDate int
}

// CustomersPage is one page of the customers table.
type CustomersPage struct {
	Rows       []CustomerRow
	Counts     StandingCount
	NextOffset int
	HasNext    bool
}

// NewCustomerRow derives balances and standing from the customer's charges.
func NewCustomerRow(customer Customer, charges []Charge, today string) CustomerRow {
	row := CustomerRow{Customer: customer, Standing: StandingUpToDate}
	for _, charge := range charges {
		switch charge.Status {
		case ChargeStatusPending:
			row.OutstandingCents += charge.AmountCents
			if Overdue(charge, today) {
				row.OverdueCents += charge.AmountCents
				if row.OldestDueDate == "" || charge.DueDate < row.OldestDueDate {
					row.OldestDueDate = charge.DueDate
				}
			} else if charge.DueDate != "" && (row.NextDueDate == "" || charge.DueDate < row.NextDueDate) {
				row.NextDueDate = charge.DueDate
			}
		case ChargeStatusPaid:
			if row.LastPayment == nil || charge.PaidAt > row.LastPayment.PaidAt {
				row.LastPayment = &Payment{AmountCents: charge.AmountCents, PaidAt: charge.PaidAt, Method: charge.PaymentMethod}
			}
		}
	}
	switch {
	case row.OverdueCents > 0:
		row.Standing = StandingOverdue
	case row.OutstandingCents > 0:
		row.Standing = StandingPending
	}
	return row
}

// QueryCustomers builds the rows of the active customers and filters, sorts and pages them.
// Charges without a stored customer (walk-in) are not part of any row.
func QueryCustomers(customers []Customer, charges []Charge, query CustomerQuery, today string) CustomersPage {
	byCustomer := map[string][]Charge{}
	for _, charge := range charges {
		if charge.CustomerID != "" {
			byCustomer[charge.CustomerID] = append(byCustomer[charge.CustomerID], charge)
		}
	}
	search := fold(query.Search)
	page := CustomersPage{}
	rows := make([]CustomerRow, 0, len(customers))
	for _, customer := range customers {
		if search != "" && !strings.Contains(fold(customer.Name), search) {
			continue
		}
		row := NewCustomerRow(customer, byCustomer[customer.ID], today)
		page.Counts.All++
		switch row.Standing {
		case StandingOverdue:
			page.Counts.Overdue++
		case StandingPending:
			page.Counts.Pending++
		default:
			page.Counts.UpToDate++
		}
		if query.Standing == "" || row.Standing == query.Standing {
			rows = append(rows, row)
		}
	}
	sortCustomers(rows, query.Sort)
	page.Rows, page.NextOffset, page.HasNext = slicePage(rows, query.Offset, query.Limit)
	return page
}

func sortCustomers(rows []CustomerRow, order CustomerSort) {
	sort.SliceStable(rows, func(i, j int) bool {
		left, right := rows[i], rows[j]
		byName := fold(left.Customer.Name) < fold(right.Customer.Name)
		switch order {
		case CustomerSortName:
			return byName
		case CustomerSortLastPayment:
			if (left.LastPayment == nil) != (right.LastPayment == nil) {
				return right.LastPayment == nil
			}
			if left.LastPayment != nil && left.LastPayment.PaidAt != right.LastPayment.PaidAt {
				return left.LastPayment.PaidAt > right.LastPayment.PaidAt
			}
			return byName
		default: // CustomerSortOverdue
			if left.OverdueCents != right.OverdueCents {
				return left.OverdueCents > right.OverdueCents
			}
			if left.OutstandingCents != right.OutstandingCents {
				return left.OutstandingCents > right.OutstandingCents
			}
			return byName
		}
	})
}

// CustomerTotals summarizes what a customer has paid.
type CustomerTotals struct {
	PaidCents int64
	PaidCount int
	// AverageDaysToPay is the mean of (paidAt - createdAt) in days; nil when nothing was paid.
	AverageDaysToPay *float64
}

// NewCustomerTotals sums the paid charges of a customer.
func NewCustomerTotals(charges []Charge) CustomerTotals {
	totals := CustomerTotals{}
	var days float64
	measured := 0
	for _, charge := range charges {
		if charge.Status != ChargeStatusPaid {
			continue
		}
		totals.PaidCents += charge.AmountCents
		totals.PaidCount++
		if elapsed, ok := daysBetween(charge.CreatedAt, charge.PaidAt); ok {
			days += elapsed
			measured++
		}
	}
	if measured > 0 {
		average := days / float64(measured)
		totals.AverageDaysToPay = &average
	}
	return totals
}

// NewestFirst orders a customer's history.
func NewestFirst(charges []Charge) []Charge {
	ordered := append([]Charge(nil), charges...)
	sortCharges(ordered, ChargeSortCreated)
	return ordered
}

// PageCharges slices a history the same way as every other list.
func PageCharges(charges []Charge, offset, limit int) ([]Charge, int, bool) {
	return slicePage(charges, offset, limit)
}

func daysBetween(from, to string) (float64, bool) {
	start, err := time.Parse(time.RFC3339Nano, from)
	if err != nil {
		return 0, false
	}
	end, err := time.Parse(time.RFC3339Nano, to)
	if err != nil || end.Before(start) {
		return 0, false
	}
	return end.Sub(start).Hours() / 24, true
}
