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
	})

	t.Run("recovers panics with 500 JSON", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "https://praxis.mx/api/panic", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusInternalServerError || !strings.Contains(rec.Body.String(), `"message"`) {
			t.Fatalf("expected 500 JSON on panic, got %d %s", rec.Code, rec.Body.String())
		}
	})
}
