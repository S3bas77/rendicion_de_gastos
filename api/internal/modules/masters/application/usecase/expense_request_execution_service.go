package application

import (
	"context"

	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/modules/masters/domain/ports"
	"GoTest/internal/utils/filter"
)

type ExpenseRequestExecutionService struct {
	repo ports.ExpenseRequestExecutionPort
}

func NewExpenseRequestExecutionService(r ports.ExpenseRequestExecutionPort) *ExpenseRequestExecutionService {
	return &ExpenseRequestExecutionService{repo: r}
}

func (s *ExpenseRequestExecutionService) Create(ctx context.Context, exec *models.ExpenseRequestExecution) error {
	return s.repo.Create(ctx, exec)
}

func (s *ExpenseRequestExecutionService) Update(ctx context.Context, exec *models.ExpenseRequestExecution) error {
	return s.repo.Update(ctx, exec)
}

func (s *ExpenseRequestExecutionService) Delete(ctx context.Context, id uint) error {
	return s.repo.Delete(ctx, id)
}

func (s *ExpenseRequestExecutionService) GetByID(ctx context.Context, id uint) (*models.ExpenseRequestExecution, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *ExpenseRequestExecutionService) ListAll(ctx context.Context, filters []filter.FieldSearch, pagination filter.Pagination) ([]*models.ExpenseRequestExecution, int64, error) {
	return s.repo.ListAll(ctx, filters, pagination)
}
