package domain

import "testing"

func TestTrendKeepsZeroBucketsAndCountsAPartialOnTheEventDay(t *testing.T) {
	period := Period{From: "2026-11-01", To: "2026-11-03"}
	charges := []Charge{
		{ID: "a", AmountCents: 10_000, CreatedAt: "2026-11-01T18:00:00Z"},
		{ID: "b", AmountCents: 4_000, CreatedAt: "2026-11-03T18:00:00Z"},
	}
	events := []ActivityEvent{
		{ID: "pay-partial", Type: ActivityPaymentReceived, OccurredAt: "2026-11-03T20:00:00Z", AmountCents: 1_500, ChargeID: "a"},
		{ID: "created", Type: ActivityChargeCreated, OccurredAt: "2026-11-01T18:00:00Z", AmountCents: 10_000, ChargeID: "a"},
	}
	trend := BuildTrend("vendor", period, GranularityDay, charges, events)
	if len(trend.Buckets) != 3 {
		t.Fatalf("buckets: %+v", trend.Buckets)
	}
	zero := trend.Buckets[1]
	if zero.Start != "2026-11-02" || zero.CollectedCents != 0 || zero.IssuedCents != 0 || zero.PaidCount != 0 || zero.IssuedCount != 0 {
		t.Fatalf("zero bucket: %+v", zero)
	}
	first := trend.Buckets[0]
	if first.IssuedCents != 10_000 || first.IssuedCount != 1 || first.CollectedCents != 0 {
		t.Fatalf("issued day: %+v", first)
	}
	last := trend.Buckets[2]
	if last.IssuedCents != 4_000 || last.CollectedCents != 1_500 || last.PaidCount != 1 {
		t.Fatalf("partial on the event day: %+v", last)
	}
}

func TestWeekBucketsStartOnMondayAndClipToThePeriod(t *testing.T) {
	period := Period{From: "2026-11-04", To: "2026-11-15"}
	granularity, err := ResolveGranularity("", period)
	if err != nil || granularity != GranularityDay {
		t.Fatalf("short period granularity: %s %v", granularity, err)
	}
	trend := BuildTrend("vendor", period, GranularityWeek, nil, nil)
	if len(trend.Buckets) != 2 || trend.Buckets[0].Start != "2026-11-04" || trend.Buckets[0].End != "2026-11-08" ||
		trend.Buckets[1].Start != "2026-11-09" || trend.Buckets[1].End != "2026-11-15" {
		t.Fatalf("weeks: %+v", trend.Buckets)
	}
}
