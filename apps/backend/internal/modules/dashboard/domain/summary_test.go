package domain

import "testing"

func TestAutoGranularity(t *testing.T) {
	for _, test := range []struct {
		days int
		want Granularity
	}{{1, GranularityDay}, {MaxDailyBuckets, GranularityDay}, {MaxDailyBuckets + 1, GranularityWeek}, {MaxWeeklyBucketsDays, GranularityWeek}, {MaxWeeklyBucketsDays + 1, GranularityMonth}} {
		if got := AutoGranularity(test.days); got != test.want {
			t.Errorf("%d days: want %s, got %s", test.days, test.want, got)
		}
	}
}

func TestIsManual(t *testing.T) {
	for _, method := range ManualPaymentMethods {
		if !method.IsManual() {
			t.Errorf("%s should be manual", method)
		}
	}
	if PaymentMethodCoDi.IsManual() || PaymentMethodCard.IsManual() {
		t.Error("pey methods must not be manual")
	}
}
