package clients

import (
	"contractors-platform/backend/internal/modules/clients/application"
	"contractors-platform/backend/internal/modules/clients/domain"
	"contractors-platform/backend/internal/modules/clients/presentation"
	"contractors-platform/backend/internal/platform/access"
	"net/http"
)

// Record es el cliente que otros módulos pueden leer. No incluye la clave interna del teléfono.
type Record struct {
	ID            string
	VendorID      string
	EntityType    string
	Name          string
	Phone         string
	Email         string
	LegalName     string
	TradeName     string
	RFC           string
	Activity      string
	TaxRegime     string
	FiscalAddress string
	CreatedAt     string
	UpdatedAt     string
	// Archived indica que el cliente está inactivo: no recibe cobros nuevos.
	Archived bool
}

// Directory es la lectura y el alta del primer cliente. El HTTP de la pantalla vive en Register.
// List devuelve solo clientes activos (no archivados); Find devuelve cualquiera, con Archived.
type Directory interface {
	SaveFirst(vendorID, name, phone, email string) error
	First(vendorID string) (Record, bool, error)
	Find(vendorID, clientID string) (Record, bool, error)
	List(vendorID string) ([]Record, error)
	// RemoveForVendor borra los clientes de un alta que onboarding revirtió.
	RemoveForVendor(vendorID string) error
}

// Repository guarda los clientes. Vendors solo indica si el vendedor existe.
type Repository = domain.Repository

// Plans dice cuántos clientes activos permite el plan del vendedor (0 = sin límite).
type Plans = domain.Plans

// Vendors no modifica el alta del vendedor.
type Vendors = domain.Vendors

// ErrVendorNotFound avisa que el vendedor no existe.
var ErrVendorNotFound = domain.ErrVendorNotFound

type facade struct{ service *application.Service }

// Register publica el directorio y devuelve la fachada que onboarding y payments usan.
func Register(mux *http.ServeMux, repository Repository, vendors Vendors, plans Plans, guard access.Guard) Directory {
	service := application.NewService(repository, vendors, plans)
	handler := presentation.New(service)
	mux.HandleFunc("GET /api/contractors/{contractorId}/clients", guard.Contractor("contractorId", handler.List))
	mux.HandleFunc("POST /api/contractors/{contractorId}/clients", guard.Contractor("contractorId", handler.Create))
	mux.HandleFunc("GET /api/contractors/{contractorId}/clients/{clientId}", guard.Contractor("contractorId", handler.Find))
	mux.HandleFunc("PATCH /api/contractors/{contractorId}/clients/{clientId}", guard.Contractor("contractorId", handler.Update))
	mux.HandleFunc("POST /api/contractors/{contractorId}/clients/{clientId}/archive", guard.Contractor("contractorId", handler.Archive))
	mux.HandleFunc("POST /api/contractors/{contractorId}/clients/{clientId}/unarchive", guard.Contractor("contractorId", handler.Unarchive))
	return facade{service: service}
}

func (facade facade) SaveFirst(vendorID, name, phone, email string) error {
	return facade.service.SaveFirst(vendorID, name, phone, email)
}

func (facade facade) First(vendorID string) (Record, bool, error) {
	client, found, err := facade.service.First(vendorID)
	return toRecord(client), found, err
}

func (facade facade) Find(vendorID, clientID string) (Record, bool, error) {
	client, found, err := facade.service.Find(vendorID, clientID)
	return toRecord(client), found, err
}

func (facade facade) RemoveForVendor(vendorID string) error {
	return facade.service.RemoveForVendor(vendorID)
}

func (facade facade) List(vendorID string) ([]Record, error) {
	clients, err := facade.service.List(vendorID, domain.ActiveOnly())
	if err != nil {
		return nil, err
	}
	records := make([]Record, 0, len(clients))
	for _, client := range clients {
		records = append(records, toRecord(client))
	}
	return records, nil
}

func toRecord(client domain.Client) Record {
	return Record{
		ID: client.ID, VendorID: client.VendorID, EntityType: client.EntityType,
		Name: client.Name, Phone: client.Phone, Email: client.Email,
		LegalName: client.LegalName, TradeName: client.TradeName, RFC: client.RFC,
		Activity: client.Activity, TaxRegime: client.TaxRegime, FiscalAddress: client.FiscalAddress, Archived: client.Archived(),
		CreatedAt: client.CreatedAt, UpdatedAt: client.UpdatedAt,
	}
}
