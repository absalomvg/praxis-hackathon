package application

import (
	"context"
	"contractors-platform/backend/internal/modules/onboarding/domain"
	"errors"
	"fmt"
)

// SeedUser creates a contractor record idempotently for system seeding (such as the demo account)
// without binding through Owners. When Pey is configured it registers the seeded CLABE the same
// way a real signup does, so the demo account gets a real bank account instead of a fake one.
// Pey failures are soft: the record stays not_registered and the retry endpoint can finish it.
type SeedUser struct {
	repository domain.Repository
	banks      domain.BankRegistrar
	clients    domain.ClientStore
}

// NewSeedUser prepares a SeedUser use case.
func NewSeedUser(repository domain.Repository, banks domain.BankRegistrar, clients domain.ClientStore) *SeedUser {
	return &SeedUser{repository: repository, banks: banks, clients: clients}
}

// Ensure stores input if its CLABE is not already present and returns the contractor ID.
func (s *SeedUser) Ensure(input domain.Input) (string, error) {
	user, fieldErrors := domain.Build(input)
	if len(fieldErrors) > 0 {
		return "", fmt.Errorf("invalid seed onboarding input: %v", fieldErrors)
	}
	if existing, found := s.repository.FindByCLABE(user.CLABE); found {
		if err := s.ensureFirstClient(existing.ID, user.Customer); err != nil {
			return "", err
		}
		s.ensureBankAccount(existing)
		return existing.ID, nil
	}
	saved, err := s.repository.Save(user)
	if errors.Is(err, domain.ErrCLABETaken) {
		if existing, found := s.repository.FindByCLABE(user.CLABE); found {
			if clientErr := s.ensureFirstClient(existing.ID, user.Customer); clientErr != nil {
				return "", clientErr
			}
			s.ensureBankAccount(existing)
			return existing.ID, nil
		}
	}
	if err != nil {
		return "", err
	}
	if err := s.ensureFirstClient(saved.ID, saved.Customer); err != nil {
		_ = s.repository.Remove(saved.ID)
		return "", err
	}
	s.ensureBankAccount(saved)
	return saved.ID, nil
}

// ensureBankAccount registers the stored CLABE in Pey only while it has no bank id yet.
func (s *SeedUser) ensureBankAccount(user domain.User) {
	if s.banks == nil || !domain.NeedsBankRegistration(user) {
		return
	}
	registerCLABEInPey(context.Background(), s.repository, s.banks, user)
}

func (s *SeedUser) ensureFirstClient(vendorID string, customer domain.Customer) error {
	if s.clients == nil {
		return nil
	}
	_, found, err := s.clients.First(vendorID)
	if err != nil {
		return err
	}
	if found {
		return nil
	}
	return s.clients.SaveFirst(vendorID, customer)
}
