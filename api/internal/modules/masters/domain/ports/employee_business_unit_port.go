package ports

import "GoTest/internal/modules/masters/domain/models"

type EmployeeBusinessUnitPort interface {
	Create(model *models.EmployeeBusinessUnit) error
	UpdateByID(model *models.EmployeeBusinessUnit) error
	DeleteByID(id uint) error
	GetByID(id uint) (*models.EmployeeBusinessUnit, error)
	List() ([]models.EmployeeBusinessUnit, error)
}
