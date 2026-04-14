package application

import (
	"context"

	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/modules/masters/domain/ports"
	"GoTest/internal/utils/filter"
)

type ExpenseRequestModificationService struct {
	repo ports.ExpenseRequestModificationsPort
}

func NewExpenseRequestModificationService(r ports.ExpenseRequestModificationsPort) *ExpenseRequestModificationService {
	return &ExpenseRequestModificationService{repo: r}
}

func (s *ExpenseRequestModificationService) Create(ctx context.Context, exec *models.ExpenseRequestModification) error {
	return s.repo.Create(ctx, exec)
}

func (s *ExpenseRequestModificationService) Update(ctx context.Context, exec *models.ExpenseRequestModification) error {
	return s.repo.Update(ctx, exec)
}

func (s *ExpenseRequestModificationService) Delete(ctx context.Context, id uint) error {
	return s.repo.Delete(ctx, id)
}

func (s *ExpenseRequestModificationService) GetByID(ctx context.Context, id uint) (*models.ExpenseRequestModification, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *ExpenseRequestModificationService) ListAll(ctx context.Context, filters []filter.FieldSearch, pagination filter.Pagination) ([]*models.ExpenseRequestModification, int64, error) {
	return s.repo.ListAll(ctx, filters, pagination)
}
