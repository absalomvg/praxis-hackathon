package application

import "contractors-platform/backend/internal/modules/onboarding/domain"

// RemoveUser borra el alta: negocio, perfil y cuenta bancaria local.
type RemoveUser struct {
	repository domain.Repository
}

// NewRemoveUser construye el borrado del alta.
func NewRemoveUser(repository domain.Repository) *RemoveUser {
	return &RemoveUser{repository: repository}
}

// Remove borra el alta. Un id vacío, o uno que ya no existe, no es error.
func (act *RemoveUser) Remove(id string) error {
	if id == "" {
		return nil
	}
	return act.repository.Remove(id)
}
