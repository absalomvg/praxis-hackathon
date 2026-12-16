package application

import (
	"context"
	"contractors-platform/backend/internal/modules/onboarding/domain"
	"errors"
	"log"
)

// RegisterUser guarda el contrato del vendedor, su primer cliente y registra su CLABE en Pey.
type RegisterUser struct {
	repository domain.Repository
	banks      domain.BankRegistrar
	owners     domain.Owners
	clients    domain.ClientStore
}

// NewRegisterUser prepara el acto de alta con el repositorio, el registro en Pey, los dueños de cuenta y los clientes.
func NewRegisterUser(
	repository domain.Repository,
	banks domain.BankRegistrar,
	owners domain.Owners,
	clients domain.ClientStore,
) *RegisterUser {
	return &RegisterUser{repository: repository, banks: banks, owners: owners, clients: clients}
}

// Create arma el vendedor, guarda su primer cliente, lo ata a la cuenta y pide a Pey el bank id de su CLABE.
func (act *RegisterUser) Create(ctx context.Context, input domain.Input) (domain.Onboarding, map[string]string, error) {
	if act.owners != nil {
		if err := act.owners.Claimable(ctx); err != nil {
			return domain.Onboarding{}, nil, err
		}
	}
	user, fieldErrors := domain.Build(input)
	if len(fieldErrors) > 0 {
		return domain.Onboarding{}, fieldErrors, nil
	}
	taken, err := act.repository.HasCLABE(user.CLABE)
	if err != nil {
		return domain.Onboarding{}, nil, err
	}
	if fieldErrors = domain.TakenCLABE(user.CLABE, taken); len(fieldErrors) > 0 {
		return domain.Onboarding{}, fieldErrors, nil
	}
	saved, err := act.repository.Save(user)
	if errors.Is(err, domain.ErrCLABETaken) {
		return domain.Onboarding{}, domain.TakenCLABE(user.CLABE, true), nil
	}
	if err != nil {
		return domain.Onboarding{}, nil, err
	}
	if act.clients != nil && domain.HasCustomer(saved.Customer) {
		if err := act.clients.SaveFirst(saved.ID, saved.Customer); err != nil {
			if removeErr := act.repository.Remove(saved.ID); removeErr != nil {
				log.Printf("onboarding: remove vendor %s after client failure: %v", saved.ID, removeErr)
			}
			log.Printf("onboarding: first client %s: %v", saved.ID, err)
			return domain.Onboarding{}, nil, err
		}
	}
	if act.owners != nil {
		if err := act.owners.Claim(ctx, saved.ID); err != nil {
			if act.clients != nil {
				if removeErr := act.clients.RemoveForVendor(saved.ID); removeErr != nil {
					log.Printf("onboarding: remove clients %s after claim failure: %v", saved.ID, removeErr)
				}
			}
			if removeErr := act.repository.Remove(saved.ID); removeErr != nil {
				log.Printf("onboarding: remove vendor %s after claim failure: %v", saved.ID, removeErr)
			}
			return domain.Onboarding{}, nil, err
		}
	}
	return registerCLABEInPey(ctx, act.repository, act.banks, saved), nil, nil
}

// registerCLABEInPey envía la CLABE guardada a Pey.
// Sin id en la respuesta, la cuenta sigue not_registered.
// Con id, se guarda ese id. El estado solo cambia si el cuerpo trae uno conocido;
// si no, se consulta GET y se aplica esa respuesta del mismo modo.
func registerCLABEInPey(
	ctx context.Context,
	repository domain.Repository,
	banks domain.BankRegistrar,
	saved domain.User,
) domain.Onboarding {
	payload, ok := domain.EncodeRegistration(saved)
	if !ok || banks == nil {
		return domain.View(saved)
	}
	response, err := banks.Register(ctx, payload)
	if err != nil {
		var rejected *domain.PeyRejection
		if !errors.As(err, &rejected) {
			log.Printf("onboarding: pey register %s: %v", saved.ID, err)
			return domain.View(saved)
		}
		log.Printf("onboarding: pey register %s: %v", saved.ID, err)
		response = rejected.Body
	}
	updated, ok := domain.ApplyPeyPayload(saved, response)
	if !ok {
		log.Printf("onboarding: pey register %s: respuesta sin id", saved.ID)
		return domain.View(saved)
	}
	if !domain.KnownCodiStatus(updated.CodiStatus) {
		if lookedUp, applied := lookupPeyAccount(ctx, banks, updated); applied {
			updated = lookedUp
		}
	}
	updated.Customer = saved.Customer
	recorded, err := persistBankAccount(repository, updated)
	if err != nil {
		log.Printf("onboarding: record bank account %s: %v", saved.ID, err)
		return domain.View(updated)
	}
	recorded.Customer = saved.Customer
	return domain.View(recorded)
}

func lookupPeyAccount(ctx context.Context, banks domain.BankRegistrar, user domain.User) (domain.User, bool) {
	lookup, ok := banks.(bankStatusLookup)
	if !ok || user.BankAccountID == "" {
		return user, false
	}
	payload, err := lookup.Lookup(ctx, user.BankAccountID)
	if err != nil {
		log.Printf("onboarding: pey lookup %s: %v", user.ID, err)
		return user, false
	}
	return domain.ApplyPeyPayload(user, payload)
}

func persistBankAccount(repository domain.Repository, user domain.User) (domain.User, error) {
	recorded, err := repository.RecordBankAccount(user)
	if err == nil {
		return recorded, nil
	}
	return repository.RecordBankAccount(user)
}
