package domain

import (
	"contractors-platform/backend/internal/modules/clients/definitions"
	"testing"
)

func TestCompanyWithoutLegalNameIsRejected(t *testing.T) {
	_, fieldErrors := BuildDashboard("vendor-1", Input{
		EntityType: "company", Name: "Luis", Phone: "5551234567", Email: "luis@example.com",
	})
	if fieldErrors[PhoneField()] != "" || fieldErrors["legalName"] == "" {
		t.Fatalf("errors: %v", fieldErrors)
	}
}

func TestRFCShapeFailsClosed(t *testing.T) {
	_, fieldErrors := BuildDashboard("vendor-1", Input{
		EntityType: "individual", Name: "Luis", Phone: "5551234567", Email: "luis@example.com", RFC: "NO",
	})
	if fieldErrors["rfc"] == "" {
		t.Fatal("accepted a short rfc")
	}
	client, fieldErrors := BuildDashboard("vendor-1", Input{
		EntityType: "company", Name: "Luis", Phone: "5551234567", Email: "luis@example.com",
		LegalName: "Abarrotes", RFC: "aaa010101aaa",
	})
	if len(fieldErrors) != 0 || client.RFC != "AAA010101AAA" {
		t.Fatalf("rfc: %+v %v", client, fieldErrors)
	}
}

func TestTenDigitPhoneMatchesStoredCountryCode(t *testing.T) {
	if !SamePhone("+52 555 123 4567", "5551234567") {
		t.Fatal("10 digits did not match the onboarding phone")
	}
	if PhoneKey("+52 555 123 4567") != "5551234567" {
		t.Fatalf("key: %s", PhoneKey("+52 555 123 4567"))
	}
	client, fieldErrors := BuildFirst("vendor-1", "Luis", "+52 555 123 4567", "luis@example.com")
	if len(fieldErrors) != 0 || client.EntityType != "individual" || client.Phone != "+52 555 123 4567" || client.LegalName != "" || client.PhoneKey != "5551234567" {
		t.Fatalf("first: %+v %v", client, fieldErrors)
	}
}

func TestSecondDashboardPhoneCollidesOnTheSameKey(t *testing.T) {
	first, _ := BuildFirst("vendor-1", "Luis", "+52 555 123 4567", "luis@example.com")
	second, fieldErrors := BuildDashboard("vendor-1", Input{EntityType: "individual", Name: "Ana", Phone: "55 5123 4567", Email: "ana@example.com"})
	if len(fieldErrors) != 0 || first.PhoneKey == "" || first.PhoneKey != second.PhoneKey {
		t.Fatalf("keys: %s %s %v", first.PhoneKey, second.PhoneKey, fieldErrors)
	}
}

func TestFirstClientPhoneUsesTheOnboardingRuleAndMessage(t *testing.T) {
	if first, fieldErrors := BuildFirst("vendor-1", "Luis", "5551234", "luis@example.com"); len(fieldErrors) != 0 || first.Phone == "" {
		t.Fatalf("7 digits must pass on onboarding: %+v %v", first, fieldErrors)
	}
	if _, fieldErrors := BuildFirst("vendor-1", "Luis", "123", "luis@example.com"); fieldErrors[definitions.FieldPhone] != definitions.MessagePhoneOnboarding {
		t.Fatalf("short onboarding phone: %v", fieldErrors)
	}
	if _, fieldErrors := BuildDashboard("vendor-1", Input{EntityType: definitions.EntityIndividual, Name: "Ana", Phone: "5551234", Email: "ana@example.com"}); fieldErrors[definitions.FieldPhone] != definitions.MessagePhone {
		t.Fatalf("dashboard keeps the 10-digit rule: %v", fieldErrors)
	}
}

func TestListStatusFilter(t *testing.T) {
	active := Client{ID: "a"}
	archived := Client{ID: "b", ArchivedAt: "2026-12-01T00:00:00Z"}
	all := []Client{active, archived}
	for raw, want := range map[string][]string{"": {"a"}, "active": {"a"}, "archived": {"b"}, "all": {"a", "b"}} {
		status, ok := ParseListStatus(raw)
		if !ok {
			t.Fatalf("%q rejected", raw)
		}
		got := status.Filter(all)
		if len(got) != len(want) {
			t.Fatalf("%q: %+v", raw, got)
		}
		for i := range want {
			if got[i].ID != want[i] {
				t.Fatalf("%q: %+v", raw, got)
			}
		}
	}
	if _, ok := ParseListStatus("deleted"); ok {
		t.Fatal("unknown status accepted")
	}
}
