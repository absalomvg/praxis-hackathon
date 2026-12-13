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

type bankStatusLookup interface {
	Lookup(ctx context.Context, bankAccountID string) ([]byte, error)
}

// Retry registra la CLABE en Pey si no tiene cuenta o quedó en ERROR, y si ya está
// registrada pero pendiente consulta su estatus actual en Pey.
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
	if domain.NeedsBankRegistration(user) || user.CodiStatus == definitions.CodiError {
		user.BankAccountID = ""
		return registerCLABEInPey(ctx, act.repository, act.banks, user), nil, nil
	}
	if user.CodiStatus != definitions.CodiActive {
		if lookup, ok := act.banks.(bankStatusLookup); ok && user.BankAccountID != "" {
			if payload, err := lookup.Lookup(ctx, user.BankAccountID); err == nil {
				if refreshed, ok := domain.DecodeBankAccount(payload); ok && refreshed.Status != user.CodiStatus {
					if updated, attached := domain.AttachBankAccount(user, refreshed); attached {
						if saved, saveErr := act.repository.RecordBankAccount(updated); saveErr == nil {
							user = saved
						}
					}
				}
			}
		}
	}
	return domain.View(user), nil, nil
}
