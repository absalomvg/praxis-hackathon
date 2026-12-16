package payments

import (
	"context"
	"contractors-platform/backend/internal/modules/payments/application"
	"contractors-platform/backend/internal/modules/payments/domain"
	"contractors-platform/backend/internal/modules/payments/presentation"
	"contractors-platform/backend/internal/platform/access"
	"net/http"
	"time"
)

// Charge es el cobro que otros módulos pueden leer. Sin datos de Pey ni cuenta bancaria.
type Charge struct {
	ID             string
	VendorID       string
	ClientID       string
	ClientName     string
	ClientPhone    string
	Concept        string
	AmountCents    int64
	PaidCents      int64
	DueDate        string
	Note           string
	Tags           []string
	Status         string
	Version        int
	PaidMethod     string
	PaidAt         string
	CancelledAt    string
	ReminderCount  int
	LastReminderAt string
	CreatedAt      string
	UpdatedAt      string
	// EditableFields son los campos que el negocio puede editar ahora (nombres JSON).
	EditableFields []string
}

// Event es una entrada de la bitácora de cobros.
type Event struct {
	ID          string
	ChargeID    string
	Type        string
	AmountCents int64
	// Method: método del intento al crear; método de pago al pagarse.
	Method string
	At     string
}

// Cursor marca dónde continúa una página de la bitácora.
type Cursor struct {
	At string
	ID string
}

// Ledger lee cobros y su bitácora del vendedor dueño; lo ajeno responde como inexistente.
type Ledger interface {
	Charges(vendorID string) ([]Charge, error)
	Charge(vendorID, chargeID string) (Charge, bool, error)
	Activity(vendorID string, after Cursor, limit int) ([]Event, error)
	History(vendorID, chargeID string) ([]Event, bool, error)
}

// Commands cambia cobros del vendedor. Los errores son los de abajo o fieldErrors (422).
type Commands interface {
	Cancel(vendorID, chargeID string, version int) (Charge, error)
	PayManually(vendorID, chargeID string, version int, method, paidAt string, amountCents *int64, note *string) (Charge, map[string]string, error)
	Edit(vendorID, chargeID string, version int, concept, dueDate *string, amountCents *int64, note *string, tags *[]string) (Charge, map[string]string, error)
}

// Errores públicos de Commands.
var (
	ErrChargeNotFound    = domain.ErrPaymentNotFound
	ErrVersionConflict   = domain.ErrVersionConflict
	ErrNotEditable       = domain.ErrNotEditable
	ErrNotCancellable    = domain.ErrNotCancellable
	ErrNotPayable        = domain.ErrNotPayable
	ErrPaymentInProgress = domain.ErrPaymentInProgress
)

// CreateCharge es el cobro que otro módulo pide crear. El método es PAYMENT_LINK o CODI_PUSH.
type CreateCharge struct {
	VendorID    string
	ClientID    string
	Concept     string
	AmountCents int64
	DueDate     string
	Method      string
}

// Module expone las capacidades públicas del módulo de cobros.
type Module struct {
	Ledger   Ledger
	Commands Commands
	// RemoveForVendor borra cobros, intentos y bitácora del vendedor.
	RemoveForVendor func(vendorID string) error
	create          *application.CreatePayment
}

// BankAccountUpdater procesa notificaciones bank.account.updated de Pey.
type BankAccountUpdater = presentation.BankAccountUpdater

// Register publica crear, listar y leer cobros, recordar (POST .../remind), pedir otro intento
// en Pey (POST .../attempts) y el webhook de Pey, y devuelve la lectura y los comandos públicos.
func Register(mux *http.ServeMux, repository domain.Repository, vendors domain.VendorSource, clients domain.ClientDirectory, collector domain.Collector, links domain.Links, webhooks domain.WebhookPolicy, now func() time.Time, guard access.Guard, onBankUpdated ...BankAccountUpdater) Module {
	create := application.NewCreatePayment(repository, vendors, clients, collector, links, now)
	handler := presentation.New(create)
	read := application.NewReadPayment(repository, now)
	actions := application.NewChargeActions(repository, now)
	removal := application.NewRemoval(repository)
	mux.HandleFunc("POST /api/payments", guard.Session(handler.Create))
	mux.HandleFunc("POST /api/payments/poster-qr", guard.Session(presentation.PosterQR(application.NewCreatePosterQR(vendors, collector, repository))))
	mux.HandleFunc("GET /api/payments", guard.Session(presentation.List(read)))
	mux.HandleFunc("GET /api/payments/{paymentId}", guard.Session(presentation.Find(read)))
	mux.HandleFunc("POST /api/payments/{paymentId}/remind", guard.Session(presentation.Remind(actions)))
	mux.HandleFunc("POST /api/payments/{paymentId}/attempts", guard.Session(presentation.NewAttempt(application.NewRequestAttempt(repository, vendors, collector, links, now))))
	mux.HandleFunc("POST /api/webhooks/pey", presentation.PeyWebhook(repository, webhooks, now, onBankUpdated...))
	return Module{
		Ledger:          ledger{read: application.NewLedger(repository)},
		Commands:        commands{actions: actions},
		RemoveForVendor: removal.ForVendor,
		create:          create,
	}
}

// CreateCharge pide el cobro a Pey y lo guarda. fieldErrors es 422; ErrCollector es fallo de Pey.
func (module Module) CreateCharge(ctx context.Context, input CreateCharge) (string, map[string]string, error) {
	if module.create == nil {
		return "", nil, domain.ErrCollector
	}
	view, fields, err := module.create.Create(ctx, domain.Request{
		VendorID: input.VendorID, ClientID: input.ClientID, Concept: input.Concept,
		AmountCents: input.AmountCents, DueDate: input.DueDate, Method: input.Method,
	})
	return view.ID, fields, err
}

type ledger struct{ read *application.Ledger }

func (facade ledger) Charges(vendorID string) ([]Charge, error) {
	payments, err := facade.read.Charges(vendorID)
	if err != nil {
		return nil, err
	}
	charges := make([]Charge, 0, len(payments))
	for _, payment := range payments {
		charges = append(charges, toCharge(payment))
	}
	return charges, nil
}

func (facade ledger) Charge(vendorID, chargeID string) (Charge, bool, error) {
	payment, found, err := facade.read.Charge(vendorID, chargeID)
	return toCharge(payment), found, err
}

func (facade ledger) Activity(vendorID string, after Cursor, limit int) ([]Event, error) {
	events, err := facade.read.Activity(vendorID, domain.EventCursor{At: after.At, ID: after.ID}, limit)
	return toEvents(events), err
}

func (facade ledger) History(vendorID, chargeID string) ([]Event, bool, error) {
	events, found, err := facade.read.History(vendorID, chargeID)
	return toEvents(events), found, err
}

type commands struct{ actions *application.ChargeActions }

func (facade commands) Cancel(vendorID, chargeID string, version int) (Charge, error) {
	payment, err := facade.actions.Cancel(vendorID, chargeID, domain.VersionRequest{Version: version})
	return toCharge(payment), err
}

func (facade commands) PayManually(vendorID, chargeID string, version int, method, paidAt string, amountCents *int64, note *string) (Charge, map[string]string, error) {
	payment, fieldErrors, err := facade.actions.PayManually(vendorID, chargeID, domain.ManualPayment{Version: version, Method: method, PaidAt: paidAt, AmountCents: amountCents, Note: note})
	return toCharge(payment), fieldErrors, err
}

func (facade commands) Edit(vendorID, chargeID string, version int, concept, dueDate *string, amountCents *int64, note *string, tags *[]string) (Charge, map[string]string, error) {
	payment, fieldErrors, err := facade.actions.Edit(vendorID, chargeID, domain.Edit{Version: version, Concept: concept, DueDate: dueDate, AmountCents: amountCents, Note: note, Tags: tags})
	return toCharge(payment), fieldErrors, err
}

func toCharge(payment domain.Payment) Charge {
	return Charge{
		ID: payment.ID, VendorID: payment.VendorID, ClientID: payment.ClientID, ClientName: payment.ClientName,
		ClientPhone: payment.ClientPhone, Concept: payment.Concept, AmountCents: payment.AmountCents, PaidCents: payment.PaidCents,
		DueDate: payment.DueDate, Note: payment.Note, Tags: payment.Tags, Status: payment.Status, Version: payment.Version, PaidMethod: payment.PaidMethod,
		PaidAt: payment.PaidAt, CancelledAt: payment.CancelledAt, ReminderCount: payment.ReminderCount,
		LastReminderAt: payment.LastReminderAt, CreatedAt: payment.CreatedAt, UpdatedAt: payment.UpdatedAt,
		EditableFields: domain.EditableFields(payment),
	}
}

func toEvents(events []domain.Event) []Event {
	public := make([]Event, 0, len(events))
	for _, event := range events {
		public = append(public, Event{ID: event.ID, ChargeID: event.PaymentID, Type: event.Type, AmountCents: event.AmountCents, Method: event.Method, At: event.At})
	}
	return public
}
