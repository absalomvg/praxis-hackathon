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
	FieldNote        = "note"
	FieldTags        = "tags"
	FieldMethod      = "method"
	FieldVersion     = "version"
	FieldPaidAt      = "paidAt"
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
	MessageAccount            = "Tu cuenta CLABE aún se está activando para recibir CoDi®. Revisa tu Perfil o intenta verificar el estatus."
	MessageVendorMissing      = "No se encontró el vendedor."
	MessagePaymentMissing     = "No se encontró el cobro."
	MessageClientArchived     = "Este cliente está archivado. Restáuralo para cobrarle."
	MessageSession            = "Inicia sesión para consultar tus cobros."
	MessageVersionConflict    = "El cobro cambió mientras lo editabas. Vuelve a cargarlo e inténtalo de nuevo."
	MessageNotEditable        = "Este cobro ya no se puede editar."
	MessageNotCancellable     = "Solo se pueden cancelar cobros pendientes."
	MessageNotPayable         = "Solo se pueden marcar como pagados cobros pendientes."
	MessageNotRemindable      = "Solo se puede recordar un cobro pendiente."
	MessagePaymentInProgress  = "Hay un pago CoDi en curso para este cobro. Espera a que venza o se pague."
	MessageManualMethod       = "Elige efectivo, transferencia u otro."
	MessagePaidAt             = "Usa una fecha y hora válidas que no sean futuras."
	MessageVersion            = "Envía la versión actual del cobro."
	MessageNothingToEdit      = "Envía al menos un campo para editar."
	MessageNote               = "Usa un máximo de 500 caracteres."
	MessageTags               = "Usa hasta 10 etiquetas de 30 caracteres."
	MessagePartialAmount      = "Ingresa un abono entre $0.01 y el saldo pendiente."
	MessageReminderTooSoon    = "Ya registraste un recordatorio de este cobro en las últimas 24 horas."
	MessageReminderNoPhone    = "El cliente no tiene teléfono para enviarle el recordatorio."
	MessageWebhookRead        = "No fue posible leer la notificación."
	MessageWebhookSignature   = "Firma de webhook inválida."
	MessageWebhookStale       = "La notificación está fuera de la ventana de tiempo permitida."
	MessageWebhookUnavailable = "Las notificaciones de Pey no están configuradas."
	MessageLinks              = "Por cumplimiento sin custodia de fondos, solo están activos los cobros CoDi® directos a tu CLABE (QR CoDi® o CoDi® al celular)."
	MessageSave               = "No fue posible crear el cobro."
	MessagePey                = "No pudimos generar el cobro en este momento. Intenta de nuevo en unos segundos."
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
	MinAmountCents        = 1
	NoteMaxRunes          = 500
	MaxTags               = 10
	TagMaxRunes           = 30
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

// Códigos de error que la interfaz usa para decidir qué hacer (ApiError.code).
const (
	CodeVersionConflict   = "version_conflict"
	CodeFieldNotEditable  = "field_not_editable"
	CodeChargeNotPayable  = "charge_not_payable"
	CodeNotCancellable    = "charge_not_cancellable"
	CodeNotRemindable     = "charge_not_remindable"
	CodePaymentInProgress = "payment_in_progress"
	CodeReminderTooSoon   = "reminder_too_soon"
)

// Recordatorios: el backend los registra y arma el mensaje; el negocio los envía desde su WhatsApp.
const (
	ReminderCooldownSeconds = 24 * 60 * 60
	WhatsAppURL             = "https://wa.me/"
	MexicoCountryCode       = "52"
	// ReminderTemplate: cliente, concepto, monto con formato y, si hay enlace vigente, la línea del enlace.
	ReminderTemplate = "Hola %s, te comparto un recordatorio amable de tu pago pendiente de %s por %s MXN.%s ¡Muchas gracias!"
	ReminderLinkLine = " Puedes pagar aquí: %s."
)

// FirstVersion es la versión de un cobro recién creado; cada cambio la incrementa.
const FirstVersion = 1

const DueDateLayout = "2006-01-02"

// WebhookToleranceSeconds es la diferencia máxima entre webhook-timestamp y el reloj
// del servidor; fuera de ella la notificación se rechaza (protege contra reenvíos).
const WebhookToleranceSeconds = 5 * 60
