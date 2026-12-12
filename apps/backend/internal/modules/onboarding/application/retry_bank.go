package application

import (
	"context"
	"contractors-platform/backend/internal/modules/onboarding/definitions"
	"contractors-platform/backend/internal/modules/onboarding/domain"
	"log"
)

// RetryBankRegistration vuelve a enviar a Pey la CLABE guardada cuando el alta
// en Pey falló (sin bankAccountId), sin pedir al vendedor que cambie su CLABE.
type RetryBankRegistration struct {
	repository domain.Repository
	banks      domain.BankRegistrar
	clients    domain.ClientStore
}

// NewRetryBankRegistration prepara el reintento con el repositorio, Pey y los clientes.
func NewRetryBankRegistration(
	repository domain.Repository,
	banks domain.BankRegistrar,
	clients domain.ClientStore,
) *RetryBankRegistration {
	return &RetryBankRegistration{repository: repository, banks: banks, clients: clients}
}

// Retry registra la CLABE en Pey solo si todavía no tiene bankAccountId y devuelve la vista pública.
func (act *RetryBankRegistration) Retry(ctx context.Context, id string) (domain.Onboarding, map[string]string, error) {
	user, found := act.repository.Find(id)
	if !found {
		return domain.Onboarding{}, nil, domain.ErrNotFound
	}
	if act.clients != nil {
		customer, ok, err := act.clients.First(id)
		if err != nil {
			log.Printf("onboarding: first client %s: %v", id, err)
		} else if ok {
			user.Customer = customer
		}
	}
	if user.CLABE == "" {
		return domain.Onboarding{}, map[string]string{definitions.FieldCLABE: definitions.MessageRequired}, nil
	}
	if !domain.NeedsBankRegistration(user) {
		return domain.View(user), nil, nil
	}
	return registerCLABEInPey(ctx, act.repository, act.banks, user), nil, nil
}
