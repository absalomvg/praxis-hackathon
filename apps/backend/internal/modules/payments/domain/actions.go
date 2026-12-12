package domain

import (
	"contractors-platform/backend/internal/modules/payments/definitions"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"
)

// Errores de las acciones sobre un cobro. La presentación los traduce a HTTP + ApiError.code.
var (
	ErrPaymentNotFound   = errors.New("cobro ausente")
	ErrVersionConflict   = errors.New("el cobro cambió")
	ErrNotEditable       = errors.New("el cobro no se puede editar")
	ErrNotCancellable    = errors.New("el cobro no se puede cancelar")
	ErrNotPayable        = errors.New("el cobro no se puede marcar pagado")
	ErrNotRemindable     = errors.New("el cobro no se puede recordar")
	ErrPaymentInProgress = errors.New("hay un pago en curso")
)

// ReminderTooSoon avisa que falta esperar RetryAfter para el siguiente recordatorio.
type ReminderTooSoon struct{ RetryAfter time.Duration }

func (ReminderTooSoon) Error() string { return "recordatorio demasiado pronto" }

// Change es una modificación de un cobro con su evento. Se guarda solo si el cobro sigue en
// ExpectedVersion; si NewAttempt, Payment.Attempt es un intento nuevo y los anteriores activos
// quedan reemplazados.
type Change struct {
	ExpectedVersion int
	Payment         Payment
	NewAttempt      bool
	Event           Event
}

// Edit son los campos editables. nil = no se toca. Concepto, vencimiento y monto solo en pendiente.
// Nota y etiquetas se editan en cualquier estado. DueDate "" lo quita. Note "" la borra.
type Edit struct {
	Version     int       `json:"version"`
	Concept     *string   `json:"concept,omitempty"`
	DueDate     *string   `json:"dueDate,omitempty"`
	AmountCents *int64    `json:"amountCents,omitempty"`
	Note        *string   `json:"note"`
	Tags        *[]string `json:"tags,omitempty"`
}

// ManualPayment es el pago que registra el negocio fuera de Pey.
// AmountCents nil abona el saldo completo. Un abono menor deja el cobro pendiente.
type ManualPayment struct {
	Version     int    `json:"version"`
	Method      string `json:"method"`
	AmountCents *int64 `json:"amountCents,omitempty"`
	// PaidAt (RFC 3339) es opcional; por defecto, ahora. Solo se guarda al liquidar el saldo.
	PaidAt string  `json:"paidAt,omitempty"`
	Note   *string `json:"note,omitempty"`
}

// VersionRequest es el cuerpo de las acciones que solo necesitan la versión (cancelar).
type VersionRequest struct {
	Version int `json:"version"`
}

// AttemptRequest pide un intento nuevo en Pey para el mismo cobro.
type AttemptRequest struct {
	Method string `json:"method"`
}

// Reminder es el mensaje que el negocio envía desde su WhatsApp.
type Reminder struct {
	Message     string `json:"message"`
	WhatsAppURL string `json:"whatsappUrl"`
}

// Cancel cancela un cobro pendiente. El intento en Pey no se invalida: si llega un pago tardío
// por webhook, el cobro pasa a pagado.
func Cancel(payment Payment, version int, now time.Time) (Change, error) {
	if err := expect(payment, version); err != nil {
		return Change{}, err
	}
	if payment.Status != definitions.ChargePending {
		return Change{}, ErrNotCancellable
	}
	at := formatInstant(now)
	next := touched(payment, at)
	next.Status = definitions.ChargeCancelled
	next.CancelledAt = at
	return Change{ExpectedVersion: version, Payment: next, Event: event(next, definitions.EventChargeCancelled, "", nil, at)}, nil
}

// PayManually registra un pago en efectivo, transferencia u otro. No puede haber un CoDi en curso.
func PayManually(payment Payment, request ManualPayment, now time.Time) (Change, map[string]string, error) {
	if err := expect(payment, request.Version); err != nil {
		return Change{}, nil, err
	}
	if payment.Status != definitions.ChargePending {
		return Change{}, nil, ErrNotPayable
	}
	fieldErrors := map[string]string{}
	method := strings.TrimSpace(request.Method)
	if !manualMethod(method) {
		fieldErrors[definitions.FieldMethod] = definitions.MessageManualMethod
	}
	paidAt := now
	if raw := strings.TrimSpace(request.PaidAt); raw != "" {
		parsed, err := time.Parse(time.RFC3339Nano, raw)
		if err != nil || parsed.After(now) {
			fieldErrors[definitions.FieldPaidAt] = definitions.MessagePaidAt
		} else {
			paidAt = parsed
		}
	}
	remainder := payment.AmountCents - payment.PaidCents
	if remainder < definitions.MinAmountCents {
		return Change{}, nil, ErrNotPayable
	}
	pay := remainder
	if request.AmountCents != nil {
		pay = *request.AmountCents
	}
	if pay < definitions.MinAmountCents || pay > remainder {
		fieldErrors[definitions.FieldAmount] = definitions.MessagePartialAmount
	}
	if request.Note != nil && utf8.RuneCountInString(strings.TrimSpace(*request.Note)) > definitions.NoteMaxRunes {
		fieldErrors[definitions.FieldNote] = definitions.MessageNote
	}
	if len(fieldErrors) > 0 {
		return Change{}, fieldErrors, nil
	}
	if InProgress(payment.Attempt, now) {
		return Change{}, nil, ErrPaymentInProgress
	}
	at := formatInstant(now)
	next := touched(payment, at)
	next.PaidCents += pay
	if request.Note != nil {
		next.Note = strings.TrimSpace(*request.Note)
	}
	if next.PaidCents >= next.AmountCents {
		next.Status = definitions.ChargePaid
		next.PaidMethod = method
		next.PaidAt = formatInstant(paidAt)
		if next.Attempt.Status == definitions.AttemptActive {
			next.Attempt.Status = definitions.AttemptSuperseded
		}
	}
	return Change{ExpectedVersion: request.Version, Payment: next, Event: eventAmount(next, definitions.EventPaymentReceived, method, nil, at, pay)}, nil, nil
}

func eventAmount(payment Payment, kind, method string, fields []string, at string, amount int64) Event {
	written := event(payment, kind, method, fields, at)
	written.AmountCents = amount
	return written
}

// ApplyEdit cambia concepto, vencimiento o monto de un cobro pendiente. Cambiar el monto con un
// CoDi en curso no se permite; si no, el intento vigente queda reemplazado (ya no cobra el monto nuevo).
func ApplyEdit(payment Payment, edit Edit, now time.Time) (Change, map[string]string, error) {
	if err := expect(payment, edit.Version); err != nil {
		return Change{}, nil, err
	}
	next := payment
	var fields []string
	if edit.Concept != nil && strings.TrimSpace(*edit.Concept) != payment.Concept {
		next.Concept = strings.TrimSpace(*edit.Concept)
		fields = append(fields, definitions.FieldConcept)
	}
	if edit.DueDate != nil && strings.TrimSpace(*edit.DueDate) != payment.DueDate {
		next.DueDate = strings.TrimSpace(*edit.DueDate)
		fields = append(fields, definitions.FieldDueDate)
	}
	amountChanged := edit.AmountCents != nil && *edit.AmountCents != payment.AmountCents
	if amountChanged {
		next.AmountCents = *edit.AmountCents
		fields = append(fields, definitions.FieldAmount)
	}
	if edit.Note != nil {
		note := strings.TrimSpace(*edit.Note)
		if note != payment.Note {
			next.Note = note
			fields = append(fields, definitions.FieldNote)
		}
	}
	if edit.Tags != nil {
		tags, tagError := normalizeTags(*edit.Tags)
		if tagError != "" {
			return Change{}, map[string]string{definitions.FieldTags: tagError}, nil
		}
		if !sameTags(tags, payment.Tags) {
			next.Tags = tags
			fields = append(fields, definitions.FieldTags)
		}
	}
	structural := containsField(fields, definitions.FieldConcept) || containsField(fields, definitions.FieldDueDate) || containsField(fields, definitions.FieldAmount)
	if payment.Status != definitions.ChargePending && structural {
		return Change{}, nil, ErrNotEditable
	}
	if len(fields) == 0 {
		return Change{}, map[string]string{definitions.FieldVersion: definitions.MessageNothingToEdit}, nil
	}
	if fieldErrors := validate(next, ""); len(fieldErrors) > 0 {
		return Change{}, fieldErrors, nil
	}
	if utf8.RuneCountInString(next.Note) > definitions.NoteMaxRunes {
		return Change{}, map[string]string{definitions.FieldNote: definitions.MessageNote}, nil
	}
	if amountChanged && next.AmountCents < next.PaidCents {
		return Change{}, map[string]string{definitions.FieldAmount: definitions.MessagePartialAmount}, nil
	}
	if amountChanged {
		if InProgress(payment.Attempt, now) {
			return Change{}, nil, ErrPaymentInProgress
		}
		if next.Attempt.Status == definitions.AttemptActive {
			next.Attempt.Status = definitions.AttemptSuperseded
		}
	}
	at := formatInstant(now)
	next = touched(next, at)
	return Change{ExpectedVersion: edit.Version, Payment: next, Event: event(next, definitions.EventChargeUpdated, "", fields, at)}, nil, nil
}

// Remind registra un recordatorio de un cobro pendiente (máximo uno cada 24 h) y arma el mensaje
// con el enlace vigente, si lo hay, para enviarlo por WhatsApp.
func Remind(payment Payment, now time.Time) (Change, Reminder, map[string]string, error) {
	if payment.Status != definitions.ChargePending {
		return Change{}, Reminder{}, nil, ErrNotRemindable
	}
	phone, ok := whatsappPhone(payment.ClientPhone)
	if !ok {
		return Change{}, Reminder{}, map[string]string{definitions.FieldClientPhone: definitions.MessageReminderNoPhone}, nil
	}
	if last, err := time.Parse(time.RFC3339Nano, payment.LastReminderAt); err == nil {
		wait := last.Add(definitions.ReminderCooldownSeconds * time.Second).Sub(now)
		if wait > 0 {
			return Change{}, Reminder{}, nil, ReminderTooSoon{RetryAfter: wait}
		}
	}
	link := ""
	if AttemptStatusAt(payment.Attempt, now) == definitions.AttemptActive && payment.Attempt.LinkURL != "" {
		link = fmt.Sprintf(definitions.ReminderLinkLine, payment.Attempt.LinkURL)
	}
	message := fmt.Sprintf(definitions.ReminderTemplate, payment.ClientName, payment.Concept, FormatMXN(payment.AmountCents), link)
	at := formatInstant(now)
	next := touched(payment, at)
	next.ReminderCount++
	next.LastReminderAt = at
	reminder := Reminder{Message: message, WhatsAppURL: definitions.WhatsAppURL + phone + "?text=" + url.QueryEscape(message)}
	return Change{ExpectedVersion: payment.Version, Payment: next, Event: event(next, definitions.EventReminderSent, "", nil, at)}, reminder, nil, nil
}

// NextAttempt prepara el reemplazo del intento vigente por uno nuevo ya aceptado por Pey. No se
// permite si el cliente todavía puede estar pagando el intento anterior.
func NextAttempt(payment Payment, attempt Attempt, now time.Time) (Change, error) {
	if payment.Status != definitions.ChargePending {
		return Change{}, ErrNotPayable
	}
	if InProgress(payment.Attempt, now) {
		return Change{}, ErrPaymentInProgress
	}
	at := formatInstant(now)
	next := touched(payment, at)
	next.Attempt = attempt
	return Change{ExpectedVersion: payment.Version, Payment: next, NewAttempt: true,
		Event: event(next, definitions.EventChargeUpdated, attempt.Method, []string{definitions.FieldMethod}, at)}, nil
}

// CanRequestAttempt revisa, antes de llamar a Pey, si el cobro admite un intento nuevo.
func CanRequestAttempt(payment Payment, now time.Time) error {
	if payment.Status != definitions.ChargePending {
		return ErrNotPayable
	}
	if InProgress(payment.Attempt, now) {
		return ErrPaymentInProgress
	}
	return nil
}

// EditableFields son los campos que el negocio puede editar en el cobro ahora mismo (nombres JSON).
// Concepto, vencimiento y monto solo mientras está pendiente. Nota y etiquetas, siempre.
func EditableFields(payment Payment) []string {
	fields := []string{definitions.FieldNote, definitions.FieldTags}
	if payment.Status != definitions.ChargePending {
		return fields
	}
	return append([]string{definitions.FieldConcept, definitions.FieldDueDate, definitions.FieldAmount}, fields...)
}

// CodeOf es el ApiError.code de un error de acción; vacío si no tiene.
func CodeOf(err error) string {
	var tooSoon ReminderTooSoon
	switch {
	case errors.As(err, &tooSoon):
		return definitions.CodeReminderTooSoon
	case errors.Is(err, ErrVersionConflict):
		return definitions.CodeVersionConflict
	case errors.Is(err, ErrNotEditable):
		return definitions.CodeFieldNotEditable
	case errors.Is(err, ErrNotCancellable):
		return definitions.CodeNotCancellable
	case errors.Is(err, ErrNotPayable):
		return definitions.CodeChargeNotPayable
	case errors.Is(err, ErrNotRemindable):
		return definitions.CodeNotRemindable
	case errors.Is(err, ErrPaymentInProgress):
		return definitions.CodePaymentInProgress
	default:
		return ""
	}
}

// MessageOf es el mensaje en español de un error de acción con código.
func MessageOf(err error) string {
	switch CodeOf(err) {
	case definitions.CodeReminderTooSoon:
		return definitions.MessageReminderTooSoon
	case definitions.CodeVersionConflict:
		return definitions.MessageVersionConflict
	case definitions.CodeFieldNotEditable:
		return definitions.MessageNotEditable
	case definitions.CodeNotCancellable:
		return definitions.MessageNotCancellable
	case definitions.CodeChargeNotPayable:
		return definitions.MessageNotPayable
	case definitions.CodeNotRemindable:
		return definitions.MessageNotRemindable
	case definitions.CodePaymentInProgress:
		return definitions.MessagePaymentInProgress
	default:
		return definitions.MessageSave
	}
}

func ReminderTooSoonMessage() string { return definitions.MessageReminderTooSoon }

// FormatMXN da formato de pesos mexicanos a un monto en centavos: 123456 → "$1,234.56".
func FormatMXN(cents int64) string {
	sign := ""
	if cents < 0 {
		sign, cents = "-", -cents
	}
	whole := fmt.Sprintf("%d", cents/100)
	var grouped strings.Builder
	for i, digit := range whole {
		if i > 0 && (len(whole)-i)%3 == 0 {
			grouped.WriteByte(',')
		}
		grouped.WriteRune(digit)
	}
	return fmt.Sprintf("%s$%s.%02d", sign, grouped.String(), cents%100)
}

func expect(payment Payment, version int) error {
	if version != payment.Version {
		return ErrVersionConflict
	}
	return nil
}

func touched(payment Payment, at string) Payment {
	payment.Version++
	payment.UpdatedAt = at
	return payment
}

func containsField(fields []string, name string) bool {
	for _, field := range fields {
		if field == name {
			return true
		}
	}
	return false
}

func sameTags(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for i := range left {
		if left[i] != right[i] {
			return false
		}
	}
	return true
}

func normalizeTags(tags []string) ([]string, string) {
	if len(tags) > definitions.MaxTags {
		return nil, definitions.MessageTags
	}
	seen := map[string]bool{}
	normalized := make([]string, 0, len(tags))
	for _, tag := range tags {
		tag = strings.ToLower(strings.TrimSpace(tag))
		if tag == "" || seen[tag] {
			continue
		}
		if utf8.RuneCountInString(tag) > definitions.TagMaxRunes {
			return nil, definitions.MessageTags
		}
		seen[tag] = true
		normalized = append(normalized, tag)
	}
	return normalized, ""
}

func event(payment Payment, kind, method string, fields []string, at string) Event {
	return Event{
		PaymentID: payment.ID, VendorID: payment.VendorID, Type: kind,
		AmountCents: payment.AmountCents, Method: method, Fields: fields, At: at,
	}
}

func manualMethod(method string) bool {
	switch method {
	case definitions.PaidCash, definitions.PaidTransfer, definitions.PaidOther:
		return true
	default:
		return false
	}
}

// whatsappPhone deja el teléfono en dígitos con lada de país; 10 dígitos se asumen de México.
func whatsappPhone(phone string) (string, bool) {
	value := digits(phone)
	switch {
	case len(value) == definitions.PushPhoneDigits:
		return definitions.MexicoCountryCode + value, true
	case len(value) >= definitions.PhoneMinDigits && len(value) <= definitions.PhoneMaxDigits:
		return value, true
	default:
		return "", false
	}
}
