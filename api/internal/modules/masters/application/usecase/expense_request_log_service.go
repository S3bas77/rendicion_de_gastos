package application

import (
	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/modules/masters/domain/ports"
	"GoTest/internal/utils/filter"
	"context"
)

type ExpenseRequestLogService struct {
	repo ports.ExpenseRequestLogPort
}

func NewExpenseRequestLogService(repo ports.ExpenseRequestLogPort) *ExpenseRequestLogService {
	return &ExpenseRequestLogService{repo: repo}
}

func (s *ExpenseRequestLogService) Create(ctx context.Context, data *models.ExpenseRequestLog) error {
	return s.repo.Create(ctx, data)
}

func (s *ExpenseRequestLogService) Update(ctx context.Context, data *models.ExpenseRequestLog) error {
	return s.repo.Update(ctx, data)
}

func (s *ExpenseRequestLogService) Delete(ctx context.Context, id uint) error {
	return s.repo.Delete(ctx, id)
}

func (s *ExpenseRequestLogService) GetByID(ctx context.Context, id uint) (*models.ExpenseRequestLog, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *ExpenseRequestLogService) ListAll(ctx context.Context, filters []filter.FieldSearch, pagination filter.Pagination) ([]*models.ExpenseRequestLog, int64, error) {
	return s.repo.ListAll(ctx, filters, pagination)
}
