package domain

import "contractors-platform/backend/internal/modules/onboarding/definitions"

// Plan es el plan vigente del negocio y lo que permite.
type Plan struct {
	Name string
	// ActiveClientLimit es el máximo de clientes activos; 0 = sin límite.
	ActiveClientLimit int
}

// PlanFor decide el plan vigente: pro si el negocio está en la lista administrativa, si no el
// plan guardado (free cuando no hay ninguno).
func PlanFor(user User, pro map[string]bool) Plan {
	name := user.Plan
	if pro[user.ID] {
		name = definitions.PlanPro
	}
	if name == definitions.PlanPro {
		return Plan{Name: definitions.PlanPro}
	}
	return Plan{Name: definitions.PlanFree, ActiveClientLimit: definitions.FreePlanActiveClients}
}
