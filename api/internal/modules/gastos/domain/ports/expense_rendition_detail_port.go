package ports

import "GoTest/internal/modules/gastos/domain/models"

// ExpenseRenditionDetailPort define las operaciones CRUD para ExpenseRenditionDetail.
type ExpenseRenditionDetailPort interface {
	Create(obj *models.ExpenseRenditionDetail) error
	Update(obj *models.ExpenseRenditionDetail) error
	GetAll() ([]*models.ExpenseRenditionDetail, error)
	GetByID(id uint) (*models.ExpenseRenditionDetail, error)
	Delete(id uint) error
	Exists(id uint) (bool, error)
}
