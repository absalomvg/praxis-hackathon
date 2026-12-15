// Package definitions guarda los nombres, límites y frases del alta.
package definitions

import "regexp"

const (
	FieldName             = "name"
	FieldProfession       = "profession"
	FieldClientName       = "client.name"
	FieldClientPhone      = "client.phone"
	FieldClientEmail      = "client.email"
	FieldBusinessName     = "businessName"
	FieldBusinessActivity = "businessActivity"
	FieldRFC              = "rfc"
	FieldTaxRegime        = "taxRegime"
	FieldCLABE            = "clabe"
)

const (
	MessageRequired           = "Este campo es obligatorio."
	MessageMaxRunes           = "Usa como máximo 255 caracteres."
	MessageEmail              = "Ingresa un email válido."
	MessagePhone              = "Ingresa un teléfono de 7 a 15 dígitos."
	MessageRFC                = "Ingresa un RFC válido de 12 o 13 caracteres."
	MessageCLABE              = "Ingresa una CLABE válida de 18 dígitos."
	MessageCLABETaken         = "Esta CLABE ya está registrada."
	MessageAlreadyOnboarded   = "Tu cuenta ya tiene un registro."
	ErrorCodeAlreadyOnboarded = "already_onboarded"
)

const (
	MaxRunes       = 255
	PhoneMinDigits = 7
	PhoneMaxDigits = 15
)

const (
	CodiNotRegistered = "not_registered"
	CodiPending       = "PENDING"
	CodiProcessing    = "PROCESSING"
	CodiActive        = "ACTIVE"
	CodiError         = "ERROR"
)

const (
	PeyAlias      = "alias"
	PeyName       = "name"
	PeyCLABE      = "clabe"
	PeyEntity     = "entity"
	PeyTaxID      = "taxId"
	PeyID         = "id"
	PeyCodiStatus = "codiStatus"
)

const (
	PeyEntityPerson   = "PERSON"
	PeyEntityBusiness = "BUSINESS"
)

const (
	RFCLengthPerson   = 13
	RFCLengthBusiness = 12
)

var RFCPattern = regexp.MustCompile(`^[A-ZÑ&]{3,4}[0-9]{6}[A-Z0-9]{3}$`)
var PhonePattern = regexp.MustCompile(`^\+?[0-9 ()-]+$`)

// CLABE layout: 3-digit bank, 3-digit branch plaza, 11-digit account and a
// check digit computed with the weights 3, 7, 1 (Banxico).
const CLABELength = 18

// CLABEVisibleDigits es cuántos dígitos finales de la CLABE se muestran fuera del módulo.
const CLABEVisibleDigits = 4

var CLABEPattern = regexp.MustCompile(`^[0-9]{18}$`)
var CLABEWeights = [3]int{3, 7, 1}

// Planes del negocio. El gratuito limita los clientes activos; pro no tiene límite y hoy solo
// se asigna por la lista administrativa PRO_CONTRACTOR_IDS (no hay cobro de suscripción).
const (
	PlanFree              = "free"
	PlanPro               = "pro"
	FreePlanActiveClients = 5
)
