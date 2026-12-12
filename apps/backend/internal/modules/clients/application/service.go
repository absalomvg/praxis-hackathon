package application

import (
	"contractors-platform/backend/internal/modules/clients/domain"
	"errors"
	"time"
)

// Service guarda y lee los clientes de un vendedor.
type Service struct {
	repository domain.Repository
	vendors    domain.Vendors
	plans      domain.Plans
}

// NewService prepara el acto con el almacén, la lectura del vendedor y su plan.
func NewService(repository domain.Repository, vendors domain.Vendors, plans domain.Plans) *Service {
	return &Service{repository: repository, vendors: vendors, plans: plans}
}

// allowAnotherActive revisa el límite de clientes activos del plan del vendedor.
func (service *Service) allowAnotherActive(vendorID string) error {
	if service.plans == nil {
		return nil
	}
	limit, err := service.plans.ActiveClientLimit(vendorID)
	if err != nil || limit == 0 {
		return err
	}
	clients, err := service.repository.List(vendorID)
	if err != nil {
		return err
	}
	return domain.AllowsAnotherActive(clients, limit)
}

// SaveFirst guarda el primer cliente que llega con el alta.
func (service *Service) SaveFirst(vendorID, name, phone, email string) error {
	client, fieldErrors := domain.BuildFirst(vendorID, name, phone, email)
	if len(fieldErrors) > 0 {
		return errors.New("el primer cliente no cumple el contrato")
	}
	if _, err := service.repository.Save(client); err != nil {
		return err
	}
	return nil
}

// Create guarda el perfil que captura la pantalla.
func (service *Service) Create(vendorID string, input domain.Input) (domain.Client, map[string]string, error) {
	if err := service.knownVendor(vendorID); err != nil {
		return domain.Client{}, nil, err
	}
	client, fieldErrors := domain.BuildDashboard(vendorID, input)
	if len(fieldErrors) > 0 {
		return domain.Client{}, fieldErrors, nil
	}
	if err := service.allowAnotherActive(vendorID); err != nil {
		return domain.Client{}, nil, err
	}
	saved, err := service.repository.Save(client)
	if errors.Is(err, domain.ErrPhoneTaken) {
		return domain.Client{}, map[string]string{domain.PhoneField(): domain.PhoneTakenMessage()}, nil
	}
	if err != nil {
		return domain.Client{}, nil, err
	}
	return saved, nil, nil
}

// Update reemplaza el perfil editable de un cliente de ese vendedor.
func (service *Service) Update(vendorID, clientID string, input domain.Input) (domain.Client, map[string]string, error) {
	if err := service.knownVendor(vendorID); err != nil {
		return domain.Client{}, nil, err
	}
	current, found, err := service.repository.Find(vendorID, clientID)
	if err != nil {
		return domain.Client{}, nil, err
	}
	if !found {
		return domain.Client{}, nil, domain.ErrClientNotFound
	}
	client, fieldErrors := domain.BuildDashboard(vendorID, input)
	if len(fieldErrors) > 0 {
		return domain.Client{}, fieldErrors, nil
	}
	client.ID = current.ID
	client.CreatedAt = current.CreatedAt
	saved, err := service.repository.Update(client)
	if errors.Is(err, domain.ErrPhoneTaken) {
		return domain.Client{}, map[string]string{domain.PhoneField(): domain.PhoneTakenMessage()}, nil
	}
	if errors.Is(err, domain.ErrClientNotFound) {
		return domain.Client{}, nil, err
	}
	if err != nil {
		return domain.Client{}, nil, err
	}
	return saved, nil, nil
}

// List devuelve los clientes del vendedor que pasan el filtro, del más antiguo al más nuevo.
func (service *Service) List(vendorID string, status domain.ListStatus) ([]domain.Client, error) {
	if err := service.knownVendor(vendorID); err != nil {
		return nil, err
	}
	clients, err := service.repository.List(vendorID)
	if err != nil {
		return nil, err
	}
	return status.Filter(clients), nil
}

// Archive marca al cliente como inactivo. Si ya estaba archivado conserva la fecha original.
func (service *Service) Archive(vendorID, clientID string, now time.Time) (domain.Client, error) {
	return service.setArchived(vendorID, clientID, func(current domain.Client) string {
		if current.Archived() {
			return current.ArchivedAt
		}
		return now.UTC().Format(time.RFC3339Nano)
	})
}

// Unarchive vuelve a activar al cliente si el plan admite otro cliente activo.
func (service *Service) Unarchive(vendorID, clientID string) (domain.Client, error) {
	if current, found, err := service.repository.Find(vendorID, clientID); err == nil && found && current.Archived() {
		if err := service.allowAnotherActive(vendorID); err != nil {
			return domain.Client{}, err
		}
	}
	return service.setArchived(vendorID, clientID, func(domain.Client) string { return "" })
}

func (service *Service) setArchived(vendorID, clientID string, archivedAt func(domain.Client) string) (domain.Client, error) {
	if err := service.knownVendor(vendorID); err != nil {
		return domain.Client{}, err
	}
	current, found, err := service.repository.Find(vendorID, clientID)
	if err != nil {
		return domain.Client{}, err
	}
	if !found {
		return domain.Client{}, domain.ErrClientNotFound
	}
	value := archivedAt(current)
	if value == current.ArchivedAt {
		return current, nil
	}
	return service.repository.SetArchived(vendorID, clientID, value)
}

// Find devuelve un cliente si pertenece a ese vendedor.
func (service *Service) Find(vendorID, clientID string) (domain.Client, bool, error) {
	if err := service.knownVendor(vendorID); err != nil {
		return domain.Client{}, false, err
	}
	return service.repository.Find(vendorID, clientID)
}

// First devuelve el cliente más antiguo del vendedor.
func (service *Service) First(vendorID string) (domain.Client, bool, error) {
	clients, err := service.repository.List(vendorID)
	if err != nil || len(clients) == 0 {
		return domain.Client{}, false, err
	}
	return clients[0], true, nil
}

func (service *Service) knownVendor(vendorID string) error {
	exists, err := service.vendors.Exists(vendorID)
	if err != nil {
		return err
	}
	if !exists {
		return domain.ErrVendorNotFound
	}
	return nil
}

// RemoveForVendor borra los clientes del vendedor cuando su alta se revierte.
func (service *Service) RemoveForVendor(vendorID string) error {
	return service.repository.DeleteByVendor(vendorID)
}
