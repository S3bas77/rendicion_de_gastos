package ports

import (
	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/utils/filter"
	"context"
)

type ExpenseRequestLogPort interface {
	Create(ctx context.Context, data *models.ExpenseRequestLog) error
	Update(ctx context.Context, data *models.ExpenseRequestLog) error
	Delete(ctx context.Context, id uint) error
	GetByID(ctx context.Context, id uint) (*models.ExpenseRequestLog, error)
	ListAll(ctx context.Context, filters []filter.FieldSearch, pagination filter.Pagination) ([]*models.ExpenseRequestLog, int64, error)
}
