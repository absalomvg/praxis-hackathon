package payments

import (
	"contractors-platform/backend/internal/modules/payments/application"
	"contractors-platform/backend/internal/modules/payments/domain"
	"contractors-platform/backend/internal/modules/payments/presentation"
	"contractors-platform/backend/internal/platform/access"
	"net/http"
	"time"
)

// Register publica POST /api/payments, GET /api/payments, GET /api/payments/{paymentId} y POST /api/webhooks/pey.
func Register(mux *http.ServeMux, repository domain.Repository, vendors domain.VendorSource, clients domain.ClientDirectory, collector domain.Collector, links domain.Links, webhooks domain.WebhookPolicy, now func() time.Time, guard access.Guard) {
	handler := presentation.New(application.NewCreatePayment(repository, vendors, clients, collector, links))
	ledger, _ := repository.(domain.PaymentLedger)
	mux.HandleFunc("POST /api/payments", guard.Session(handler.Create))
	mux.HandleFunc("GET /api/payments", guard.Session(handler.List(ledger)))
	mux.HandleFunc("GET /api/payments/{paymentId}", guard.Session(presentation.Find(application.NewReadPayment(ledger))))
	mux.HandleFunc("POST /api/webhooks/pey", presentation.PeyWebhook(ledger, webhooks, now))
}
