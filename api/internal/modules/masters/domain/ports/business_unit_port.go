package ports

import "GoTest/internal/modules/masters/domain/models"

type BusinessUnitPort interface {
	Create(bu *models.BusinessUnit) error
	GetByID(id int) (*models.BusinessUnit, error)
	GetAll() ([]*models.BusinessUnit, error)
	Update(bu *models.BusinessUnit) error
	Delete(id int) error
}