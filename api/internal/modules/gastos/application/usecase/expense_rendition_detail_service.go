package usecase

import (
	"GoTest/internal/modules/gastos/domain/models"
	"GoTest/internal/modules/gastos/domain/ports"
)

type modelExpenseRenditionDetail = models.ExpenseRenditionDetail

// ExpenseRenditionDetailService implementa la lógica de negocio para detalles de rendición.
type ExpenseRenditionDetailService struct {
	api ports.ExpenseRenditionDetailPort
}

// NewExpenseRenditionDetailService crea una instancia de ExpenseRenditionDetailService.
func NewExpenseRenditionDetailService(api ports.ExpenseRenditionDetailPort) *ExpenseRenditionDetailService {
	return &ExpenseRenditionDetailService{api: api}
}

func (s *ExpenseRenditionDetailService) Create(obj *modelExpenseRenditionDetail) error {
	return s.api.Create(obj)
}

func (s *ExpenseRenditionDetailService) Update(obj *modelExpenseRenditionDetail) error {
	return s.api.Update(obj)
}

func (s *ExpenseRenditionDetailService) GetAll() ([]*modelExpenseRenditionDetail, error) {
	return s.api.GetAll()
}

func (s *ExpenseRenditionDetailService) GetByID(id uint) (*modelExpenseRenditionDetail, error) {
	return s.api.GetByID(id)
}

func (s *ExpenseRenditionDetailService) Delete(id uint) error {
	return s.api.Delete(id)
}

func (s *ExpenseRenditionDetailService) Exists(id uint) (bool, error) {
	return s.api.Exists(id)
}
