package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWrapSecuritySetsHeadersAndBlocksCrossOriginCSRF(t *testing.T) {
	handler := WrapSecurity(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/panic" {
			panic("boom")
		}
		w.WriteHeader(http.StatusOK)
	}))

	t.Run("sets security headers and no-store on API", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "https://praxis.mx/api/auth/config", nil)
		req.Header.Set("X-Forwarded-Proto", "https")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Header().Get("X-Frame-Options") != "DENY" {
			t.Fatalf("missing X-Frame-Options: %q", rec.Header().Get("X-Frame-Options"))
		}
		if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Fatalf("missing X-Content-Type-Options")
		}
		if !strings.Contains(rec.Header().Get("Content-Security-Policy"), "frame-ancestors 'none'") {
			t.Fatalf("missing CSP frame-ancestors")
		}
		if !strings.Contains(rec.Header().Get("Strict-Transport-Security"), "max-age=31536000") {
			t.Fatalf("missing HSTS on HTTPS")
		}
		if rec.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("expected Cache-Control no-store on API, got %q", rec.Header().Get("Cache-Control"))
		}
	})

	t.Run("blocks cross-site POST with Origin or Sec-Fetch-Site", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "https://praxis.mx/api/auth/logout", nil)
		req.Host = "praxis.mx"
		req.Header.Set("Origin", "https://evil.example")
		req.Header.Set("Sec-Fetch-Site", "cross-site")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("expected 403 for cross-site POST, got %d", rec.Code)
		}
	})

	t.Run("allows same-origin POST and Pey webhook", func(t *testing.T) {
		same := httptest.NewRequest(http.MethodPost, "https://praxis.mx/api/auth/logout", nil)
		same.Host = "praxis.mx"
		same.Header.Set("Origin", "https://praxis.mx")
		same.Header.Set("Sec-Fetch-Site", "same-origin")
		sameRec := httptest.NewRecorder()
		handler.ServeHTTP(sameRec, same)
		if sameRec.Code != http.StatusOK {
			t.Fatalf("expected 200 for same-origin POST, got %d", sameRec.Code)
		}

		wh := httptest.NewRequest(http.MethodPost, "https://praxis.mx/api/webhooks/pey", nil)
		wh.Header.Set("Origin", "https://api.pey.mx")
		whRec := httptest.NewRecorder()
		handler.ServeHTTP(whRec, wh)
		if whRec.Code != http.StatusOK {
			t.Fatalf("expected 200 for webhook POST, got %d", whRec.Code)
		}

		// Same-origin behind Vite dev proxy or reverse proxy where Host differs from Origin
		proxied := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:3001/api/auth/signup", nil)
		proxied.Host = "127.0.0.1:3001"
		proxied.Header.Set("Origin", "http://localhost:5173")
		proxied.Header.Set("Sec-Fetch-Site", "same-origin")
		proxiedRec := httptest.NewRecorder()
		handler.ServeHTTP(proxiedRec, proxied)
		if proxiedRec.Code != http.StatusOK {
			t.Fatalf("expected 200 for proxied same-origin POST, got %d", proxiedRec.Code)
		}

		// Legacy browser without Sec-Fetch-Site behind reverse proxy using X-Forwarded-Host
		legacy := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:3001/api/auth/signup", nil)
		legacy.Host = "127.0.0.1:3001"
		legacy.Header.Set("Origin", "https://praxis.mx")
		legacy.Header.Set("X-Forwarded-Host", "praxis.mx")
		legacyRec := httptest.NewRecorder()
		handler.ServeHTTP(legacyRec, legacy)
		if legacyRec.Code != http.StatusOK {
			t.Fatalf("expected 200 for X-Forwarded-Host match, got %d", legacyRec.Code)
		}

		// Legacy browser cross-origin without Sec-Fetch-Site must still be blocked
		legacyEvil := httptest.NewRequest(http.MethodPost, "https://praxis.mx/api/auth/signup", nil)
		legacyEvil.Host = "praxis.mx"
		legacyEvil.Header.Set("Origin", "https://evil.example")
		legacyEvilRec := httptest.NewRecorder()
		handler.ServeHTTP(legacyEvilRec, legacyEvil)
		if legacyEvilRec.Code != http.StatusForbidden {
			t.Fatalf("expected 403 for legacy cross-origin POST, got %d", legacyEvilRec.Code)
		}
	})

	t.Run("recovers panics with 500 JSON", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "https://praxis.mx/api/panic", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusInternalServerError || !strings.Contains(rec.Body.String(), `"message"`) {
			t.Fatalf("expected 500 JSON on panic, got %d %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("allows Capacitor CORS preflight without credentials", func(t *testing.T) {
		for _, origin := range []string{"https://localhost", "capacitor://localhost"} {
			req := httptest.NewRequest(http.MethodOptions, "https://praxis.mx/api/auth/login", nil)
			req.Header.Set("Origin", origin)
			req.Header.Set("Access-Control-Request-Method", "POST")
			req.Header.Set("Access-Control-Request-Headers", "content-type,x-auth-mode")
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusNoContent {
				t.Fatalf("expected 204 preflight for %s, got %d", origin, rec.Code)
			}
			if got := rec.Header().Get("Access-Control-Allow-Origin"); got != origin {
				t.Fatalf("expected ACAO %s, got %q", origin, got)
			}
			if got := rec.Header().Get("Access-Control-Allow-Credentials"); got != "" {
				t.Fatalf("expected empty ACAC for %s, got %q", origin, got)
			}
			if !strings.Contains(rec.Header().Get("Access-Control-Allow-Headers"), "X-Auth-Mode") {
				t.Fatalf("expected X-Auth-Mode in ACAH, got %q", rec.Header().Get("Access-Control-Allow-Headers"))
			}
			if !strings.Contains(rec.Header().Get("Vary"), "Origin") {
				t.Fatalf("expected Vary: Origin for %s", origin)
			}
		}
	})

	t.Run("enforces bearer intent for Capacitor cross-origin mutations", func(t *testing.T) {
		allowed := httptest.NewRequest(http.MethodPost, "https://praxis.mx/api/auth/login", nil)
		allowed.Host = "praxis.mx"
		allowed.Header.Set("Origin", "https://localhost")
		allowed.Header.Set("Sec-Fetch-Site", "cross-site")
		allowed.Header.Set("X-Auth-Mode", "bearer")
		allowedRec := httptest.NewRecorder()
		handler.ServeHTTP(allowedRec, allowed)
		if allowedRec.Code != http.StatusOK {
			t.Fatalf("expected 200 for Capacitor bearer POST, got %d", allowedRec.Code)
		}
		if got := allowedRec.Header().Get("Access-Control-Allow-Origin"); got != "https://localhost" {
			t.Fatalf("expected ACAO https://localhost, got %q", got)
		}
		if got := allowedRec.Header().Get("Access-Control-Allow-Credentials"); got != "" {
			t.Fatalf("expected empty ACAC on Capacitor POST, got %q", got)
		}

		noBearer := httptest.NewRequest(http.MethodPost, "https://praxis.mx/api/auth/logout", nil)
		noBearer.Host = "praxis.mx"
		noBearer.Header.Set("Origin", "http://localhost")
		noBearer.Header.Set("Sec-Fetch-Site", "cross-site")
		noBearerRec := httptest.NewRecorder()
		handler.ServeHTTP(noBearerRec, noBearer)
		if noBearerRec.Code != http.StatusForbidden {
			t.Fatalf("expected 403 for http://localhost POST without bearer intent, got %d", noBearerRec.Code)
		}

		evil := httptest.NewRequest(http.MethodPost, "https://praxis.mx/api/auth/login", nil)
		evil.Host = "praxis.mx"
		evil.Header.Set("Origin", "https://evil.example")
		evil.Header.Set("Sec-Fetch-Site", "cross-site")
		evil.Header.Set("X-Auth-Mode", "bearer")
		evilRec := httptest.NewRecorder()
		handler.ServeHTTP(evilRec, evil)
		if evilRec.Code != http.StatusForbidden {
			t.Fatalf("expected 403 for evil origin even with X-Auth-Mode: bearer, got %d", evilRec.Code)
		}
	})
}
