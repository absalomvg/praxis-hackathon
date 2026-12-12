package domain

import (
	"errors"
	"time"
)

// ErrInvalidGranularity means the requested bucket size is not day, week, or month.
var ErrInvalidGranularity = errors.New("invalid granularity")

// TrendBucket is one bar of the chart. Zero amounts stay in the series.
type TrendBucket struct {
	Start          string
	End            string
	CollectedCents int64
	PaidCount      int
	IssuedCents    int64
	IssuedCount    int
}

// Trend is the chart read model for one period.
type Trend struct {
	ContractorID string
	Period       Period
	Granularity  Granularity
	Buckets      []TrendBucket
}

// ResolveGranularity uses the request when it names a bucket size, otherwise the period length.
func ResolveGranularity(requested string, period Period) (Granularity, error) {
	switch Granularity(requested) {
	case "":
		return AutoGranularity(inclusiveDays(period.From, period.To)), nil
	case GranularityDay, GranularityWeek, GranularityMonth:
		return Granularity(requested), nil
	default:
		return "", ErrInvalidGranularity
	}
}

// BuildTrend fills every bucket in the period. Issued money is the charge amount on the day it
// was created. Collected money is the payment-event amount on the day it was recorded, so a
// partial payment counts on that day and not as the full charge.
func BuildTrend(contractorID string, period Period, granularity Granularity, charges []Charge, events []ActivityEvent) Trend {
	buckets := bucketsFor(period, granularity)
	index := func(day string) int {
		for i := range buckets {
			if day >= buckets[i].Start && day <= buckets[i].End {
				return i
			}
		}
		return -1
	}
	for _, charge := range charges {
		slot := index(DayOf(charge.CreatedAt))
		if slot < 0 {
			continue
		}
		buckets[slot].IssuedCents += charge.AmountCents
		buckets[slot].IssuedCount++
	}
	for _, event := range events {
		if event.Type != ActivityPaymentReceived {
			continue
		}
		slot := index(DayOf(event.OccurredAt))
		if slot < 0 {
			continue
		}
		buckets[slot].CollectedCents += event.AmountCents
		buckets[slot].PaidCount++
	}
	return Trend{ContractorID: contractorID, Period: period, Granularity: granularity, Buckets: buckets}
}

func bucketsFor(period Period, granularity Granularity) []TrendBucket {
	buckets := make([]TrendBucket, 0)
	cursor := period.From
	for cursor != "" && cursor <= period.To {
		end := cursor
		switch granularity {
		case GranularityWeek:
			end = shiftDay(weekStartMonday(cursor), 6)
		case GranularityMonth:
			end = monthEnd(cursor)
		}
		if end < cursor {
			end = cursor
		}
		if end > period.To {
			end = period.To
		}
		buckets = append(buckets, TrendBucket{Start: cursor, End: end})
		next := shiftDay(end, 1)
		if next <= cursor {
			break
		}
		cursor = next
	}
	return buckets
}

func weekStartMonday(day string) string {
	parsed, err := time.Parse(DateLayout, day)
	if err != nil {
		return day
	}
	weekday := int(parsed.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	return parsed.AddDate(0, 0, -(weekday - 1)).Format(DateLayout)
}

func monthEnd(day string) string {
	parsed, err := time.Parse(DateLayout, day)
	if err != nil {
		return day
	}
	return time.Date(parsed.Year(), parsed.Month()+1, 0, 0, 0, 0, 0, time.UTC).Format(DateLayout)
}
