package application

import (
	"GoTest/internal/modules/adm/domain/dto"
	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/modules/masters/domain/ports"
	"GoTest/internal/utils/filter"
	"context"
	"fmt"
)

// SubflowStateService maneja la lógica de negocio relacionada con los estados de subflujo (SubflowState)
type SubflowStateService struct {
	repo ports.SubflowStatePort
}

// NewSubflowStateService crea una nueva instancia del SubflowStateService
func NewSubflowStateService(r ports.SubflowStatePort) *SubflowStateService {
	return &SubflowStateService{repo: r}
}

// Create crea un nuevo estado de subflujo en la base de datos.
func (s *SubflowStateService) Create(state *models.SubflowState) error {
	return s.repo.Create(state)
}

// GetByID obtiene un estado de subflujo por su ID.
func (s *SubflowStateService) GetByID(id uint) (*models.SubflowState, error) {
	return s.repo.GetByID(id)
}

// UpdateByID actualiza un estado de subflujo existente por su ID.
func (s *SubflowStateService) UpdateByID(state *models.SubflowState) error {
	return s.repo.UpdateByID(state)
}

// DeleteByID elimina un estado de subflujo por su ID.
func (s *SubflowStateService) DeleteByID(id uint) error {
	return s.repo.DeleteByID(id)
}

// List obtiene todos los estados de subflujo.
func (s *SubflowStateService) List(status string) ([]*models.SubflowState, error) {
	return s.repo.List(status)
}

// ListAll obtiene los proveedores con filtros y paginación.
func (s *SubflowStateService) ListAll(ctx context.Context, filters []filter.FieldSearch, pagination filter.Pagination) (dto.PagedResponse[models.SubflowState], error) {

	//return s.repo.ListAll(ctx, filters, pagination)
	subflowStates, cantidad, err := s.repo.ListAll(ctx, filters, pagination)
	if err != nil {
		return dto.PagedResponse[models.SubflowState]{}, fmt.Errorf("error al obtener subflujos: %w", err)
	}

	// Convertir []*models.ExpenseRequest -> []models.ExpenseRequest
	states := make([]models.SubflowState, len(subflowStates))
	for i, ptr := range subflowStates {
		if ptr != nil {
			states[i] = *ptr
		}
	}

	return dto.PagedResponse[models.SubflowState]{
		Data:         states,
		TotalRecords: cantidad,
		Page:         pagination.Page,
		PageSize:     pagination.PageSize,
	}, nil
}
