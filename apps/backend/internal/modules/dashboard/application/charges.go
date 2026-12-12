package application

import "contractors-platform/backend/internal/modules/dashboard/domain"

// Charges returns one page of the charges table, with totals over every match.
func (service *Service) Charges(contractorID string, query domain.ChargeQuery) (domain.ChargesPage, error) {
	charges, err := service.sources.Charges.Charges(contractorID)
	if err != nil {
		return domain.ChargesPage{}, err
	}
	return domain.QueryCharges(charges, query, service.Today()), nil
}

// ChargeDetail returns a charge and its timeline (newest first), or domain.ErrChargeNotFound.
func (service *Service) ChargeDetail(contractorID, chargeID string) (domain.Charge, []domain.ActivityItem, error) {
	charge, found, err := service.sources.Charges.Charge(contractorID, chargeID)
	if err != nil {
		return domain.Charge{}, nil, err
	}
	if !found {
		return domain.Charge{}, nil, domain.ErrChargeNotFound
	}
	events, _, err := service.sources.Charges.History(contractorID, chargeID)
	if err != nil {
		return domain.Charge{}, nil, err
	}
	return charge, domain.ActivityItems(events, domain.ChargesByID([]domain.Charge{charge})), nil
}
