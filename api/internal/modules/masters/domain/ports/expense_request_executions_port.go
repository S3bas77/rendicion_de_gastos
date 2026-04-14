package ports

import (
	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/utils/filter"
	"context"
)

type ExpenseRequestExecutionPort interface {
	Create(ctx context.Context, exec *models.ExpenseRequestExecution) error
	Update(ctx context.Context, exec *models.ExpenseRequestExecution) error
	Delete(ctx context.Context, id uint) error
	GetByID(ctx context.Context, id uint) (*models.ExpenseRequestExecution, error)
	ListAll(ctx context.Context, filters []filter.FieldSearch, pagination filter.Pagination) ([]*models.ExpenseRequestExecution, int64, error)
}
