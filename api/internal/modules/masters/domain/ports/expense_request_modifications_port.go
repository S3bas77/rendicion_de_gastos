package ports

import (
	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/utils/filter"
	"context"
)

type ExpenseRequestModificationsPort interface {
	Create(ctx context.Context, exec *models.ExpenseRequestModification) error
	Update(ctx context.Context, exec *models.ExpenseRequestModification) error
	Delete(ctx context.Context, id uint) error
	GetByID(ctx context.Context, id uint) (*models.ExpenseRequestModification, error)
	ListAll(ctx context.Context, filters []filter.FieldSearch, pagination filter.Pagination) ([]*models.ExpenseRequestModification, int64, error)
}
