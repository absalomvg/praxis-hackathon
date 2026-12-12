// Package definitions guarda los nombres, límites y frases del cliente.
package definitions

import "regexp"

const (
	FieldEntityType    = "entityType"
	FieldName          = "name"
	FieldPhone         = "phone"
	FieldEmail         = "email"
	FieldLegalName     = "legalName"
	FieldTradeName     = "tradeName"
	FieldRFC           = "rfc"
	FieldActivity      = "activity"
	FieldTaxRegime     = "taxRegime"
	FieldFiscalAddress = "fiscalAddress"
)

const (
	MessageRequired = "Este campo es obligatorio."
	MessageName     = "Usa un máximo de 255 caracteres."
	MessagePhone    = "Escribe un teléfono de 10 dígitos."
	// MessagePhoneOnboarding acompaña la regla de 7 a 15 dígitos del primer cliente del alta.
	MessagePhoneOnboarding = "Ingresa un teléfono de 7 a 15 dígitos."
	MessageEmail           = "Escribe un correo válido."
	MessageLegalName       = "Ingresa la razón social o nombre del negocio."
	MessageRFC             = "Escribe un RFC válido de 12 (empresa) o 13 caracteres (persona física)."
	MessagePhoneTaken      = "Este teléfono ya está registrado."
	MessageVendorMissing   = "No se encontró el vendedor."
	MessageClientMissing   = "No se encontró el cliente."
	MessageSave            = "No fue posible guardar el cliente."
	MessageReview          = "Revisa los campos del formulario."
	MessageJSON            = "El JSON es inválido o contiene campos desconocidos."
	MessageOneObject       = "Envía un único objeto JSON."
	MessageContentType     = "Usa Content-Type application/json."
	MessageTooLarge        = "El cuerpo de la solicitud es demasiado grande."
	MessageListStatus      = "Usa status=active, archived o all."
	// MessageClientLimit lleva el máximo de clientes activos del plan.
	MessageClientLimit = "Tu plan permite hasta %d clientes activos. Archiva uno para agregar o restaurar otro."
	// CodeClientLimit es el ApiError.code cuando el plan no admite otro cliente activo.
	CodeClientLimit = "client_limit_reached"
)

const (
	EntityIndividual = "individual"
	EntityCompany    = "company"
	MaxRunes         = 255
	// PhoneDigits es la longitud nacional mexicana para clientes del tablero.
	PhoneDigits = 10
	// OnboardingPhoneMin/MaxDigits validan el primer cliente capturado en el alta.
	OnboardingPhoneMinDigits = 7
	OnboardingPhoneMaxDigits = 15
)

// Filtros de GET .../clients?status=. Activo = no archivado.
const (
	QueryStatus    = "status"
	StatusActive   = "active"
	StatusArchived = "archived"
	StatusAll      = "all"
)

var RFCPattern = regexp.MustCompile(`^[A-ZÑ&]{3,4}\d{6}[A-Z0-9]{3}$`)
