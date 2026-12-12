package domain

import (
	"encoding/base64"
	"errors"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Timezone resolves day boundaries, "today" and default periods.
const Timezone = "America/Mexico_City"

// DateLayout is the format of date params and fields (inclusive days).
const DateLayout = "2006-01-02"

// ErrInvalidCursor is returned for a cursor this build did not issue.
var ErrInvalidCursor = errors.New("invalid cursor")

// MaxPeriodDays is the largest accepted from..to range.
const MaxPeriodDays = 366

// Today is the calendar day of now in Timezone.
func Today(now time.Time) string {
	return now.In(zone()).Format(DateLayout)
}

// DayOf is the calendar day of an RFC3339 instant in Timezone. Empty when it cannot be read.
func DayOf(instant string) string {
	if instant == "" {
		return ""
	}
	parsed, err := time.Parse(time.RFC3339Nano, instant)
	if err != nil {
		parsed, err = time.Parse(time.RFC3339, instant)
		if err != nil {
			return ""
		}
	}
	return parsed.In(zone()).Format(DateLayout)
}

func zone() *time.Location {
	location, err := time.LoadLocation(Timezone)
	if err != nil {
		return time.FixedZone(Timezone, -6*60*60)
	}
	return location
}

// Overdue reports whether a charge is pending past its due date. Charges without a due date
// are never overdue.
// Remainder is what the customer still owes. A paid charge has none.
func Remainder(charge Charge) int64 {
	if charge.PaidCents <= 0 {
		return charge.AmountCents
	}
	if charge.PaidCents >= charge.AmountCents {
		return 0
	}
	return charge.AmountCents - charge.PaidCents
}

func hasTag(tags []string, tag string) bool {
	tag = strings.ToLower(strings.TrimSpace(tag))
	for _, item := range tags {
		if item == tag {
			return true
		}
	}
	return false
}

func Overdue(charge Charge, today string) bool {
	return charge.Status == ChargeStatusPending && charge.DueDate != "" && charge.DueDate < today
}

// ChargeQuery filters, orders and pages the charges table.
type ChargeQuery struct {
	Status     ChargeStatus
	Overdue    *bool
	CustomerID string
	Tag        string
	Search     string
	From       string
	To         string
	Sort       ChargeSort
	Limit      int
	Offset     int
}

// ChargesPage is one page of the charges table plus totals over every match.
type ChargesPage struct {
	Charges     []Charge
	Count       int
	AmountCents int64
	NextOffset  int
	HasNext     bool
}

// QueryCharges filters, sorts and pages the charges as of today.
func QueryCharges(charges []Charge, query ChargeQuery, today string) ChargesPage {
	matches := make([]Charge, 0, len(charges))
	search := fold(query.Search)
	for _, charge := range charges {
		if query.Status != "" && charge.Status != query.Status {
			continue
		}
		if query.Overdue != nil && Overdue(charge, today) != *query.Overdue {
			continue
		}
		if query.CustomerID != "" && charge.CustomerID != query.CustomerID {
			continue
		}
		if query.Tag != "" && !hasTag(charge.Tags, query.Tag) {
			continue
		}
		if search != "" && !strings.Contains(fold(charge.Concept), search) && !strings.Contains(fold(charge.CustomerName), search) {
			continue
		}
		if query.From != "" && (charge.DueDate == "" || charge.DueDate < query.From) {
			continue
		}
		if query.To != "" && (charge.DueDate == "" || charge.DueDate > query.To) {
			continue
		}
		matches = append(matches, charge)
	}
	sortCharges(matches, query.Sort)
	page := ChargesPage{Count: len(matches)}
	for _, charge := range matches {
		page.AmountCents += charge.AmountCents
	}
	page.Charges, page.NextOffset, page.HasNext = slicePage(matches, query.Offset, query.Limit)
	return page
}

func sortCharges(charges []Charge, order ChargeSort) {
	sort.SliceStable(charges, func(i, j int) bool {
		left, right := charges[i], charges[j]
		switch order {
		case ChargeSortCreated:
			return left.CreatedAt > right.CreatedAt
		case ChargeSortAmount:
			if left.AmountCents != right.AmountCents {
				return left.AmountCents > right.AmountCents
			}
			return left.CreatedAt > right.CreatedAt
		default: // ChargeSortDueDate: most urgent first; no due date last; then newest.
			if (left.DueDate == "") != (right.DueDate == "") {
				return right.DueDate == ""
			}
			if left.DueDate != right.DueDate {
				return left.DueDate < right.DueDate
			}
			return left.CreatedAt > right.CreatedAt
		}
	})
}

// slicePage returns items[offset:offset+limit] and where the next page starts.
func slicePage[T any](items []T, offset, limit int) ([]T, int, bool) {
	if offset >= len(items) {
		return []T{}, 0, false
	}
	end := offset + limit
	if end >= len(items) {
		return items[offset:], 0, false
	}
	return items[offset:end], end, true
}

// EncodeCursor makes the opaque nextCursor of an offset-based page.
func EncodeCursor(offset int) string {
	return base64.RawURLEncoding.EncodeToString([]byte("o:" + strconv.Itoa(offset)))
}

// DecodeCursor reads a cursor made by EncodeCursor; "" is the first page.
func DecodeCursor(cursor string) (int, error) {
	if cursor == "" {
		return 0, nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil || !strings.HasPrefix(string(raw), "o:") {
		return 0, ErrInvalidCursor
	}
	offset, err := strconv.Atoi(strings.TrimPrefix(string(raw), "o:"))
	if err != nil || offset < 0 {
		return 0, ErrInvalidCursor
	}
	return offset, nil
}

var accents = strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n")

// fold makes text comparable ignoring case and Spanish accents.
func fold(text string) string {
	return accents.Replace(strings.ToLower(strings.TrimSpace(text)))
}
