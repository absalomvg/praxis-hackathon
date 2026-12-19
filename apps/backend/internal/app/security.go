package app

import (
	"log"
	"net/http"
	"net/url"
	"strings"
)

// WrapSecurity añade cabeceras de seguridad HTTP, protección CSRF por origen
// (Sec-Fetch-Site / Origin) en métodos mutantes y recuperación ante panics.
func WrapSecurity(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		headers := writer.Header()
		headers.Set("X-Content-Type-Options", "nosniff")
		headers.Set("X-Frame-Options", "DENY")
		headers.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		headers.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		headers.Set(
			"Content-Security-Policy",
			"default-src 'self'; img-src 'self' data: https:; style-src 'self' 'unsafe-inline'; script-src 'self'; connect-src 'self'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'",
		)
		if request.TLS != nil || strings.EqualFold(request.Header.Get("X-Forwarded-Proto"), "https") {
			headers.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		if (strings.HasPrefix(request.URL.Path, "/api/") || strings.HasPrefix(request.URL.Path, "/internal/")) &&
			request.URL.Path != "/api/health" &&
			!strings.HasSuffix(request.URL.Path, "/dashboard/events") {
			headers.Set("Cache-Control", "no-store")
		}

		if strings.HasPrefix(request.URL.Path, "/api/") {
			if origin := strings.TrimSpace(request.Header.Get("Origin")); isAllowedMobileOrigin(origin) {
				headers.Add("Vary", "Origin")
				headers.Set("Access-Control-Allow-Origin", origin)
				headers.Set("Access-Control-Allow-Methods", "GET, POST, PATCH, PUT, DELETE, OPTIONS")
				headers.Set("Access-Control-Allow-Headers", "Accept, Authorization, Content-Type, Last-Event-ID, X-Auth-Mode")
				headers.Set("Access-Control-Expose-Headers", "Retry-After")
				headers.Set("Access-Control-Max-Age", "600")
				if request.Method == http.MethodOptions {
					writer.WriteHeader(http.StatusNoContent)
					return
				}
			}
		}

		if isCrossOriginMutation(request) {
			headers.Set("Content-Type", "application/json; charset=utf-8")
			writer.WriteHeader(http.StatusForbidden)
			_, _ = writer.Write([]byte(`{"message":"Solicitud bloqueada por origen no autorizado."}`))
			return
		}

		defer func() {
			if recovered := recover(); recovered != nil {
				log.Printf("http: panic recovered on %s %s: %v", request.Method, request.URL.Path, recovered)
				headers.Set("Content-Type", "application/json; charset=utf-8")
				writer.WriteHeader(http.StatusInternalServerError)
				_, _ = writer.Write([]byte(`{"message":"Ocurrió un error interno."}`))
			}
		}()

		next.ServeHTTP(writer, request)
	})
}

func isCrossOriginMutation(request *http.Request) bool {
	switch request.Method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
	default:
		return false
	}
	if request.URL.Path == "/api/webhooks/pey" || request.URL.Path == "/internal/schedules/tick" {
		return false
	}
	if strings.HasPrefix(request.URL.Path, "/api/") &&
		isAllowedMobileOrigin(request.Header.Get("Origin")) &&
		hasBearerIntent(request) {
		return false
	}
	// Modern browsers send Sec-Fetch-Site (unforgeable by JS). Trust same-origin/none
	// even behind reverse proxies or Vite dev proxy where Host may be rewritten.
	if fetchSite := strings.ToLower(strings.TrimSpace(request.Header.Get("Sec-Fetch-Site"))); fetchSite != "" {
		return fetchSite != "same-origin" && fetchSite != "none"
	}
	if origin := strings.TrimSpace(request.Header.Get("Origin")); origin != "" {
		parsed, err := url.Parse(origin)
		if err != nil || parsed.Host == "" {
			return true
		}
		if strings.EqualFold(parsed.Host, request.Host) {
			return false
		}
		if forwardedHost := firstForwardedHost(request.Header.Get("X-Forwarded-Host")); forwardedHost != "" &&
			strings.EqualFold(parsed.Host, forwardedHost) {
			return false
		}
		return true
	}
	return false
}

func firstForwardedHost(header string) string {
	first, _, _ := strings.Cut(header, ",")
	return strings.TrimSpace(first)
}

func isAllowedMobileOrigin(origin string) bool {
	switch strings.ToLower(strings.TrimSpace(origin)) {
	case "capacitor://localhost", "ionic://localhost", "https://localhost", "http://localhost":
		return true
	default:
		return false
	}
}

func hasBearerIntent(request *http.Request) bool {
	if strings.EqualFold(strings.TrimSpace(request.Header.Get("X-Auth-Mode")), "bearer") {
		return true
	}
	auth := strings.TrimSpace(request.Header.Get("Authorization"))
	return len(auth) >= 7 && strings.EqualFold(auth[:7], "bearer ") && strings.TrimSpace(auth[7:]) != ""
}
