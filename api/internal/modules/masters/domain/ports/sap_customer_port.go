package ports

import (
	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/utils/filter"
	"context"
)

type SapCustomerPort interface {
	// Operaciones CRUD básicas
	Create(c *models.SapCustomer) error
	UpdateByID(c *models.SapCustomer) error
	List(status string) ([]*models.SapCustomer, error)
	GetByID(id uint) (*models.SapCustomer, error)
	DeleteByID(id uint) error
	ListAll(ctx context.Context, filters []filter.FieldSearch, pagination filter.Pagination) ([]*models.SapCustomer, int64, error)
	GetCustomer(ctx context.Context, filters []filter.FieldSearch) (*models.SapCustomer, error)
}
