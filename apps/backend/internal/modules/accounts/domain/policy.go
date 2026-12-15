package domain

import "strings"

// Policy controls authentication enforcement and demo conveniences.
type Policy struct {
	RequireEmailVerification bool
	Lockout                  bool
	PINResetRequiresCode     bool
	DemoAccount              bool
	ExposeCodes              bool
}

// StrictPolicy enforces email verification, login lockout, and email-code PIN recovery.
func StrictPolicy() Policy {
	return Policy{
		RequireEmailVerification: true,
		Lockout:                  true,
		PINResetRequiresCode:     true,
		DemoAccount:              false,
		ExposeCodes:              false,
	}
}

// DemoPolicy relaxes verification, lockout, and PIN recovery for tests.
// It does not seed an account or enable passwordless login.
func DemoPolicy() Policy {
	return Policy{
		RequireEmailVerification: false,
		Lockout:                  false,
		PINResetRequiresCode:     false,
		DemoAccount:              false,
		ExposeCodes:              true,
	}
}

// PolicyFromEnv always starts from StrictPolicy. AUTH_MODE=demo and
// AUTH_DEMO_ACCOUNT are ignored. Optional per-flag overrides still apply
// and return warnings for insecure settings.
func PolicyFromEnv(getenv func(string) string) (Policy, []string) {
	policy := StrictPolicy()
	var warnings []string
	mode := strings.ToLower(strings.TrimSpace(getenv("AUTH_MODE")))
	if mode == "demo" {
		warnings = append(warnings, "AUTH_MODE=demo is ignored; authentication stays strict and no demo account is seeded")
	}
	if demoRequested(getenv("AUTH_DEMO_ACCOUNT")) {
		warnings = append(warnings, "AUTH_DEMO_ACCOUNT is ignored; there is no demo account")
	}

	overrideBool(getenv("AUTH_REQUIRE_EMAIL_VERIFICATION"), &policy.RequireEmailVerification)
	overrideBool(getenv("AUTH_LOCKOUT"), &policy.Lockout)
	overrideBool(getenv("AUTH_PIN_RESET_REQUIRES_CODE"), &policy.PINResetRequiresCode)
	overrideBool(getenv("AUTH_EXPOSE_CODES"), &policy.ExposeCodes)
	policy.DemoAccount = false

	if !policy.RequireEmailVerification {
		warnings = append(warnings, "AUTH_REQUIRE_EMAIL_VERIFICATION=false: accounts can use onboarding/dashboard without verifying email")
	}
	if !policy.Lockout {
		warnings = append(warnings, "AUTH_LOCKOUT=false: login attempts are not rate-limited against PIN brute force")
	}
	if !policy.PINResetRequiresCode {
		warnings = append(warnings, "AUTH_PIN_RESET_REQUIRES_CODE=false: PIN recovery resets PIN without email code (DO NOT USE WITH REAL DATA)")
	}
	if policy.ExposeCodes {
		warnings = append(warnings, "AUTH_EXPOSE_CODES=true: verification/recovery codes are returned in HTTP responses")
	}
	return policy, warnings
}

func demoRequested(raw string) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

func overrideBool(raw string, target *bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "1", "true", "yes", "on":
		*target = true
	case "0", "false", "no", "off":
		*target = false
	}
}
