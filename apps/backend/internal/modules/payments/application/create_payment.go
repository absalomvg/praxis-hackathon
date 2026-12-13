package application

import (
	"context"
	"contractors-platform/backend/internal/modules/payments/definitions"
	"contractors-platform/backend/internal/modules/payments/domain"
	"strings"
	"time"
)

// CreatePayment arma el cobro, lo dirige a la cuenta del vendedor y lo guarda si Pey lo acepta.
type CreatePayment struct {
	repository domain.Repository
	vendors    domain.VendorSource
	clients    domain.ClientDirectory
	collector  domain.Collector
	links      domain.Links
	now        func() time.Time
}

// NewCreatePayment prepara el acto con el almacén, la cuenta, los clientes y Pey.
func NewCreatePayment(repository domain.Repository, vendors domain.VendorSource, clients domain.ClientDirectory, collector domain.Collector, links domain.Links, now func() time.Time) *CreatePayment {
	if now == nil {
		now = time.Now
	}
	return &CreatePayment{repository: repository, vendors: vendors, clients: clients, collector: collector, links: links, now: now}
}

// Create valida el pedido de la pantalla, carga el cliente y la cuenta de ese vendedor y crea el cobro en Pey.
func (act *CreatePayment) Create(ctx context.Context, input domain.Request) (domain.View, map[string]string, error) {
	payment, method, fieldErrors := domain.Build(input)
	if len(fieldErrors) > 0 {
		return domain.View{}, fieldErrors, nil
	}
	client, fieldErrors, err := act.resolveClient(payment)
	if err != nil || len(fieldErrors) > 0 {
		return domain.View{}, fieldErrors, err
	}
	payment = domain.ApplyClient(payment, client)
	if fieldErrors = domain.DirectPhoneReady(payment, method); len(fieldErrors) > 0 {
		return domain.View{}, fieldErrors, nil
	}
	account, found, err := act.vendors.Account(payment.VendorID)
	if err != nil {
		return domain.View{}, nil, err
	}
	if !found {
		return domain.View{}, nil, domain.ErrVendorNotFound
	}
	if !domain.AccountReady(account) {
		return domain.View{}, map[string]string{domain.MethodField(): domain.AccountMessage()}, nil
	}
	if method == definitions.MethodPaymentLink && !domain.LinksReady(act.links) {
		return domain.View{}, map[string]string{domain.MethodField(): domain.LinksMessage()}, nil
	}
	payment.ID, err = act.repository.Allocate()
	if err != nil {
		return domain.View{}, nil, err
	}
	now := act.now()
	payment = domain.Created(payment, now)
	payment.Attempt, err = requestAttempt(ctx, act.collector, act.links, payment, method, account.BankAccountID, now)
	if err != nil {
		return domain.View{}, nil, err
	}
	saved, err := act.repository.Create(payment)
	if err != nil {
		return domain.View{}, nil, err
	}
	return domain.Present(saved, now), nil, nil
}

func (act *CreatePayment) resolveClient(payment domain.Payment) (domain.Client, map[string]string, error) {
	if strings.TrimSpace(payment.ClientID) != "" {
		client, found, err := act.clients.Find(payment.VendorID, payment.ClientID)
		if err != nil {
			return domain.Client{}, nil, err
		}
		if !found {
			return domain.Client{}, map[string]string{domain.ClientIDField(): domain.ClientMissingMessage()}, nil
		}
		if client.Archived {
			return domain.Client{}, map[string]string{domain.ClientIDField(): domain.ClientArchivedMessage()}, nil
		}
		return client, nil, nil
	}
	if strings.EqualFold(strings.TrimSpace(payment.ClientName), "Cliente general") {
		return domain.Client{
			Name:  "Cliente general",
			Phone: strings.TrimSpace(payment.ClientPhone),
			Email: strings.TrimSpace(payment.ClientEmail),
		}, nil, nil
	}
	clients, err := act.clients.List(payment.VendorID)
	if err != nil {
		return domain.Client{}, nil, err
	}
	client, ok := domain.MatchClient(clients, payment.ClientName, payment.ClientPhone)
	if !ok {
		return domain.Client{}, map[string]string{domain.ClientField(): domain.ClientMissingMessage()}, nil
	}
	return client, nil, nil
}
