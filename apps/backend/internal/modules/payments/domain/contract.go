package domain

import (
	"contractors-platform/backend/internal/modules/payments/definitions"
	"errors"
	"net/mail"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// ErrVendorNotFound avisa que el alta no tiene al vendedor.
var ErrVendorNotFound = errors.New("vendedor ausente")

// ErrCollector avisa que Pey no entregó un cobro usable.
var ErrCollector = errors.New("pey no entregó el cobro")

// Build normaliza el pedido y, si las reglas pasan, devuelve el cobro sin id (pendiente,
// versión inicial) y el método de su primer intento en Pey.
func Build(input Request) (Payment, string, map[string]string) {
	payment := Payment{
		VendorID:    strings.TrimSpace(input.VendorID),
		ClientID:    strings.TrimSpace(input.ClientID),
		ClientName:  strings.TrimSpace(input.ClientName),
		ClientPhone: strings.TrimSpace(input.ClientPhone),
		ClientEmail: strings.TrimSpace(input.ClientEmail),
		Concept:     strings.TrimSpace(input.Concept),
		AmountCents: input.AmountCents,
		DueDate:     strings.TrimSpace(input.DueDate),
		Status:      definitions.ChargePending,
		Version:     definitions.FirstVersion,
	}
	method := strings.TrimSpace(input.Method)
	if fieldErrors := validate(payment, method); len(fieldErrors) > 0 {
		return Payment{}, "", fieldErrors
	}
	return payment, method, nil
}

// Created fecha un cobro nuevo con el reloj del caso de uso (creación = última actualización).
func Created(payment Payment, now time.Time) Payment {
	payment.CreatedAt = formatInstant(now)
	payment.UpdatedAt = payment.CreatedAt
	return payment
}

// validate revisa los campos del cobro y, si se indica, el método del intento.
func validate(payment Payment, method string) map[string]string {
	errors := map[string]string{}
	if payment.VendorID == "" {
		errors[definitions.FieldVendor] = definitions.MessageRequired
	}
	if payment.ClientName == "" {
		errors[definitions.FieldClientName] = definitions.MessageRequired
	}
	runes := utf8.RuneCountInString(payment.Concept)
	if payment.Concept == "" || runes > definitions.ConceptMaxRunes {
		errors[definitions.FieldConcept] = definitions.MessageConcept
	}
	if payment.AmountCents <= 0 {
		errors[definitions.FieldAmount] = definitions.MessageAmount
	} else if method == definitions.MethodCodiPush && payment.AmountCents > definitions.PushMaxCents {
		errors[definitions.FieldAmount] = definitions.MessagePushAmount
	}
	if method != "" && !KnownMethod(method) {
		errors[definitions.FieldMethod] = definitions.MessageMethod
	}
	if payment.ClientPhone != "" && !phoneAllowed(payment.ClientPhone) {
		errors[definitions.FieldClientPhone] = definitions.MessagePhone
	}
	if payment.ClientEmail != "" && !emailAllowed(payment.ClientEmail) {
		errors[definitions.FieldClientEmail] = definitions.MessageEmail
	}
	if payment.DueDate != "" {
		if _, err := time.Parse(definitions.DueDateLayout, payment.DueDate); err != nil {
			errors[definitions.FieldDueDate] = definitions.MessageDueDate
		}
	}
	return errors
}

// KnownMethod indica si el método de intento existe en Pey.
func KnownMethod(method string) bool {
	switch method {
	case definitions.MethodPaymentLink, definitions.MethodCodiQR, definitions.MethodCodiPush:
		return true
	default:
		return false
	}
}

// Allow repite las reglas del cobro antes de escribirlo: campos, estado conocido y versión.
func Allow(payment Payment) map[string]string {
	errors := validate(payment, "")
	switch payment.Status {
	case definitions.ChargePending, definitions.ChargePaid, definitions.ChargeCancelled:
	default:
		errors[definitions.FieldMethod] = definitions.MessageMethod
	}
	if payment.Version < definitions.FirstVersion {
		errors[definitions.FieldMethod] = definitions.MessageMethod
	}
	return errors
}

// AccountReady indica si esa cuenta puede recibir el cobro.
func AccountReady(account Account) bool {
	return account.BankAccountID != "" && account.CodiStatus == definitions.CodiActive
}

// MatchClient elige al cliente del alta que corresponde al pedido.
func MatchClient(clients []Client, name, phone string) (Client, bool) {
	name = strings.TrimSpace(name)
	var found []Client
	for _, client := range clients {
		if !strings.EqualFold(strings.TrimSpace(client.Name), name) {
			continue
		}
		if !samePhone(client.Phone, phone) {
			continue
		}
		found = append(found, client)
	}
	if len(found) != 1 {
		return Client{}, false
	}
	return found[0], true
}

// ApplyClient copia el cliente guardado. El teléfono del pedido no se conserva.
func ApplyClient(payment Payment, client Client) Payment {
	payment.ClientID = client.ID
	payment.ClientName = strings.TrimSpace(client.Name)
	payment.ClientPhone = strings.TrimSpace(client.Phone)
	payment.ClientEmail = strings.TrimSpace(client.Email)
	return payment
}

// DirectPhoneReady rechaza un cobro directo cuyo teléfono guardado no tiene 10 dígitos.
func DirectPhoneReady(payment Payment, method string) map[string]string {
	if method != definitions.MethodCodiPush {
		return nil
	}
	if _, ok := pushPhone(payment.ClientPhone); !ok {
		return map[string]string{definitions.FieldClientPhone: definitions.MessagePushPhone}
	}
	return nil
}

// LinksReady indica si las páginas de retorno permiten crear enlaces de pago en Pey.
func LinksReady(links Links) bool {
	return httpsURL(links.Success) && httpsURL(links.Back)
}

// OwnedBy indica si el cobro pertenece a ese vendedor.
func OwnedBy(payment Payment, vendorID string) bool {
	return vendorID != "" && payment.VendorID == vendorID
}

// WebhookFresh indica si webhook-timestamp (segundos Unix) está dentro de la tolerancia.
func WebhookFresh(timestamp string, now time.Time) bool {
	seconds, err := strconv.ParseInt(strings.TrimSpace(timestamp), 10, 64)
	if err != nil {
		return false
	}
	diff := now.Unix() - seconds
	if diff < 0 {
		diff = -diff
	}
	return diff <= definitions.WebhookToleranceSeconds
}

func WebhookReadMessage() string        { return definitions.MessageWebhookRead }
func WebhookSignatureMessage() string   { return definitions.MessageWebhookSignature }
func WebhookStaleMessage() string       { return definitions.MessageWebhookStale }
func WebhookUnavailableMessage() string { return definitions.MessageWebhookUnavailable }

func ClientArchivedMessage() string { return definitions.MessageClientArchived }
func SessionMessage() string        { return definitions.MessageSession }
func VendorMissingMessage() string  { return definitions.MessageVendorMissing }
func PaymentMissingMessage() string { return definitions.MessagePaymentMissing }
func LinksMessage() string          { return definitions.MessageLinks }
func ClientMissingMessage() string  { return definitions.MessageClientMissing }
func AccountMessage() string        { return definitions.MessageAccount }
func SaveMessage() string           { return definitions.MessageSave }
func PeyMessage() string            { return definitions.MessagePey }
func ReviewMessage() string         { return definitions.MessageReview }
func JSONMessage() string           { return definitions.MessageJSON }
func OneObjectMessage() string      { return definitions.MessageOneObject }
func ContentTypeMessage() string    { return definitions.MessageContentType }
func TooLargeMessage() string       { return definitions.MessageTooLarge }
func ClientField() string           { return definitions.FieldClientName }
func ClientIDField() string         { return definitions.FieldClientID }
func MethodField() string           { return definitions.FieldMethod }

func samePhone(stored, requested string) bool {
	if strings.TrimSpace(requested) == "" {
		return true
	}
	left, right := digits(stored), digits(requested)
	if left == "" || right == "" {
		return false
	}
	if left == right {
		return true
	}
	if len(right) >= 10 && strings.HasSuffix(left, right) {
		return true
	}
	return len(left) >= 10 && strings.HasSuffix(right, left)
}

func pushPhone(phone string) (string, bool) {
	value := digits(phone)
	if len(value) > definitions.PushPhoneDigits && strings.HasPrefix(value, "52") {
		value = value[2:]
	}
	if len(value) > definitions.PushPhoneDigits {
		value = value[len(value)-definitions.PushPhoneDigits:]
	}
	if len(value) != definitions.PushPhoneDigits {
		return "", false
	}
	return value, true
}

func digits(value string) string {
	var builder strings.Builder
	for _, char := range value {
		if char >= '0' && char <= '9' {
			builder.WriteRune(char)
		}
	}
	return builder.String()
}

func phoneAllowed(phone string) bool {
	count := len(digits(phone))
	if count < definitions.PhoneMinDigits || count > definitions.PhoneMaxDigits {
		return false
	}
	for _, char := range phone {
		switch {
		case char >= '0' && char <= '9':
		case char == '+' || char == ' ' || char == '(' || char == ')' || char == '-':
		default:
			return false
		}
	}
	return true
}

func emailAllowed(email string) bool {
	address, err := mail.ParseAddress(email)
	return err == nil && address.Address == email
}

func httpsURL(raw string) bool {
	parsed, err := url.Parse(raw)
	return err == nil && parsed.Scheme == "https" && parsed.Host != ""
}
