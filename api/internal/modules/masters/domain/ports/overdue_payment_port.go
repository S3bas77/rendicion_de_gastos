package ports

import "GoTest/internal/modules/masters/domain/models"

type OverduePaymentPort interface {
	Create(bu *models.OverduePayment) error
	GetByID(id int) (*models.OverduePayment, error)
	GetAll() ([]*models.OverduePayment, error)
	Update(bu *models.OverduePayment) error
	Delete(id int) error
}
