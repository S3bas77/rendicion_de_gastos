package ports

import "GoTest/internal/modules/masters/domain/models"

type CurrentTypePort interface {
	Create(bu *models.CurrencyType) error
	GetByID(id int) (*models.CurrencyType, error)
	GetAll() ([]*models.CurrencyType, error)
	Update(bu *models.CurrencyType) error
	Delete(id int) error
}
