// Package groups guarda grupos de clientes y cobros programados.
// No guarda clientes ni cobros: internal/app conecta Members y Charger.
package groups

import (
	"context"
	"net/http"
	"time"

	"contractors-platform/backend/internal/modules/groups/application"
	"contractors-platform/backend/internal/modules/groups/domain"
	"contractors-platform/backend/internal/modules/groups/presentation"
	"contractors-platform/backend/internal/platform/access"
)

// Repository guarda los grupos y los cobros programados.
type Repository = domain.Repository

// Member es un cliente leído del directorio.
type Member = domain.Member

// Members lee clientes activos. No los modifica.
type Members = domain.Members

// Charge es el cobro que una ejecución pide crear.
type Charge = domain.Charge

// Charger crea el cobro en payments.
type Charger = domain.Charger

// ErrVendorNotFound avisa que el vendedor no existe.
var ErrVendorNotFound = domain.ErrVendorNotFound

// ErrCollector avisa que Pey no creó el cobro.
var ErrCollector = domain.ErrCollector

// Module es la fachada pública.
type Module struct {
	service *application.Service
}

// Register publica las rutas de grupos y cobros programados.
func Register(mux *http.ServeMux, repository Repository, members Members, charger Charger, now func() time.Time, guard access.Guard, allowLinks bool) Module {
	service := application.NewService(repository, members, charger, now, allowLinks)
	handler := presentation.New(service)
	const contractor = "contractorId"
	mux.HandleFunc("GET /api/contractors/{contractorId}/groups", guard.Contractor(contractor, handler.ListGroups))
	mux.HandleFunc("POST /api/contractors/{contractorId}/groups", guard.Contractor(contractor, handler.CreateGroup))
	mux.HandleFunc("PATCH /api/contractors/{contractorId}/groups/{groupId}", guard.Contractor(contractor, handler.UpdateGroup))
	mux.HandleFunc("DELETE /api/contractors/{contractorId}/groups/{groupId}", guard.Contractor(contractor, handler.DeleteGroup))
	mux.HandleFunc("GET /api/contractors/{contractorId}/schedules", guard.Contractor(contractor, handler.ListSchedules))
	mux.HandleFunc("POST /api/contractors/{contractorId}/schedules", guard.Contractor(contractor, handler.CreateSchedule))
	mux.HandleFunc("PATCH /api/contractors/{contractorId}/schedules/{scheduleId}", guard.Contractor(contractor, handler.UpdateSchedule))
	mux.HandleFunc("POST /api/contractors/{contractorId}/schedules/{scheduleId}/pause", guard.Contractor(contractor, handler.Pause))
	mux.HandleFunc("POST /api/contractors/{contractorId}/schedules/{scheduleId}/resume", guard.Contractor(contractor, handler.Resume))
	mux.HandleFunc("POST /api/contractors/{contractorId}/schedules/{scheduleId}/run", guard.Contractor(contractor, handler.Run))
	mux.HandleFunc("DELETE /api/contractors/{contractorId}/schedules/{scheduleId}", guard.Contractor(contractor, handler.DeleteSchedule))
	return Module{service: service}
}

// RunDue ejecuta los cobros programados que ya llegaron a su hora.
func (module Module) RunDue(ctx context.Context) (int, int, error) {
	if module.service == nil {
		return 0, 0, nil
	}
	return module.service.Tick(ctx)
}

// RemoveForVendor borra grupos y cobros programados del vendedor.
func (module Module) RemoveForVendor(vendorID string) error {
	if module.service == nil {
		return nil
	}
	return module.service.RemoveForVendor(vendorID)
}
