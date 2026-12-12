package app

import (
	"contractors-platform/backend/internal/modules/clients"
	"errors"
)

// accountErasure adapts each module's public delete onto the accounts erasure port.
// The fields are set after those modules register, before the handler is returned.
type accountErasure struct {
	groups     func(vendorID string) error
	payments   func(vendorID string) error
	clients    clients.Directory
	onboarding func(id string) error
}

func (eraser *accountErasure) Erase(contractorID string) error {
	if contractorID == "" {
		return nil
	}
	if eraser.groups == nil || eraser.payments == nil || eraser.clients == nil || eraser.onboarding == nil {
		return errors.New("account erasure is not wired")
	}
	if err := eraser.groups(contractorID); err != nil {
		return err
	}
	if err := eraser.payments(contractorID); err != nil {
		return err
	}
	if err := eraser.clients.RemoveForVendor(contractorID); err != nil {
		return err
	}
	return eraser.onboarding(contractorID)
}
