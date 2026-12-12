package application

import (
	"context"
	"contractors-platform/backend/internal/modules/payments/definitions"
	"contractors-platform/backend/internal/modules/payments/domain"
	"strings"
	"time"
)

// RequestAttempt pide a Pey un intento nuevo (otro QR, enlace o cobro directo) para un cobro
// pendiente cuyo intento ya no está en curso. El cobro y su deuda no cambian.
type RequestAttempt struct {
	repository domain.Repository
	vendors    domain.VendorSource
	collector  domain.Collector
	links      domain.Links
	now        func() time.Time
}

// NewRequestAttempt prepara el acto con el almacén, la cuenta del vendedor, Pey y el reloj.
func NewRequestAttempt(repository domain.Repository, vendors domain.VendorSource, collector domain.Collector, links domain.Links, now func() time.Time) *RequestAttempt {
	if now == nil {
		now = time.Now
	}
	return &RequestAttempt{repository: repository, vendors: vendors, collector: collector, links: links, now: now}
}

// Request revisa el cobro y la cuenta, llama a Pey y guarda el intento nuevo con su evento.
func (act *RequestAttempt) Request(ctx context.Context, vendorID, paymentID string, request domain.AttemptRequest) (domain.View, map[string]string, error) {
	payment, err := loadOwned(act.repository, vendorID, paymentID)
	if err != nil {
		return domain.View{}, nil, err
	}
	method := strings.TrimSpace(request.Method)
	if !domain.KnownMethod(method) {
		return domain.View{}, map[string]string{definitions.FieldMethod: definitions.MessageMethod}, nil
	}
	if fieldErrors := domain.DirectPhoneReady(payment, method); len(fieldErrors) > 0 {
		return domain.View{}, fieldErrors, nil
	}
	if method == definitions.MethodCodiPush && payment.AmountCents > definitions.PushMaxCents {
		return domain.View{}, map[string]string{definitions.FieldAmount: definitions.MessagePushAmount}, nil
	}
	now := act.now()
	if err := domain.CanRequestAttempt(payment, now); err != nil {
		return domain.View{}, nil, err
	}
	account, found, err := act.vendors.Account(vendorID)
	if err != nil {
		return domain.View{}, nil, err
	}
	if !found {
		return domain.View{}, nil, domain.ErrVendorNotFound
	}
	if !domain.AccountReady(account) {
		return domain.View{}, map[string]string{definitions.FieldMethod: definitions.MessageAccount}, nil
	}
	if method == definitions.MethodPaymentLink && !domain.LinksReady(act.links) {
		return domain.View{}, map[string]string{definitions.FieldMethod: definitions.MessageLinks}, nil
	}
	attempt, err := requestAttempt(ctx, act.collector, act.links, payment, method, account.BankAccountID, now)
	if err != nil {
		return domain.View{}, nil, err
	}
	change, err := domain.NextAttempt(payment, attempt, now)
	if err != nil {
		return domain.View{}, nil, err
	}
	saved, err := act.repository.Apply(change)
	if err != nil {
		return domain.View{}, nil, err
	}
	return domain.Present(saved, now), nil, nil
}
