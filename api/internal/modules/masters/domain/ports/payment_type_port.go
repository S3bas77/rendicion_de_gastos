package ports

import "GoTest/internal/modules/masters/domain/models"

type PaymentTypePort interface {
	Create(bu *models.PaymentType) error
	GetByID(id int) (*models.PaymentType, error)
	GetAll() ([]*models.PaymentType, error)
	Update(bu *models.PaymentType) error
	Delete(id int) error
}
