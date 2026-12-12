// Package definitions guarda los nombres, límites y frases de grupos y cobros programados.
package definitions

const (
	FieldName             = "name"
	FieldDescription      = "description"
	FieldDefaultConcept   = "defaultConcept"
	FieldUnitAmountCents  = "unitAmountCents"
	FieldMemberIDs        = "memberIds"
	FieldDefaultFrequency = "defaultFrequency"
	FieldTitle            = "title"
	FieldTargetType       = "targetType"
	FieldTargetID         = "targetId"
	FieldConcept          = "concept"
	FieldFrequency        = "frequency"
	FieldNextRunDate      = "nextRunDate"
	FieldRunTime          = "runTime"
	FieldChannel          = "channel"
)

const (
	MessageRequired        = "Este campo es obligatorio."
	MessageName            = "Usa entre 1 y 255 caracteres."
	MessageDescription     = "Usa un máximo de 255 caracteres."
	MessageConcept         = "Usa entre 1 y 40 caracteres."
	MessageAmount          = "Ingresa un monto mayor a $0.00 y hasta $1,000,000.00."
	MessageMembers         = "Selecciona al menos un cliente activo."
	MessageMember          = "Ese cliente no está activo."
	MessageFrequency       = "Usa weekly, biweekly, monthly, bimonthly o once."
	MessageDate            = "Usa el formato AAAA-MM-DD."
	MessageRunTime         = "Usa una hora HH:MM."
	MessageChannel         = "Usa PAYMENT_LINK_WA, CODI_PUSH o PAYMENT_LINK."
	MessageTargetType      = "Usa client o group."
	MessageGroupMissing    = "No se encontró el grupo."
	MessageScheduleMissing = "No se encontró el cobro programado."
	MessageVendorMissing   = "No se encontró el vendedor."
	MessageNoActive        = "Este grupo no tiene clientes activos."
	MessageClientMissing   = "Elige un cliente guardado para generar el cobro."
	MessagePaused          = "Este cobro programado está en pausa."
	MessageReview          = "Revisa los campos del formulario."
	MessageSave            = "No fue posible guardar el grupo."
	MessageRun             = "No fue posible generar los cobros."
	MessagePey             = "No fue posible crear el cobro en Pey."
	MessageJSON            = "El JSON es inválido o contiene campos desconocidos."
	MessageOneObject       = "Envía un único objeto JSON."
	MessageContentType     = "Usa Content-Type application/json."
	MessageTooLarge        = "El cuerpo de la solicitud es demasiado grande."
)

const (
	TargetClient = "client"
	TargetGroup  = "group"

	FrequencyOnce      = "once"
	FrequencyWeekly    = "weekly"
	FrequencyBiweekly  = "biweekly"
	FrequencyMonthly   = "monthly"
	FrequencyBimonthly = "bimonthly"

	ChannelLinkWhatsApp = "PAYMENT_LINK_WA"
	ChannelCodiPush     = "CODI_PUSH"
	ChannelPaymentLink  = "PAYMENT_LINK"

	ChargeMethodLink = "PAYMENT_LINK"
	ChargeMethodPush = "CODI_PUSH"

	MaxNameRunes        = 255
	MaxDescriptionRunes = 255
	MaxConceptRunes     = 40
	MinAmountCents      = 1
	MaxAmountCents      = 100_000_000
	DefaultRunTime      = "09:00"
	DateLayout          = "2006-01-02"
	Timezone            = "America/Mexico_City"
)
