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
	webhooks map[string]struct{}
}

// NewMemoryRepository crea el almacén vacío.
func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		charges:  map[string]domain.Payment{},
		attempts: map[string][]domain.Attempt{},
		webhooks: map[string]struct{}{},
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
	repository.mutex.Lock()
	defer repository.mutex.Unlock()
	charge := payment
	charge.Attempt = domain.Attempt{}
	repository.charges[payment.ID] = charge
	repository.order = append(repository.order, payment.ID)
	repository.attempts[payment.ID] = append(repository.attempts[payment.ID], payment.Attempt)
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
		charge.Status = definitions.ChargePaid
		charge.PaidMethod = domain.PaidMethodFor(attempt.Method)
		charge.PaidAt = paidAt
		charge.Version++
		charge.UpdatedAt = paidAt
		repository.charges[chargeID] = charge
		repository.attempts[chargeID][index].Status = definitions.AttemptPaid
	}
	payment, _ := repository.load(chargeID)
	return payment, true, nil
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
