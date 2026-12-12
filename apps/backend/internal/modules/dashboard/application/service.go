package application

import (
	"context"
	"contractors-platform/backend/internal/modules/dashboard/domain"
	"time"
)

// Sources are the ports the dashboard reads and acts through. It owns no data.
type Sources struct {
	Profiles  domain.ProfileSource
	Plans     domain.PlanSource
	Charges   domain.ChargesSource
	Customers domain.CustomersSource
	Commands  domain.ChargeCommands
	Now       func() time.Time
}

// Service answers the dashboard screens.
type Service struct{ sources Sources }

// New builds the service; Now defaults to time.Now.
func New(sources Sources) *Service {
	if sources.Now == nil {
		sources.Now = time.Now
	}
	return &Service{sources: sources}
}

// Profile returns the dashboard header or domain.ErrContractorNotFound.
func (service *Service) Profile(ctx context.Context, contractorID string) (domain.Profile, error) {
	contractor, err := service.sources.Profiles.FindContractor(ctx, contractorID)
	if err != nil {
		return domain.Profile{}, err
	}
	return domain.NewProfile(contractor), nil
}

// Today is the current day in the dashboard's timezone.
func (service *Service) Today() string { return domain.Today(service.sources.Now()) }
