package application

import "contractors-platform/backend/internal/modules/payments/domain"

// Removal borra los cobros de un vendedor. La bitácora y los intentos se van con ellos.
type Removal struct {
	repository domain.Repository
}

// NewRemoval construye el borrado de cobros por vendedor.
func NewRemoval(repository domain.Repository) *Removal {
	return &Removal{repository: repository}
}

// ForVendor borra cobros, intentos y bitácora. Un id vacío no borra nada.
func (removal *Removal) ForVendor(vendorID string) error {
	if vendorID == "" {
		return nil
	}
	return removal.repository.DeleteByVendor(vendorID)
}
