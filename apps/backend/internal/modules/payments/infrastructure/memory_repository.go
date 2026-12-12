package infrastructure

import (
	"contractors-platform/backend/internal/modules/payments/domain"
	"sync"
	"time"
)

// MemoryRepository guarda los cobros solo mientras el proceso vive.
type MemoryRepository struct {
	mutex    sync.Mutex
	payments []domain.Payment
	webhooks map[string]struct{}
}

// NewMemoryRepository crea el almacén vacío.
func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{webhooks: map[string]struct{}{}}
}

// Allocate reserva el id del cobro antes de llamar a Pey.
func (repository *MemoryRepository) Allocate() (string, error) {
	return newID()
}

// Save persiste el cobro si el contrato lo permite.
func (repository *MemoryRepository) Save(payment domain.Payment) (domain.Payment, error) {
	if fieldErrors := domain.Allow(payment); len(fieldErrors) > 0 {
		return domain.Payment{}, errRejected
	}
	if payment.CreatedAt == "" {
		payment.CreatedAt = time.Now().UTC().Format(time.RFC3339Nano)
	}
	repository.mutex.Lock()
	defer repository.mutex.Unlock()
	repository.payments = append(repository.payments, payment)
	return payment, nil
}

// ListByVendor devuelve los cobros guardados de un vendedor, más recientes primero.
func (repository *MemoryRepository) ListByVendor(vendorID string) ([]domain.Payment, error) {
	repository.mutex.Lock()
	defer repository.mutex.Unlock()
	result := make([]domain.Payment, 0)
	for i := len(repository.payments) - 1; i >= 0; i-- {
		if repository.payments[i].VendorID == vendorID {
			result = append(result, repository.payments[i])
		}
	}
	return result, nil
}

// Find devuelve un cobro guardado por su id.
func (repository *MemoryRepository) Find(paymentID string) (domain.Payment, bool, error) {
	repository.mutex.Lock()
	defer repository.mutex.Unlock()
	for _, payment := range repository.payments {
		if payment.ID == paymentID {
			return payment, true, nil
		}
	}
	return domain.Payment{}, false, nil
}

// SettleByReference marca como SETTLED el cobro que coincida por peyID o paymentID.
func (repository *MemoryRepository) SettleByReference(peyID, paymentID, settledAt string) (domain.Payment, bool, error) {
	repository.mutex.Lock()
	defer repository.mutex.Unlock()
	if settledAt == "" {
		settledAt = time.Now().UTC().Format(time.RFC3339Nano)
	}
	for i := range repository.payments {
		item := repository.payments[i]
		if (peyID != "" && item.PeyID == peyID) || (paymentID != "" && item.ID == paymentID) {
			item.Status = "SETTLED"
			item.SettledAt = settledAt
			repository.payments[i] = item
			return item, true, nil
		}
	}
	return domain.Payment{}, false, nil
}

// RecordWebhook registra el webhook-id de forma idempotente.
func (repository *MemoryRepository) RecordWebhook(webhookID string) (bool, error) {
	if webhookID == "" {
		return false, nil
	}
	repository.mutex.Lock()
	defer repository.mutex.Unlock()
	if repository.webhooks == nil {
		repository.webhooks = map[string]struct{}{}
	}
	if _, exists := repository.webhooks[webhookID]; exists {
		return true, nil
	}
	repository.webhooks[webhookID] = struct{}{}
	return false, nil
}

// Stored devuelve los cobros guardados, para las pruebas.
func (repository *MemoryRepository) Stored() []domain.Payment {
	repository.mutex.Lock()
	defer repository.mutex.Unlock()
	copied := make([]domain.Payment, len(repository.payments))
	copy(copied, repository.payments)
	return copied
}
