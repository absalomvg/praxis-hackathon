// Package definitions guarda los nombres, límites y frases del cobro.
package definitions

const (
	FieldVendor      = "onboardingId"
	FieldClientID    = "clientId"
	FieldClientName  = "clientName"
	FieldClientPhone = "clientPhone"
	FieldClientEmail = "clientEmail"
	FieldConcept     = "concept"
	FieldAmount      = "amountCents"
	FieldDueDate     = "dueDate"
	FieldMethod      = "method"
)

const (
	MessageRequired           = "Este campo es obligatorio."
	MessageConcept            = "Usa entre 1 y 40 caracteres."
	MessageAmount             = "Ingresa un monto mayor a $0.00."
	MessagePushAmount         = "Ingresa un monto de hasta $1,000,000.00."
	MessageMethod             = "Elige un método de cobro."
	MessagePhone              = "Ingresa un teléfono de 7 a 15 dígitos."
	MessagePushPhone          = "El cliente no tiene un teléfono de 10 dígitos."
	MessageEmail              = "Ingresa un email válido."
	MessageDueDate            = "Elige una fecha válida."
	MessageClientMissing      = "Este cliente no está registrado."
	MessageAccount            = "La cuenta todavía no puede recibir CoDi."
	MessageVendorMissing      = "No se encontró el vendedor."
	MessagePaymentMissing     = "No se encontró el cobro."
	MessageClientArchived     = "Este cliente está archivado. Restáuralo para cobrarle."
	MessageSession            = "Inicia sesión para consultar tus cobros."
	MessageWebhookRead        = "No fue posible leer la notificación."
	MessageWebhookSignature   = "Firma de webhook inválida."
	MessageWebhookStale       = "La notificación está fuera de la ventana de tiempo permitida."
	MessageWebhookUnavailable = "Las notificaciones de Pey no están configuradas."
	MessageLinks              = "Los enlaces de pago no están disponibles por ahora. Usa un cobro CoDi."
	MessageSave               = "No fue posible crear el cobro."
	MessagePey                = "No fue posible crear el cobro en Pey."
	MessageReview             = "Revisa los campos del formulario."
	MessageJSON               = "El JSON es inválido o contiene campos desconocidos."
	MessageOneObject          = "Envía un único objeto JSON."
	MessageContentType        = "Usa Content-Type application/json."
	MessageTooLarge           = "El cuerpo de la solicitud es demasiado grande."
)

// Método del intento en Pey.
const (
	MethodPaymentLink = "PAYMENT_LINK"
	MethodCodiQR      = "CODI_QR"
	MethodCodiPush    = "CODI_PUSH"
	CodiActive        = "ACTIVE"
)

const (
	PeyAmount             = "amount"
	PeySuccessURL         = "successUrl"
	PeyBackURL            = "backUrl"
	PeyClientReference    = "clientReferenceId"
	PeyMetadata           = "metadata"
	PeyMetadataPaymentID  = "paymentId"
	PeyMetadataConcept    = "concept"
	PeyConcept            = "concept"
	PeyExpiration         = "expiration"
	PeyBankAccountID      = "bankAccountId"
	PeyPhoneNumber        = "phoneNumber"
	PeyID                 = "id"
	PeyTransactionID      = "transactionId"
	PeyURL                = "url"
	PeyQRString           = "qrString"
	PeyQRImage            = "qrImage"
	PeyPathPaymentLink    = "/payment-link/create"
	PeyPathCodiQR         = "/codi/qr"
	PeyPathCodiPush       = "/codi/pn"
	ConceptMaxRunes       = 40
	PhoneMinDigits        = 7
	PhoneMaxDigits        = 15
	PushPhoneDigits       = 10
	QRExpirationSeconds   = 360
	PushExpirationSeconds = 360
	PushMaxCents          = 100_000_000
)

// Estado del cobro: la deuda del cliente. "Vencido" no es estado: se deriva de dueDate.
const (
	ChargePending   = "pending"
	ChargePaid      = "paid"
	ChargeCancelled = "cancelled"
)

// Etiquetas del estado del cobro en GET/POST /api/payments (contrato PaymentIntent).
// Son la presentación del mismo estado guardado, no un segundo estado.
const (
	LabelPending   = "PENDING_PAYMENT"
	LabelPaid      = "SETTLED"
	LabelCancelled = "CANCELLED"
)

// Estado de un intento (una solicitud a Pey). Un cobro puede tener varios intentos;
// solo el más reciente está activo. "expired" no se guarda: se deriva de expiresAt.
const (
	AttemptActive     = "active"
	AttemptSuperseded = "superseded"
	AttemptPaid       = "paid"
	AttemptExpired    = "expired"
)

// Cómo se pagó el cobro. codi y card llegan por webhook de Pey; el resto lo registra el negocio.
const (
	PaidCodi     = "codi"
	PaidCard     = "card"
	PaidCash     = "cash"
	PaidTransfer = "transfer"
	PaidOther    = "other"
)

// Tipos de evento de la bitácora de cobros. Cada cambio de un cobro escribe uno, en la misma
// transacción. Coinciden con los tipos de actividad del dashboard.
const (
	EventChargeCreated   = "charge_created"
	EventChargeUpdated   = "charge_updated"
	EventPaymentReceived = "payment_received"
	EventReminderSent    = "reminder_sent"
	EventChargeCancelled = "charge_cancelled"
)

// FirstVersion es la versión de un cobro recién creado; cada cambio la incrementa.
const FirstVersion = 1

const DueDateLayout = "2006-01-02"

// WebhookToleranceSeconds es la diferencia máxima entre webhook-timestamp y el reloj
// del servidor; fuera de ella la notificación se rechaza (protege contra reenvíos).
const WebhookToleranceSeconds = 5 * 60
