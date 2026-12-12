package application

import (
	"contractors-platform/backend/internal/modules/accounts/domain"
	"errors"
)

// ErrErasureUnavailable means the account owns a contractor but no module
// was wired to erase that contractor's data.
var ErrErasureUnavailable = errors.New("borrado de datos del contratista no conectado")

// AccountDeletion erases a login and, first, the business data other modules own.
type AccountDeletion struct {
	repo  domain.Repository
	erase domain.DataErasure
}

// NewAccountDeletion builds the account-deletion use case.
func NewAccountDeletion(repo domain.Repository, erase domain.DataErasure) *AccountDeletion {
	return &AccountDeletion{repo: repo, erase: erase}
}

// Delete removes the account after the contractor's charges, clients, and
// onboarding record are gone. The demo account is refused before any delete.
// A missing account is a no-op so a retry after a partial success can finish.
func (deletion *AccountDeletion) Delete(accountID string) error {
	if accountID == "" {
		return nil
	}
	account, found, err := deletion.repo.Find(accountID)
	if err != nil {
		return err
	}
	if !found {
		return nil
	}
	if account.IsDemo {
		return domain.ErrDemoProtected
	}
	if account.ContractorID != nil && *account.ContractorID != "" {
		if deletion.erase == nil {
			return ErrErasureUnavailable
		}
		if err := deletion.erase.Erase(*account.ContractorID); err != nil {
			return err
		}
	}
	return deletion.repo.Delete(account.ID)
}
