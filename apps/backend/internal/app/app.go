package app

import (
	"context"
	"contractors-platform/backend/internal/modules/accounts"
	accdomain "contractors-platform/backend/internal/modules/accounts/domain"
	accinfra "contractors-platform/backend/internal/modules/accounts/infrastructure"
	"contractors-platform/backend/internal/modules/clients"
	clientsinfra "contractors-platform/backend/internal/modules/clients/infrastructure"
	"contractors-platform/backend/internal/modules/dashboard"
	"contractors-platform/backend/internal/modules/groups"
	groupsinfra "contractors-platform/backend/internal/modules/groups/infrastructure"
	"contractors-platform/backend/internal/modules/onboarding"
	onbdef "contractors-platform/backend/internal/modules/onboarding/definitions"
	onbdomain "contractors-platform/backend/internal/modules/onboarding/domain"
	onbinfra "contractors-platform/backend/internal/modules/onboarding/infrastructure"
	"contractors-platform/backend/internal/modules/payments"
	paymentsdomain "contractors-platform/backend/internal/modules/payments/domain"
	paymentsinfra "contractors-platform/backend/internal/modules/payments/infrastructure"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"
)

// Dependencies wires storage, external clients, and authentication policy into the API.
type Dependencies struct {
	Onboardings    onbdomain.Repository
	Accounts       accdomain.Repository
	Clients        clients.Repository
	ClientVendors  clients.Vendors
	Groups         groups.Repository
	Payments       paymentsdomain.Repository
	PaymentVendors paymentsdomain.VendorSource
	Collector      paymentsdomain.Collector
	Links          paymentsdomain.Links
	WebhookSecret  string
	// ScheduleTickSecret autoriza POST /internal/schedules/tick. Vacío rechaza el reloj.
	ScheduleTickSecret string
	// Ready comprueba la base. Nil mantiene el health de los tests en memoria.
	Ready func(context.Context) error
	// ProContractorIDs son los negocios con plan pro (asignación administrativa, sin cobro).
	ProContractorIDs []string
	// PeyEnabled exige webhooks firmados: sin WebhookSecret se rechazan todos.
	PeyEnabled bool
	Banks      onbdomain.BankRegistrar
	Hasher     accdomain.PINHasher
	Mailer     accdomain.Mailer
	Policy     accdomain.Policy
	Clock      accdomain.Clock
}

// New builds the API with in-memory storage, strict auth policy, fast test PBKDF2, and no Pey key.
func New() http.Handler {
	handler, err := NewWith(Dependencies{
		Onboardings: onbinfra.NewMemoryRepository(),
		Accounts:    accinfra.NewMemoryRepository(),
		Banks:       onbinfra.NewUnavailablePey(),
		Hasher:      accounts.NewPBKDF2Hasher(1_000),
		Mailer:      accounts.NewLogMailer(),
		Policy:      accdomain.StrictPolicy(),
		Clock:       time.Now,
	})
	if err != nil {
		panic(err)
	}
	return handler
}

// NewWith builds the API with explicit dependencies and seeds the demo account when enabled.
func NewWith(deps Dependencies) (http.Handler, error) {
	if deps.Clients == nil {
		deps.Clients = clientsinfra.NewMemoryRepository()
	}
	if deps.Groups == nil {
		deps.Groups = groupsinfra.NewMemoryRepository()
	}
	if deps.ClientVendors == nil {
		deps.ClientVendors = vendorGate{repository: deps.Onboardings}
	}
	if deps.Payments == nil {
		deps.Payments = paymentsinfra.NewMemoryRepository()
	}
	if deps.PaymentVendors == nil {
		deps.PaymentVendors = paymentVendorGate{repository: deps.Onboardings}
	}
	if lookup, ok := deps.Banks.(bankStatusLookup); ok && deps.Onboardings != nil {
		deps.PaymentVendors = refreshingVendorSource{
			base:       deps.PaymentVendors,
			repository: deps.Onboardings,
			lookup:     lookup,
		}
	}
	if deps.Collector == nil {
		deps.Collector = paymentsinfra.UnavailableCollector{}
	}

	eraser := &accountErasure{}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", func(writer http.ResponseWriter, request *http.Request) {
		if deps.Ready != nil {
			if err := deps.Ready(request.Context()); err != nil {
				log.Printf("health: database ping failed: %v", err)
				writer.Header().Set("Content-Type", "application/json")
				writer.WriteHeader(http.StatusServiceUnavailable)
				_ = json.NewEncoder(writer).Encode(healthResponse{Status: "unavailable"})
				return
			}
		}
		writer.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(writer).Encode(healthResponse{Status: "ok"})
	})
	acc := accounts.Register(mux, accounts.Deps{
		Repository: deps.Accounts,
		Hasher:     deps.Hasher,
		Mailer:     deps.Mailer,
		Policy:     deps.Policy,
		Clock:      deps.Clock,
		Erasure:    eraser,
	})
	// clients needs the plan that onboarding owns, and onboarding needs the clients directory:
	// the cycle is closed here, once onboarding is registered.
	plans := &clientPlans{}
	directory := clients.Register(mux, deps.Clients, deps.ClientVendors, plans, acc.Guard)
	clientAdapter := onboardingClients{directory: directory}
	onb := onboarding.Register(mux, deps.Onboardings, deps.Banks, acc.Owners, clientAdapter, deps.ProContractorIDs, acc.Guard)
	plans.source = onb.Plans
	charges := payments.Register(
		mux, deps.Payments, deps.PaymentVendors, paymentsClients{directory: directory},
		deps.Collector, deps.Links,
		paymentsdomain.WebhookPolicy{Secret: deps.WebhookSecret, Required: deps.PeyEnabled},
		deps.Clock, acc.Guard,
		bankWebhookUpdater(deps.Onboardings),
	)
	automation := groups.Register(mux, deps.Groups, groupsMembers{directory: directory}, groupsCharger{charges: charges}, deps.Clock, acc.Guard, paymentsdomain.LinksReady(deps.Links))
	mux.HandleFunc("POST /internal/schedules/tick", scheduleTick(automation, deps.ScheduleTickSecret))
	eraser.groups = automation.RemoveForVendor
	eraser.payments = charges.RemoveForVendor
	eraser.clients = directory
	eraser.onboarding = onb.Remove
	dashboard.Register(mux, dashboardSources(onb.Reader, onb.Plans, charges, directory, deps.Clock, paymentsdomain.LinksReady(deps.Links)), acc.Guard)
	return WrapSecurity(mux), nil
}

// vendorGate answers whether the onboarding repository already has that vendor.
type vendorGate struct{ repository onbdomain.Repository }

func (gate vendorGate) Exists(id string) (bool, error) {
	if id == "" {
		return false, nil
	}
	_, found := gate.repository.Find(id)
	return found, nil
}

type bankStatusLookup interface {
	Lookup(ctx context.Context, bankAccountID string) ([]byte, error)
}

// healthResponse es el cuerpo público de GET /api/health (HealthResponse en OpenAPI).
type healthResponse struct {
	Status string `json:"status"`
}

func scheduleTick(automation groups.Module, secret string) http.HandlerFunc {
	expected := strings.TrimSpace(secret)
	return func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "application/json")
		if expected == "" {
			writer.WriteHeader(http.StatusServiceUnavailable)
			_ = json.NewEncoder(writer).Encode(map[string]string{"message": "Las ejecuciones programadas no están configuradas."})
			return
		}
		token := strings.TrimPrefix(request.Header.Get("Authorization"), "Bearer ")
		if subtle.ConstantTimeCompare([]byte(token), []byte(expected)) != 1 {
			writer.WriteHeader(http.StatusUnauthorized)
			_ = json.NewEncoder(writer).Encode(map[string]string{"message": "No autorizado."})
			return
		}
		ran, failed, err := automation.RunDue(request.Context())
		if err != nil {
			writer.WriteHeader(http.StatusInternalServerError)
			_ = json.NewEncoder(writer).Encode(map[string]string{"message": "No fue posible generar los cobros."})
			return
		}
		_ = json.NewEncoder(writer).Encode(map[string]int{"ran": ran, "failed": failed})
	}
}

type paymentVendorGate struct{ repository onbdomain.Repository }

func (gate paymentVendorGate) Account(vendorID string) (paymentsdomain.Account, bool, error) {
	user, found := gate.repository.Find(vendorID)
	if !found {
		return paymentsdomain.Account{}, false, nil
	}
	return paymentsdomain.Account{
		BankAccountID: user.BankAccountID,
		CodiStatus:    user.CodiStatus,
	}, true, nil
}

// refreshingVendorSource syncs pending Pey bank account statuses on demand before creating a payment.
type refreshingVendorSource struct {
	base       paymentsdomain.VendorSource
	repository onbdomain.Repository
	lookup     bankStatusLookup
}

func (source refreshingVendorSource) Account(vendorID string) (paymentsdomain.Account, bool, error) {
	account, found, err := source.base.Account(vendorID)
	if err != nil || !found || account.BankAccountID == "" || bankRefreshSettled(account.CodiStatus) {
		return account, found, err
	}
	syncBankStatus(context.Background(), source.repository, source.lookup, vendorID)
	return source.base.Account(vendorID)
}

func bankRefreshSettled(status string) bool {
	return status == onbdef.CodiActive || status == onbdef.CodiError
}

type bankAccountFinder interface {
	FindByBankAccountID(bankAccountID string) (onbdomain.User, bool)
}

func bankWebhookUpdater(repository onbdomain.Repository) payments.BankAccountUpdater {
	finder, ok := repository.(bankAccountFinder)
	if !ok || repository == nil {
		return nil
	}
	return func(_ context.Context, bankAccountID, codiStatus string) (bool, error) {
		if bankAccountID == "" || codiStatus == "" {
			return false, nil
		}
		user, found := finder.FindByBankAccountID(bankAccountID)
		if !found {
			return false, nil
		}
		if user.CodiStatus == codiStatus {
			return true, nil
		}
		updated, attachOK := onbdomain.AttachBankAccount(user, onbdomain.BankAccount{
			ID:     bankAccountID,
			Status: codiStatus,
		})
		if !attachOK {
			return false, nil
		}
		if _, err := repository.RecordBankAccount(updated); err != nil {
			return false, err
		}
		log.Printf("onboarding: bank.account.updated vendor=%s status=%s", user.ID, codiStatus)
		return true, nil
	}
}

// syncBankStatus asks Pey for the current CLABE status and lets onboarding store it.
// ACTIVE and ERROR are left alone.
func syncBankStatus(parent context.Context, repository onbdomain.Repository, lookup bankStatusLookup, vendorID string) {
	user, found := repository.Find(vendorID)
	if !found || user.BankAccountID == "" || bankRefreshSettled(user.CodiStatus) {
		return
	}
	ctx, cancel := context.WithTimeout(parent, 5*time.Second)
	defer cancel()
	payload, lookupErr := lookup.Lookup(ctx, user.BankAccountID)
	if lookupErr != nil {
		log.Printf("payments: lookup bank status %s (%s): %v", vendorID, user.BankAccountID, lookupErr)
		return
	}
	refreshed, ok := onbdomain.DecodeBankAccount(payload)
	if !ok || refreshed.Status == user.CodiStatus {
		return
	}
	updated, attachOK := onbdomain.AttachBankAccount(user, refreshed)
	if !attachOK {
		return
	}
	if _, saveErr := repository.RecordBankAccount(updated); saveErr != nil {
		log.Printf("payments: update refreshed bank status %s: %v", vendorID, saveErr)
	}
}

type bankRefreshList interface {
	BanksToRefresh() ([]onbdomain.User, error)
}

// StartBankRefresh looks up Pey about once a minute for onboarded businesses whose bank
// account exists and whose CoDi status is still pending. ACTIVE and ERROR stop the lookups.
func StartBankRefresh(ctx context.Context, repository onbdomain.Repository, banks any) {
	lookup, ok := banks.(bankStatusLookup)
	if !ok || lookup == nil || repository == nil {
		return
	}
	go func() {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("onboarding: StartBankRefresh panic recovered: %v", r)
			}
		}()
		refreshPendingBanks(ctx, repository, lookup)
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				refreshPendingBanks(ctx, repository, lookup)
			}
		}
	}()
}

func refreshPendingBanks(ctx context.Context, repository onbdomain.Repository, lookup bankStatusLookup) {
	list, ok := repository.(bankRefreshList)
	if !ok {
		return
	}
	users, err := list.BanksToRefresh()
	if err != nil {
		log.Printf("onboarding: list bank refreshes: %v", err)
		return
	}
	for _, user := range users {
		if ctx.Err() != nil {
			return
		}
		syncBankStatus(ctx, repository, lookup, user.ID)
	}
}

// clientPlans adapts onboarding.Plans to clients.Plans. source is set right after onboarding
// is registered, before the server handles any request.
type clientPlans struct{ source onboarding.Plans }

func (adapter *clientPlans) ActiveClientLimit(vendorID string) (int, error) {
	if adapter.source == nil {
		return 0, nil
	}
	plan, found := adapter.source.Plan(vendorID)
	if !found {
		return 0, clients.ErrVendorNotFound
	}
	return plan.ActiveClientLimit, nil
}

type onboardingClients struct{ directory clients.Directory }

func (adapter onboardingClients) SaveFirst(vendorID string, customer onbdomain.Customer) error {
	return adapter.directory.SaveFirst(vendorID, customer.Name, customer.Phone, customer.Email)
}

func (adapter onboardingClients) RemoveForVendor(vendorID string) error {
	return adapter.directory.RemoveForVendor(vendorID)
}

func (adapter onboardingClients) First(vendorID string) (onbdomain.Customer, bool, error) {
	record, found, err := adapter.directory.First(vendorID)
	if err != nil || !found {
		return onbdomain.Customer{}, false, err
	}
	return onbdomain.Customer{Name: record.Name, Phone: record.Phone, Email: record.Email}, true, nil
}

type paymentsClients struct{ directory clients.Directory }

func (adapter paymentsClients) Find(vendorID, clientID string) (paymentsdomain.Client, bool, error) {
	record, found, err := adapter.directory.Find(vendorID, clientID)
	if errors.Is(err, clients.ErrVendorNotFound) {
		return paymentsdomain.Client{}, false, paymentsdomain.ErrVendorNotFound
	}
	if err != nil || !found {
		return paymentsdomain.Client{}, false, err
	}
	return paymentClient(record), true, nil
}

func (adapter paymentsClients) List(vendorID string) ([]paymentsdomain.Client, error) {
	records, err := adapter.directory.List(vendorID)
	if errors.Is(err, clients.ErrVendorNotFound) {
		return nil, paymentsdomain.ErrVendorNotFound
	}
	if err != nil {
		return nil, err
	}
	clientsForVendor := make([]paymentsdomain.Client, 0, len(records))
	for _, record := range records {
		clientsForVendor = append(clientsForVendor, paymentClient(record))
	}
	return clientsForVendor, nil
}

func paymentClient(record clients.Record) paymentsdomain.Client {
	return paymentsdomain.Client{ID: record.ID, Name: record.Name, Phone: record.Phone, Email: record.Email, Archived: record.Archived}
}

type groupsMembers struct{ directory clients.Directory }

func (adapter groupsMembers) Find(vendorID, clientID string) (groups.Member, bool, error) {
	record, found, err := adapter.directory.Find(vendorID, clientID)
	if errors.Is(err, clients.ErrVendorNotFound) {
		return groups.Member{}, false, groups.ErrVendorNotFound
	}
	if err != nil || !found {
		return groups.Member{}, false, err
	}
	return groups.Member{ID: record.ID, Name: record.Name, Archived: record.Archived}, true, nil
}

type groupsCharger struct{ charges payments.Module }

func (adapter groupsCharger) Create(ctx context.Context, charge groups.Charge) (string, map[string]string, error) {
	id, fields, err := adapter.charges.CreateCharge(ctx, payments.CreateCharge{
		VendorID: charge.VendorID, ClientID: charge.ClientID, Concept: charge.Concept,
		AmountCents: charge.AmountCents, DueDate: charge.DueDate, Method: charge.Method,
	})
	if errors.Is(err, paymentsdomain.ErrCollector) {
		return "", fields, groups.ErrCollector
	}
	return id, fields, err
}
