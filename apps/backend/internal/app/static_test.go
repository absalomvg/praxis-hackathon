package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func TestWrapStaticRoutesAPIAndSPA(t *testing.T) {
	api := New()
	fsys := fstest.MapFS{
		"index.html":        {Data: []byte(`<!doctype html><html><body><div id="root"></div></body></html>`)},
		"assets/app-123.js": {Data: []byte(`console.log("praxis");`)},
		"favicon.svg":       {Data: []byte(`<svg></svg>`)},
	}
	handler := WrapStaticFS(api, fsys)

	t.Run("api health stays JSON", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"status":"ok"`) {
			t.Fatalf("unexpected /api/health response: %d %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("unknown api route does not fall back to index.html", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/does-not-exist", nil)
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound || strings.Contains(rec.Body.String(), `<div id="root">`) {
			t.Fatalf("expected 404 for unknown API route, got %d %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("hashed asset is served with immutable cache header", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/assets/app-123.js", nil)
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `praxis`) {
			t.Fatalf("expected JS asset, got %d %s", rec.Code, rec.Body.String())
		}
		if got := rec.Header().Get("Cache-Control"); !strings.Contains(got, "immutable") {
			t.Fatalf("expected immutable Cache-Control, got %q", got)
		}
	})

	t.Run("SPA route falls back to index.html with no-cache", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/dashboard/contractor-123", nil)
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `<div id="root">`) {
			t.Fatalf("expected index.html fallback, got %d %s", rec.Code, rec.Body.String())
		}
		if got := rec.Header().Get("Cache-Control"); got != "no-cache" {
			t.Fatalf("expected no-cache on index.html, got %q", got)
		}
		if got := rec.Header().Get("X-Frame-Options"); got != "DENY" {
			t.Fatalf("expected X-Frame-Options DENY on index.html, got %q", got)
		}
		if got := rec.Header().Get("Content-Security-Policy"); !strings.Contains(got, "frame-ancestors 'none'") {
			t.Fatalf("expected CSP on index.html, got %q", got)
		}
	})

	t.Run("missing static asset extension returns 404 instead of index.html", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/missing.ico", nil)
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("expected 404 for missing static asset, got %d", rec.Code)
		}
	})

	t.Run("non-GET method on non-API path returns 405", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/login", nil)
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("expected 405, got %d", rec.Code)
		}
	})

	t.Run("internal schedule tick reaches API through static wrapper", func(t *testing.T) {
		apiWithSecret, err := NewWith(Dependencies{ScheduleTickSecret: "cron-secret"})
		if err != nil {
			t.Fatal(err)
		}
		wrapped := WrapStaticFS(apiWithSecret, fsys)

		unauth := httptest.NewRecorder()
		wrapped.ServeHTTP(unauth, httptest.NewRequest(http.MethodPost, "/internal/schedules/tick", nil))
		if unauth.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401 without bearer token, got %d %s", unauth.Code, unauth.Body.String())
		}

		req := httptest.NewRequest(http.MethodPost, "/internal/schedules/tick", nil)
		req.Header.Set("Authorization", "Bearer cron-secret")
		okRec := httptest.NewRecorder()
		wrapped.ServeHTTP(okRec, req)
		if okRec.Code != http.StatusOK || !strings.Contains(okRec.Body.String(), `"ran":0`) {
			t.Fatalf("expected 200 JSON from tick, got %d %s", okRec.Code, okRec.Body.String())
		}
		if got := okRec.Header().Get("Cache-Control"); got != "no-store" {
			t.Fatalf("expected no-store on /internal/schedules/tick, got %q", got)
		}

		missing := httptest.NewRecorder()
		wrapped.ServeHTTP(missing, httptest.NewRequest(http.MethodGet, "/internal/does-not-exist", nil))
		if missing.Code != http.StatusNotFound || strings.Contains(missing.Body.String(), `<div id="root">`) {
			t.Fatalf("expected 404 for unknown internal route, got %d %s", missing.Code, missing.Body.String())
		}
	})
}
