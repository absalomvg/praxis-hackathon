package domain

import "context"

// Account es la cuenta Pey del vendedor leída de su alta.
type Account struct {
	BankAccountID string
	CodiStatus    string
}

// Client es un cliente guardado para ese vendedor.
type Client struct {
	ID    string
	Name  string
	Phone string
	Email string
	// Archived: el cliente está inactivo y no recibe cobros nuevos.
	Archived bool
}

// VendorSource lee la cuenta del alta. No la modifica y no lee clientes.
type VendorSource interface {
	Account(vendorID string) (Account, bool, error)
}

// ClientDirectory lee los clientes de ese vendedor. No los modifica.
type ClientDirectory interface {
	Find(vendorID, clientID string) (Client, bool, error)
	List(vendorID string) ([]Client, error)
}

// Collector envía a Pey el cuerpo que el dominio ya armó.
type Collector interface {
	Collect(context.Context, string, []byte) ([]byte, error)
}

// Links son las páginas HTTPS a las que Pey devuelve al pagador.
type Links struct {
	Success string
	Back    string
}

// Request es el cobro que pide la pantalla.
type Request struct {
	VendorID    string `json:"onboardingId"`
	ClientID    string `json:"clientId,omitempty"`
	ClientName  string `json:"clientName"`
	ClientPhone string `json:"clientPhone,omitempty"`
	ClientEmail string `json:"clientEmail,omitempty"`
	Concept     string `json:"concept"`
	AmountCents int64  `json:"amountCents"`
	DueDate     string `json:"dueDate,omitempty"`
	Method      string `json:"method"`
}

// Payment es el cobro: lo que el cliente le debe al vendedor. Sobrevive a sus intentos en
// Pey (un QR vencido no cancela la deuda). Version crece con cada cambio.
type Payment struct {
	ID             string
	VendorID       string
	ClientID       string
	ClientName     string
	ClientPhone    string
	ClientEmail    string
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
	// Attempt es el intento vigente en Pey (el más reciente).
	Attempt Attempt
}

// Repository guarda los cobros con sus intentos y su bitácora. Cada escritura es atómica y
// escribe su evento en la misma transacción (Create → charge_created, Settle → payment_received).
type Repository interface {
	// Allocate reserva el id del cobro antes de llamar a Pey.
	Allocate() (string, error)
	// Create guarda el cobro y su primer intento.
	Create(Payment) (Payment, error)
	// Find devuelve el cobro con su intento vigente.
	Find(paymentID string) (Payment, bool, error)
	// ListByVendor devuelve los cobros del vendedor, más recientes primero.
	ListByVendor(vendorID string) ([]Payment, error)
	// SettleByReference marca pagados el intento que coincide (por id de Pey o id del cobro) y su cobro.
	SettleByReference(peyID, paymentID, paidAt string) (Payment, bool, error)
	// AcceptSettlement registra webhookID y marca pagado el cobro en la misma transacción.
	// duplicate es true si ese id ya estaba guardado. matched es false cuando no hay intento;
	// el id se guarda solo después de que esa búsqueda responde sin filas. Un webhookID vacío
	// liquida sin registrar. Un cobro ya pagado guarda el id y devuelve el cobro actual.
	AcceptSettlement(webhookID, peyID, paymentID, paidAt string) (payment Payment, matched bool, duplicate bool, err error)
	// RecordWebhook registra webhook-id; true si ya se había procesado.
	// Lo usan los eventos que no liquidan un cobro. La liquidación usa AcceptSettlement.
	RecordWebhook(webhookID string) (alreadyProcessed bool, err error)
	// Apply guarda un cambio y su evento solo si el cobro sigue en Change.ExpectedVersion
	// (ErrVersionConflict si no). Con NewAttempt reemplaza los intentos activos.
	Apply(Change) (Payment, error)
	// EventsByVendor devuelve la bitácora del vendedor, más recientes primero, después de cursor.
	EventsByVendor(vendorID string, after EventCursor, limit int) ([]Event, error)
	// EventsByPayment devuelve la bitácora de un cobro, más recientes primero.
	EventsByPayment(paymentID string) ([]Event, error)
	// DeleteByVendor borra los cobros, sus intentos y su bitácora. No toca pey_webhooks:
	// son la idempotencia global de Pey, no un dato del contratista. Un id vacío no borra nada.
	DeleteByVendor(vendorID string) error
	// SavePoster guarda el QR fijo del cartel. Un mismo id de Pey se guarda una sola vez.
	SavePoster(Poster) error
	// FindPoster busca el cartel por el id que Pey devolvió al crearlo.
	FindPoster(peyID string) (Poster, bool, error)
	// CreatePosterPayment registra webhookID y crea un cobro ya pagado por ese cartel.
	// duplicate es true si ese webhook ya estaba guardado; entonces no crea otro cobro.
	CreatePosterPayment(webhookID string, poster Poster, amountCents int64, paidAt string) (Payment, bool, error)
}

// Poster es el QR CoDi fijo de un negocio. El monto llega después, en el webhook de Pey.
type Poster struct {
	VendorID      string
	PeyID         string
	Concept       string
	QRString      string
	BankAccountID string
	CreatedAt     string
}

// Result es el cobro que Pey aceptó.
type Result struct {
	PeyID   string
	LinkURL string
	QR      string
	Image   string
}

// WebhookPolicy decide cómo se aceptan las notificaciones de Pey.
// Con Secret se exige firma y timestamp vigente. Sin Secret, Required indica que Pey
// está activo y por lo tanto ninguna notificación sin firma se acepta.
type WebhookPolicy struct {
	Secret   string
	Required bool
}

// Accepting indica si, sin secreto, todavía se aceptan notificaciones (solo desarrollo local).
func (policy WebhookPolicy) Accepting() bool {
	return policy.Secret != "" || !policy.Required
}

// Signed indica si las notificaciones deben traer firma válida.
func (policy WebhookPolicy) Signed() bool {
	return policy.Secret != ""
}
