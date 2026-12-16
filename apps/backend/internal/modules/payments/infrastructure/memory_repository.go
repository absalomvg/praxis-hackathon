package infrastructure

import (
	"contractors-platform/backend/internal/modules/payments/definitions"
	"contractors-platform/backend/internal/modules/payments/domain"
	"sync"
	"time"
)

// MemoryRepository guarda los cobros y sus intentos solo mientras el proceso vive.
type MemoryRepository struct {
	mutex    sync.Mutex
	order    []string
	charges  map[string]domain.Payment
	attempts map[string][]domain.Attempt
	events   []domain.Event
	webhooks map[string]struct{}
	posters  map[string]domain.Poster
}

// NewMemoryRepository crea el almacén vacío.
func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		charges:  map[string]domain.Payment{},
		attempts: map[string][]domain.Attempt{},
		webhooks: map[string]struct{}{},
		posters:  map[string]domain.Poster{},
	}
}

// Allocate reserva el id del cobro antes de llamar a Pey.
func (repository *MemoryRepository) Allocate() (string, error) {
	return newID()
}

// Create guarda el cobro y su primer intento.
func (repository *MemoryRepository) Create(payment domain.Payment) (domain.Payment, error) {
	payment, err := prepareCreate(payment)
	if err != nil {
		return domain.Payment{}, err
	}
	created, err := prepareEvent(domain.CreatedEvent(payment))
	if err != nil {
		return domain.Payment{}, err
	}
	repository.mutex.Lock()
	defer repository.mutex.Unlock()
	charge := payment
	charge.Attempt = domain.Attempt{}
	repository.charges[payment.ID] = charge
	repository.order = append(repository.order, payment.ID)
	repository.attempts[payment.ID] = append(repository.attempts[payment.ID], payment.Attempt)
	repository.events = append(repository.events, created)
	return payment, nil
}

// Find devuelve el cobro con su intento vigente.
func (repository *MemoryRepository) Find(paymentID string) (domain.Payment, bool, error) {
	repository.mutex.Lock()
	defer repository.mutex.Unlock()
	payment, found := repository.load(paymentID)
	return payment, found, nil
}

// ListByVendor devuelve los cobros del vendedor, más recientes primero.
func (repository *MemoryRepository) ListByVendor(vendorID string) ([]domain.Payment, error) {
	repository.mutex.Lock()
	defer repository.mutex.Unlock()
	result := make([]domain.Payment, 0)
	for i := len(repository.order) - 1; i >= 0; i-- {
		if payment, _ := repository.load(repository.order[i]); payment.VendorID == vendorID {
			result = append(result, payment)
		}
	}
	return result, nil
}

// SettleByReference marca pagados el intento que coincide y su cobro (mismas reglas que SQLite).
func (repository *MemoryRepository) SettleByReference(peyID, paymentID, paidAt string) (domain.Payment, bool, error) {
	repository.mutex.Lock()
	defer repository.mutex.Unlock()
	if paidAt == "" {
		paidAt = time.Now().UTC().Format(time.RFC3339Nano)
	}
	chargeID, index, found := repository.matchAttempt(peyID, paymentID)
	if !found {
		return domain.Payment{}, false, nil
	}
	charge := repository.charges[chargeID]
	if charge.Status != definitions.ChargePaid {
		attempt := repository.attempts[chargeID][index]
		collected := charge.AmountCents - charge.PaidCents
		charge.Status = definitions.ChargePaid
		charge.PaidCents = charge.AmountCents
		charge.PaidMethod = domain.PaidMethodFor(attempt.Method)
		charge.PaidAt = paidAt
		charge.Version++
		charge.UpdatedAt = paidAt
		paid, err := prepareEvent(domain.PaidEvent(charge, collected))
		if err != nil {
			return domain.Payment{}, false, err
		}
		repository.charges[chargeID] = charge
		repository.attempts[chargeID][index].Status = definitions.AttemptPaid
		repository.events = append(repository.events, paid)
	}
	payment, _ := repository.load(chargeID)
	return payment, true, nil
}

// AcceptSettlement registra el webhook y liquida el cobro bajo el mismo candado.
// Si armar el evento falla, el id no queda guardado y el cobro no cambia.
func (repository *MemoryRepository) AcceptSettlement(webhookID, peyID, paymentID, paidAt string) (domain.Payment, bool, bool, error) {
	repository.mutex.Lock()
	defer repository.mutex.Unlock()
	if webhookID != "" {
		if _, exists := repository.webhooks[webhookID]; exists {
			return domain.Payment{}, false, true, nil
		}
	}
	if paidAt == "" {
		paidAt = time.Now().UTC().Format(time.RFC3339Nano)
	}
	chargeID, index, found := repository.matchAttempt(peyID, paymentID)
	if !found {
		repository.rememberWebhook(webhookID)
		return domain.Payment{}, false, false, nil
	}
	charge := repository.charges[chargeID]
	if charge.Status != definitions.ChargePaid {
		attempt := repository.attempts[chargeID][index]
		collected := charge.AmountCents - charge.PaidCents
		charge.Status = definitions.ChargePaid
		charge.PaidCents = charge.AmountCents
		charge.PaidMethod = domain.PaidMethodFor(attempt.Method)
		charge.PaidAt = paidAt
		charge.Version++
		charge.UpdatedAt = paidAt
		paid, err := prepareEvent(domain.PaidEvent(charge, collected))
		if err != nil {
			return domain.Payment{}, false, false, err
		}
		repository.charges[chargeID] = charge
		repository.attempts[chargeID][index].Status = definitions.AttemptPaid
		repository.events = append(repository.events, paid)
	}
	repository.rememberWebhook(webhookID)
	payment, _ := repository.load(chargeID)
	return payment, true, false, nil
}

func (repository *MemoryRepository) rememberWebhook(webhookID string) {
	if webhookID == "" {
		return
	}
	repository.webhooks[webhookID] = struct{}{}
}

// SavePoster guarda el QR fijo. Repetir el mismo id de Pey no crea otra fila.
func (repository *MemoryRepository) SavePoster(poster domain.Poster) error {
	if poster.PeyID == "" || poster.VendorID == "" {
		return errRejected
	}
	repository.mutex.Lock()
	defer repository.mutex.Unlock()
	if _, exists := repository.posters[poster.PeyID]; exists {
		return nil
	}
	repository.posters[poster.PeyID] = poster
	return nil
}

// FindPoster busca el cartel por el id de Pey.
func (repository *MemoryRepository) FindPoster(peyID string) (domain.Poster, bool, error) {
	repository.mutex.Lock()
	defer repository.mutex.Unlock()
	poster, found := repository.posters[peyID]
	return poster, found, nil
}

// CreatePosterPayment registra el webhook y el cobro de mostrador bajo el mismo candado.
func (repository *MemoryRepository) CreatePosterPayment(webhookID string, poster domain.Poster, amountCents int64, paidAt string) (domain.Payment, bool, error) {
	payment, err := paidFromPoster(poster, amountCents, paidAt)
	if err != nil {
		return domain.Payment{}, false, err
	}
	created, err := prepareEvent(domain.CreatedEvent(payment))
	if err != nil {
		return domain.Payment{}, false, err
	}
	received, err := prepareEvent(domain.PaidEvent(payment, amountCents))
	if err != nil {
		return domain.Payment{}, false, err
	}
	repository.mutex.Lock()
	defer repository.mutex.Unlock()
	if webhookID != "" {
		if _, exists := repository.webhooks[webhookID]; exists {
			return domain.Payment{}, true, nil
		}
		repository.webhooks[webhookID] = struct{}{}
	}
	charge := payment
	charge.Attempt = domain.Attempt{}
	repository.charges[payment.ID] = charge
	repository.order = append(repository.order, payment.ID)
	repository.attempts[payment.ID] = append(repository.attempts[payment.ID], payment.Attempt)
	repository.events = append(repository.events, created, received)
	return payment, false, nil
}

// RecordWebhook registra el webhook-id de forma idempotente.
func (repository *MemoryRepository) RecordWebhook(webhookID string) (bool, error) {
	if webhookID == "" {
		return false, nil
	}
	repository.mutex.Lock()
	defer repository.mutex.Unlock()
	if _, exists := repository.webhooks[webhookID]; exists {
		return true, nil
	}
	repository.webhooks[webhookID] = struct{}{}
	return false, nil
}

// Apply guarda el cambio y su evento solo si el cobro sigue en la versión esperada.
func (repository *MemoryRepository) Apply(change domain.Change) (domain.Payment, error) {
	change, err := prepareChange(change)
	if err != nil {
		return domain.Payment{}, err
	}
	repository.mutex.Lock()
	defer repository.mutex.Unlock()
	current, found := repository.charges[change.Payment.ID]
	if !found {
		return domain.Payment{}, domain.ErrPaymentNotFound
	}
	if current.Version != change.ExpectedVersion {
		return domain.Payment{}, domain.ErrVersionConflict
	}
	next := change.Payment
	attempts := repository.attempts[next.ID]
	if change.NewAttempt {
		for index := range attempts {
			if attempts[index].Status == definitions.AttemptActive {
				attempts[index].Status = definitions.AttemptSuperseded
			}
		}
		attempts = append(attempts, next.Attempt)
	} else {
		for index := range attempts {
			if attempts[index].ID == next.Attempt.ID {
				attempts[index].Status = next.Attempt.Status
			}
		}
	}
	repository.attempts[next.ID] = attempts
	charge := next
	charge.Attempt = domain.Attempt{}
	charge.CreatedAt = current.CreatedAt
	repository.charges[next.ID] = charge
	repository.events = append(repository.events, change.Event)
	saved, _ := repository.load(next.ID)
	return saved, nil
}

// EventsByVendor devuelve la bitácora del vendedor, más recientes primero, después de cursor.
func (repository *MemoryRepository) EventsByVendor(vendorID string, after domain.EventCursor, limit int) ([]domain.Event, error) {
	repository.mutex.Lock()
	defer repository.mutex.Unlock()
	events := make([]domain.Event, 0)
	for _, event := range repository.events {
		if event.VendorID == vendorID {
			events = append(events, event)
		}
	}
	newestFirst(events)
	page := make([]domain.Event, 0, limit)
	for _, event := range events {
		if len(page) == limit {
			break
		}
		if afterCursor(event, after) {
			page = append(page, event)
		}
	}
	return page, nil
}

// DeleteByVendor borra cobros, intentos, carteles QR y bitácora del vendedor. pey_webhooks se conserva.
func (repository *MemoryRepository) DeleteByVendor(vendorID string) error {
	if vendorID == "" {
		return nil
	}
	repository.mutex.Lock()
	defer repository.mutex.Unlock()
	removed := map[string]struct{}{}
	for id, payment := range repository.charges {
		if payment.VendorID == vendorID {
			delete(repository.charges, id)
			delete(repository.attempts, id)
			removed[id] = struct{}{}
		}
	}
	kept := make([]string, 0, len(repository.order))
	for _, id := range repository.order {
		if _, gone := removed[id]; !gone {
			kept = append(kept, id)
		}
	}
	repository.order = kept
	keptEvents := make([]domain.Event, 0, len(repository.events))
	for _, event := range repository.events {
		if event.VendorID != vendorID {
			keptEvents = append(keptEvents, event)
		}
	}
	repository.events = keptEvents
	for peyID, poster := range repository.posters {
		if poster.VendorID == vendorID {
			delete(repository.posters, peyID)
		}
	}
	return nil
}

// EventsByPayment devuelve la bitácora de un cobro, más recientes primero.
func (repository *MemoryRepository) EventsByPayment(paymentID string) ([]domain.Event, error) {
	repository.mutex.Lock()
	defer repository.mutex.Unlock()
	events := make([]domain.Event, 0)
	for _, event := range repository.events {
		if event.PaymentID == paymentID {
			events = append(events, event)
		}
	}
	newestFirst(events)
	return events, nil
}

// Stored devuelve los cobros guardados con su intento vigente, del más antiguo al más nuevo (para pruebas).
func (repository *MemoryRepository) Stored() []domain.Payment {
	repository.mutex.Lock()
	defer repository.mutex.Unlock()
	stored := make([]domain.Payment, 0, len(repository.order))
	for _, id := range repository.order {
		payment, _ := repository.load(id)
		stored = append(stored, payment)
	}
	return stored
}

// load arma el cobro con su intento más reciente. Requiere el mutex tomado.
func (repository *MemoryRepository) load(paymentID string) (domain.Payment, bool) {
	payment, found := repository.charges[paymentID]
	if !found {
		return domain.Payment{}, false
	}
	if attempts := repository.attempts[paymentID]; len(attempts) > 0 {
		payment.Attempt = attempts[len(attempts)-1]
	}
	return payment, true
}

// matchAttempt busca por id de Pey y luego por id del cobro (intento vigente). Requiere el mutex.
func (repository *MemoryRepository) matchAttempt(peyID, paymentID string) (string, int, bool) {
	if peyID != "" {
		for chargeID, attempts := range repository.attempts {
			for index, attempt := range attempts {
				if attempt.PeyID == peyID {
					return chargeID, index, true
				}
			}
		}
	}
	if attempts := repository.attempts[paymentID]; paymentID != "" && len(attempts) > 0 {
		return paymentID, len(attempts) - 1, true
	}
	return "", 0, false
}
