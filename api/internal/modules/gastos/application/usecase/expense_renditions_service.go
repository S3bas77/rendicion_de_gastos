package usecase

import (
	"GoTest/internal/modules/gastos/domain/models"
	"GoTest/internal/modules/gastos/domain/ports"
)

// Alias de tipo para ExpenseRendition
type modelExpenseRendition = models.ExpenseRendition

// ExpenseRenditionService implementa la lógica de negocio para rendiciones de gastos.
type ExpenseRenditionService struct {
	api ports.ExpenseRenditionPort
}

// NewExpenseRenditionService crea una instancia de ExpenseRenditionService.
func NewExpenseRenditionService(api ports.ExpenseRenditionPort) *ExpenseRenditionService {
	return &ExpenseRenditionService{api: api}
}

// Create inserta una nueva rendición de gastos.
func (s *ExpenseRenditionService) Create(obj *modelExpenseRendition) error {
	return s.api.Create(obj)
}

// Update actualiza una rendición existente.
func (s *ExpenseRenditionService) Update(obj *modelExpenseRendition) error {
	return s.api.Update(obj)
}

// GetAll retorna todas las rendiciones de gastos.
func (s *ExpenseRenditionService) GetAll() ([]*modelExpenseRendition, error) {
	return s.api.GetAll()
}

// GetByID retorna una rendición por su ID.
func (s *ExpenseRenditionService) GetByID(id uint) (*modelExpenseRendition, error) {
	return s.api.GetByID(id)
}

// GetByID retorna una rendición por su ID.
func (s *ExpenseRenditionService) GetByIDSolicitud(id string) (*modelExpenseRendition, error) {
	return s.api.GetByIDSolicitud(id)
}

// Delete elimina una rendición por su ID.
func (s *ExpenseRenditionService) Delete(id uint) error {
	return s.api.Delete(id)
}

// Exists verifica si existe una rendición con el ID dado.
func (s *ExpenseRenditionService) Exists(id uint) (bool, error) {
	return s.api.Exists(id)
}
