package app

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMobileBearerAuthFlow(t *testing.T) {
	handler := New()

	// Web signup (no X-Auth-Mode header) must NOT return sessionToken in JSON.
	webBody := `{"email":"web@kobrala.test","phone":"5512345678","pin":"482913"}`
	webReq := httptest.NewRequest(http.MethodPost, "https://praxis.mx/api/auth/signup", bytes.NewBufferString(webBody))
	webReq.Host = "praxis.mx"
	webReq.Header.Set("Content-Type", "application/json")
	webReq.Header.Set("Origin", "https://praxis.mx")
	webReq.Header.Set("Sec-Fetch-Site", "same-origin")
	webRec := httptest.NewRecorder()
	handler.ServeHTTP(webRec, webReq)
	if webRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 for web signup, got %d: %s", webRec.Code, webRec.Body.String())
	}
	var webPayload map[string]any
	if err := json.Unmarshal(webRec.Body.Bytes(), &webPayload); err != nil {
		t.Fatalf("invalid web signup JSON: %v", err)
	}
	if _, hasToken := webPayload["sessionToken"]; hasToken {
		t.Fatalf("expected web signup to omit sessionToken, got %v", webPayload)
	}

	// Mobile signup from Capacitor origin with X-Auth-Mode: bearer returns sessionToken.
	mobileBody := `{"email":"mobile@kobrala.test","phone":"5587654321","pin":"739154"}`
	signupReq := httptest.NewRequest(http.MethodPost, "https://praxis.mx/api/auth/signup", bytes.NewBufferString(mobileBody))
	signupReq.Host = "praxis.mx"
	signupReq.Header.Set("Content-Type", "application/json")
	signupReq.Header.Set("Origin", "https://localhost")
	signupReq.Header.Set("Sec-Fetch-Site", "cross-site")
	signupReq.Header.Set("X-Auth-Mode", "bearer")
	signupRec := httptest.NewRecorder()
	handler.ServeHTTP(signupRec, signupReq)
	if signupRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 for mobile signup, got %d: %s", signupRec.Code, signupRec.Body.String())
	}
	var signupPayload struct {
		SessionToken string `json:"sessionToken"`
	}
	if err := json.Unmarshal(signupRec.Body.Bytes(), &signupPayload); err != nil {
		t.Fatalf("invalid mobile signup JSON: %v", err)
	}
	if signupPayload.SessionToken == "" {
		t.Fatalf("expected non-empty sessionToken on mobile signup")
	}

	// GET /api/auth/session with Bearer token (and no cookies) succeeds.
	sessionReq := httptest.NewRequest(http.MethodGet, "https://praxis.mx/api/auth/session", nil)
	sessionReq.Host = "praxis.mx"
	sessionReq.Header.Set("Origin", "https://localhost")
	sessionReq.Header.Set("Authorization", "Bearer "+signupPayload.SessionToken)
	sessionRec := httptest.NewRecorder()
	handler.ServeHTTP(sessionRec, sessionReq)
	if sessionRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for bearer session lookup, got %d: %s", sessionRec.Code, sessionRec.Body.String())
	}

	// POST /api/auth/logout with Bearer token revokes the session.
	logoutReq := httptest.NewRequest(http.MethodPost, "https://praxis.mx/api/auth/logout", nil)
	logoutReq.Host = "praxis.mx"
	logoutReq.Header.Set("Origin", "https://localhost")
	logoutReq.Header.Set("Sec-Fetch-Site", "cross-site")
	logoutReq.Header.Set("X-Auth-Mode", "bearer")
	logoutReq.Header.Set("Authorization", "Bearer "+signupPayload.SessionToken)
	logoutRec := httptest.NewRecorder()
	handler.ServeHTTP(logoutRec, logoutReq)
	if logoutRec.Code != http.StatusNoContent {
		t.Fatalf("expected 204 for bearer logout, got %d: %s", logoutRec.Code, logoutRec.Body.String())
	}

	// Revoked Bearer token now returns 401.
	revokedReq := httptest.NewRequest(http.MethodGet, "https://praxis.mx/api/auth/session", nil)
	revokedReq.Host = "praxis.mx"
	revokedReq.Header.Set("Authorization", "Bearer "+signupPayload.SessionToken)
	revokedRec := httptest.NewRecorder()
	handler.ServeHTTP(revokedRec, revokedReq)
	if revokedRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 after logout, got %d: %s", revokedRec.Code, revokedRec.Body.String())
	}

	// POST /api/auth/login with X-Auth-Mode: bearer returns a fresh sessionToken.
	loginBody := `{"identifier":"mobile@kobrala.test","pin":"739154"}`
	loginReq := httptest.NewRequest(http.MethodPost, "https://praxis.mx/api/auth/login", bytes.NewBufferString(loginBody))
	loginReq.Host = "praxis.mx"
	loginReq.Header.Set("Content-Type", "application/json")
	loginReq.Header.Set("Origin", "https://localhost")
	loginReq.Header.Set("Sec-Fetch-Site", "cross-site")
	loginReq.Header.Set("X-Auth-Mode", "bearer")
	loginRec := httptest.NewRecorder()
	handler.ServeHTTP(loginRec, loginReq)
	if loginRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for mobile login, got %d: %s", loginRec.Code, loginRec.Body.String())
	}
	var loginPayload struct {
		SessionToken string `json:"sessionToken"`
	}
	if err := json.Unmarshal(loginRec.Body.Bytes(), &loginPayload); err != nil {
		t.Fatalf("invalid mobile login JSON: %v", err)
	}
	if loginPayload.SessionToken == "" || loginPayload.SessionToken == signupPayload.SessionToken {
		t.Fatalf("expected fresh non-empty sessionToken on login, got %q", loginPayload.SessionToken)
	}
}
