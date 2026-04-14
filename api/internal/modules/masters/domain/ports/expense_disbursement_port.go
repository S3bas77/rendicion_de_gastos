package ports

import (
	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/utils/filter"
	"context"
)

type ExpenseDisbursementPort interface {
	Create(ctx context.Context, disbursement *models.ExpenseDisbursement) error
	GetByID(ctx context.Context, id uint) (*models.ExpenseDisbursement, error)
	Update(ctx context.Context, disbursement *models.ExpenseDisbursement) error
	Delete(ctx context.Context, id uint) error

	// Búsqueda con filtros dinámicos + paginación + orden
	ListAll(ctx context.Context, filters []filter.FieldSearch, pagination filter.Pagination) ([]*models.ExpenseDisbursement, int64, error)
}
