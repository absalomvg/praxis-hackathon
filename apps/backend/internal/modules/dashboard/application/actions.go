package application

import "contractors-platform/backend/internal/modules/dashboard/domain"

// UpdateCharge edits concept, due date or amount through the payments module.
func (service *Service) UpdateCharge(contractorID, chargeID string, version int, concept, dueDate *string, amountCents *int64) (domain.Charge, map[string]string, error) {
	return service.sources.Commands.Edit(contractorID, chargeID, version, concept, dueDate, amountCents)
}

// RecordManualPayment marks a charge paid in cash, by transfer or other.
func (service *Service) RecordManualPayment(contractorID, chargeID string, version int, method domain.PaymentMethod, paidAt string) (domain.Charge, map[string]string, error) {
	return service.sources.Commands.PayManually(contractorID, chargeID, version, method, paidAt)
}

// CancelCharge cancels a pending charge.
func (service *Service) CancelCharge(contractorID, chargeID string, version int) (domain.Charge, error) {
	return service.sources.Commands.Cancel(contractorID, chargeID, version)
}
