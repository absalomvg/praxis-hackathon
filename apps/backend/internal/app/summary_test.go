package app

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestDashboardSummaryDefaultsToTheCurrentMonth(t *testing.T) {
	harness := newChargeHarness(t)
	path := "/api/contractors/" + harness.vendor + "/dashboard/summary"

	if anon := doJSON(harness.handler, http.MethodGet, path, nil, nil); anon.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous: %d %s", anon.Code, anon.Body)
	}
	inverted := doJSON(harness.handler, http.MethodGet, path+"?from=2026-12-01&to=2026-11-01", nil, harness.cookie)
	if inverted.Code != http.StatusBadRequest {
		t.Fatalf("inverted range: %d %s", inverted.Code, inverted.Body)
	}

	response := doJSON(harness.handler, http.MethodGet, path, nil, harness.cookie)
	if response.Code != http.StatusOK {
		t.Fatalf("summary: %d %s", response.Code, response.Body)
	}
	var body struct {
		Period      struct{ From, To, Timezone string }
		Currency    string
		GeneratedAt string
		Collected   struct {
			AmountCents   int64
			Count         int
			ChangePercent *float64
		}
		CollectionRate struct {
			Ratio       *float64
			IssuedCount int
		}
		PaymentMethods []struct {
			Method string
			Count  int
		}
		Customers struct {
			Active int
			Plan   string
			Limit  *int
		}
		TopDebtors        []any
		CommissionSavings struct {
			AmountCents int64
			Assumption  struct {
				FeeRate       float64
				FixedFeeCents int64
			}
		}
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Period.From != "2026-11-01" || body.Period.To != "2026-11-14" || body.Period.Timezone != "America/Mexico_City" || body.Currency != "MXN" {
		t.Fatalf("period: %+v %s", body.Period, body.Currency)
	}
	if body.GeneratedAt != "2026-11-14T06:00:00-06:00" {
		t.Fatalf("generatedAt: %s", body.GeneratedAt)
	}
	if body.Collected.Count != 0 || body.Collected.ChangePercent != nil || body.CollectionRate.Ratio != nil || body.CollectionRate.IssuedCount != 0 {
		t.Fatalf("empty period figures: collected %+v rate %+v", body.Collected, body.CollectionRate)
	}
	if len(body.PaymentMethods) != 5 || body.PaymentMethods[0].Method != "codi" || body.PaymentMethods[0].Count != 0 {
		t.Fatalf("methods: %+v", body.PaymentMethods)
	}
	if body.Customers.Active != 1 || body.Customers.Plan != "free" || body.Customers.Limit == nil || *body.Customers.Limit != 5 {
		t.Fatalf("customers: %+v", body.Customers)
	}
	if body.TopDebtors == nil || len(body.TopDebtors) != 0 || body.CommissionSavings.AmountCents != 0 || body.CommissionSavings.Assumption.FeeRate != 0.036 {
		t.Fatalf("debtors %v savings %+v", body.TopDebtors, body.CommissionSavings)
	}
}
