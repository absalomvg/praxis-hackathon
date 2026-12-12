package domain

import (
	"contractors-platform/backend/internal/modules/onboarding/definitions"
	"encoding/json"
	"strings"
	"testing"
)

func TestViewNeverExposesTheFullCLABEOrBankAccountID(t *testing.T) {
	user := User{
		ID: "vendor-1", Name: "Ana", CLABE: "002010077777777771",
		BankAccountID: "pey-bank-1", CodiStatus: definitions.CodiActive,
	}
	body, err := json.Marshal(View(user))
	if err != nil {
		t.Fatal(err)
	}
	text := string(body)
	if strings.Contains(text, user.CLABE) || strings.Contains(text, user.BankAccountID) {
		t.Fatalf("view leaks sensitive data: %s", text)
	}
	var payload map[string]any
	_ = json.Unmarshal(body, &payload)
	if _, exists := payload["clabe"]; exists {
		t.Fatalf("view still has clabe: %s", text)
	}
	if payload["clabeLast4"] != "7771" || payload["codiStatus"] != definitions.CodiActive || payload["bankReady"] != true {
		t.Fatalf("view: %s", text)
	}
}

func TestViewReadiness(t *testing.T) {
	cases := []struct {
		name   string
		user   User
		status string
		ready  bool
		last4  string
	}{
		{"without CLABE", User{}, definitions.CodiNotRegistered, false, ""},
		{"registration pending", User{CLABE: "002010077777777771", BankAccountID: "b", CodiStatus: definitions.CodiPending}, definitions.CodiPending, false, "7771"},
		{"active without bank id", User{CLABE: "002010077777777771", CodiStatus: definitions.CodiActive}, definitions.CodiActive, false, "7771"},
		{"active", User{CLABE: "002010077777777771", BankAccountID: "b", CodiStatus: definitions.CodiActive}, definitions.CodiActive, true, "7771"},
	}
	for _, c := range cases {
		view := View(c.user)
		if view.CodiStatus != c.status || view.BankReady != c.ready || view.ClabeLast4 != c.last4 {
			t.Errorf("%s: %+v", c.name, view)
		}
	}
}
