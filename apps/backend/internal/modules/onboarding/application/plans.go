package application

import (
	"contractors-platform/backend/internal/modules/onboarding/domain"
	"strings"
)

// Plans lee el plan vigente de cada negocio para otros módulos (clientes, dashboard).
type Plans struct {
	repository domain.Repository
	pro        map[string]bool
}

// NewPlans prepara la lectura con la lista administrativa de negocios pro.
func NewPlans(repository domain.Repository, proContractorIDs []string) *Plans {
	pro := make(map[string]bool, len(proContractorIDs))
	for _, id := range proContractorIDs {
		if id = strings.TrimSpace(id); id != "" {
			pro[id] = true
		}
	}
	return &Plans{repository: repository, pro: pro}
}

// Plan devuelve el plan vigente del negocio; false si el negocio no existe.
func (plans *Plans) Plan(contractorID string) (domain.Plan, bool) {
	user, found := plans.repository.Find(contractorID)
	if !found {
		return domain.Plan{}, false
	}
	return domain.PlanFor(user, plans.pro), true
}
