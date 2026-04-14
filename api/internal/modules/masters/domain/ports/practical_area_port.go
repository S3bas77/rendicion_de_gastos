package ports

import "GoTest/internal/modules/masters/domain/models"

type PracticalAreaPort interface {
	Create(bu *models.PracticalArea) error
	GetByID(id int) (*models.PracticalArea, error)
	GetAll() ([]*models.PracticalArea, error)
	Update(bu *models.PracticalArea) error
	Delete(id int) error
}
