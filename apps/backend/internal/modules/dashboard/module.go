// Package dashboard serves the read models of the contractor dashboard.
package dashboard

import (
	"contractors-platform/backend/internal/modules/dashboard/application"
	"contractors-platform/backend/internal/modules/dashboard/domain"
	"contractors-platform/backend/internal/modules/dashboard/infrastructure"
	"contractors-platform/backend/internal/modules/dashboard/presentation"
	"contractors-platform/backend/internal/modules/onboarding"
	"contractors-platform/backend/internal/platform/access"
	"net/http"
)

// Sources are the ports the dashboard reads and acts through (it owns no data).
type Sources = application.Sources

// Register mounts the dashboard routes protected by guard.
func Register(mux *http.ServeMux, sources Sources, guard access.Guard) {
	handler := presentation.New(application.New(sources))
	mux.HandleFunc(
		presentation.ProfileRoutePattern,
		guard.Contractor(presentation.PathParamContractorID, handler.Profile),
	)
	mux.HandleFunc(presentation.SummaryRoutePattern, guard.Contractor(presentation.PathParamContractorID, handler.Summary))
	mux.HandleFunc(presentation.TrendRoutePattern, guard.Contractor(presentation.PathParamContractorID, handler.Trend))
	mux.HandleFunc(presentation.ChargesRoutePattern, guard.Contractor(presentation.PathParamContractorID, handler.Charges))
	mux.HandleFunc(presentation.ChargeRoutePattern, guard.Contractor(presentation.PathParamContractorID, handler.Charge))
	mux.HandleFunc(presentation.CustomersRoutePattern, guard.Contractor(presentation.PathParamContractorID, handler.Customers))
	mux.HandleFunc(presentation.CustomerRoutePattern, guard.Contractor(presentation.PathParamContractorID, handler.Customer))
	mux.HandleFunc(presentation.ActivityRoutePattern, guard.Contractor(presentation.PathParamContractorID, handler.Activity))
	mux.HandleFunc(presentation.EventsRoutePattern, guard.Contractor(presentation.PathParamContractorID, handler.Events))
	mux.HandleFunc(presentation.UpdateChargeRoutePattern, guard.Contractor(presentation.PathParamContractorID, handler.UpdateCharge))
	mux.HandleFunc(presentation.ManualPaymentRoutePattern, guard.Contractor(presentation.PathParamContractorID, handler.RecordManualPayment))
	mux.HandleFunc(presentation.CancelChargeRoutePattern, guard.Contractor(presentation.PathParamContractorID, handler.CancelCharge))
}

// NewOnboardingSource adapts the public onboarding API to domain.ProfileSource.
func NewOnboardingSource(records onboarding.Reader) domain.ProfileSource {
	return infrastructure.NewOnboardingSource(records)
}
